package web

import (
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/kkye69/docvault/internal/vault"
)

// Server 包着库和路由。
type Server struct {
	v   *vault.Vault
	tpl *template.Template
}

// New 建服务并解析模板。
func New(v *vault.Vault) *Server {
	return &Server{v: v, tpl: template.Must(template.New("list").Parse(listHTML))}
}

// Handler 返回路由。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleList)
	mux.HandleFunc("/add", s.handleAdd)
	mux.HandleFunc("/delete", s.handleDelete)
	return mux
}

// Listen 起服务。
func (s *Server) Listen(addr string) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.ListenAndServe()
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	var docs []vault.Doc
	if q != "" || tag != "" {
		docs = s.v.Search(q, tag)
	} else {
		docs = s.v.All()
	}
	data := struct {
		Docs  []vault.Doc
		Tags  []string
		Query string
		Tag   string
	}{Docs: docs, Tags: s.v.Tags(), Query: q, Tag: tag}
	s.tpl.Execute(w, data)
}

func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	body := r.FormValue("body")
	tags := splitTags(r.FormValue("tags"))
	if title == "" {
		http.Error(w, "标题不能为空", http.StatusBadRequest)
		return
	}
	if _, err := s.v.Add(title, body, tags); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id != "" {
		s.v.Delete(id)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func splitTags(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

const listHTML = `<!doctype html>
<html lang="zh">
<head>
<meta charset="utf-8">
<title>docvault</title>
<style>
body{font-family:system-ui,sans-serif;max-width:820px;margin:24px auto;padding:0 16px;color:#222}
input,textarea{width:100%;box-sizing:border-box;margin:4px 0;padding:8px;border:1px solid #ccc;border-radius:6px}
.doc{border:1px solid #eee;border-radius:8px;padding:12px;margin:10px 0;background:#fafafa}
.tag{display:inline-block;background:#e8f0fe;color:#1a56db;border-radius:12px;padding:2px 10px;font-size:12px;margin:2px}
.bar{display:flex;gap:8px;flex-wrap:wrap;margin-bottom:16px}
button{background:#1a56db;color:#fff;border:0;border-radius:6px;padding:8px 14px;cursor:pointer}
a.del{color:#c00;font-size:13px;text-decoration:none}
</style>
</head>
<body>
<h1>docvault</h1>
<form class="bar" method="get" action="/">
  <input style="flex:2" name="q" placeholder="搜标题或正文" value="{{.Query}}">
  <input style="flex:1" name="tag" placeholder="按标签过滤" value="{{.Tag}}">
  <button type="submit">搜</button>
</form>
<form method="post" action="/add">
  <input name="title" placeholder="标题（必填）">
  <textarea name="body" rows="4" placeholder="正文"></textarea>
  <input name="tags" placeholder="标签，逗号分隔，如 go,教程">
  <button type="submit">添加文档</button>
</form>
{{range .Docs}}
  <div class="doc">
    <h3>{{.Title}} <a class="del" href="/delete?id={{.ID}}">删除</a></h3>
    <p>{{.Body}}</p>
    {{range .Tags}}<span class="tag">{{.}}</span>{{end}}
  </div>
{{else}}
  <p>还没有文档，上面加一篇吧。</p>
{{end}}
</body>
</html>`
