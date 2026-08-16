package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/kkye69/docvault/internal/vault"
)

func TestAddFlow(t *testing.T) {
	v := vault.New()
	srv := httptest.NewServer(New(v).Handler())
	defer srv.Close()

	// 加一篇
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // 不跟随重定向，才能看到 303
		},
	}
	resp, err := client.PostForm(srv.URL+"/add", url.Values{
		"title": {"测试文档"},
		"body":  {"这是正文"},
		"tags":  {"go, 教程"},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("add 应 303 跳转，实际 %d", resp.StatusCode)
	}
	if len(v.All()) != 1 {
		t.Fatal("该有 1 篇")
	}

	// 列表页能看到
	r, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	body, _ := io.ReadAll(r.Body)
	if !strings.Contains(string(body), "测试文档") {
		t.Fatal("列表页没渲染出标题")
	}
	if !strings.Contains(string(body), "go") {
		t.Fatal("标签没渲染")
	}
}

func TestAddEmptyTitle(t *testing.T) {
	v := vault.New()
	srv := httptest.NewServer(New(v).Handler())
	defer srv.Close()
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.PostForm(srv.URL+"/add", url.Values{"title": {"  "}})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("空标题应 400，实际 %d", resp.StatusCode)
	}
}

func TestSearchFlow(t *testing.T) {
	v := vault.New()
	v.Add("Go 教程", "channel 的用法", []string{"go"})
	srv := httptest.NewServer(New(v).Handler())
	defer srv.Close()
	r, err := http.Get(srv.URL + "/?q=channel")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	body, _ := io.ReadAll(r.Body)
	if !strings.Contains(string(body), "Go 教程") {
		t.Fatal("搜索没命中")
	}
}
