package vault

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// Doc 是一篇文档。
type Doc struct {
	ID        string
	Title     string
	Body      string
	Tags      []string
	CreatedAt time.Time
}

// Vault 是文档存储。
type Vault struct {
	mu   sync.RWMutex
	docs map[string]*Doc
	seq  int64
}

// New 新建空库。
func New() *Vault {
	return &Vault{docs: make(map[string]*Doc)}
}

// Add 新增文档，返回分配到的 ID。title 为空会报错。
func (v *Vault) Add(title, body string, tags []string) (string, error) {
	if strings.TrimSpace(title) == "" {
		return "", ErrEmptyTitle
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.seq++
	id := formatID(v.seq)
	doc := &Doc{
		ID:        id,
		Title:     title,
		Body:      body,
		Tags:      normalizeTags(tags),
		CreatedAt: time.Now(),
	}
	v.docs[id] = doc
	return id, nil
}

// Get 取一篇文档。
func (v *Vault) Get(id string) (Doc, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	d, ok := v.docs[id]
	if !ok {
		return Doc{}, false
	}
	return *d, true
}

// Delete 删除文档。
func (v *Vault) Delete(id string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, ok := v.docs[id]; !ok {
		return false
	}
	delete(v.docs, id)
	return true
}

// All 返回所有文档（按创建时间升序）。
func (v *Vault) All() []Doc {
	v.mu.RLock()
	defer v.mu.RUnlock()
	out := make([]Doc, 0, len(v.docs))
	for _, d := range v.docs {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

// Search 全文检索：正文/标题含任意查询词（大小写不敏感）即命中。
// tag 非空时再额外要求带有该标签。
func (v *Vault) Search(q string, tag string) []Doc {
	v.mu.RLock()
	defer v.mu.RUnlock()
	q = strings.ToLower(strings.TrimSpace(q))
	needTag := strings.TrimSpace(tag) != ""
	wantTag := strings.ToLower(tag)
	var out []Doc
	for _, d := range v.docs {
		hay := strings.ToLower(d.Title + " " + d.Body)
		if q != "" && !strings.Contains(hay, q) {
			continue
		}
		if needTag {
			hit := false
			for _, t := range d.Tags {
				if strings.ToLower(t) == wantTag {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

// Tags 返回所有出现过的标签（去重、排序）。
func (v *Vault) Tags() []string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	set := make(map[string]bool)
	for _, d := range v.docs {
		for _, t := range d.Tags {
			set[t] = true
		}
	}
	out := make([]string, 0, len(set))
	for t := range set {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

func normalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := make(map[string]bool)
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}
