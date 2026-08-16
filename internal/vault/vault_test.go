package vault

import "testing"

func TestAddGetDelete(t *testing.T) {
	v := New()
	id, err := v.Add("标题一", "正文内容", []string{"go", "教程"})
	if err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatal("ID 不该为空")
	}
	d, ok := v.Get(id)
	if !ok || d.Title != "标题一" {
		t.Fatal("取回来的不对")
	}
	if len(d.Tags) != 2 {
		t.Fatalf("标签应有 2 个，实际 %v", d.Tags)
	}
	if !v.Delete(id) {
		t.Fatal("删除应返回 true")
	}
	if _, ok := v.Get(id); ok {
		t.Fatal("删了还能取到")
	}
	if v.Delete(id) {
		t.Fatal("重复删除应返回 false")
	}
}

func TestAddEmptyTitle(t *testing.T) {
	v := New()
	if _, err := v.Add("   ", "x", nil); err != ErrEmptyTitle {
		t.Fatalf("空标题应返回 ErrEmptyTitle，实际 %v", err)
	}
}

func TestSearchByText(t *testing.T) {
	v := New()
	v.Add("Go 入门", "讲 channel 和 goroutine", []string{"go"})
	v.Add("Python 入门", "讲列表推导", []string{"py"})
	got := v.Search("channel", "")
	if len(got) != 1 || got[0].Title != "Go 入门" {
		t.Fatalf("应只命中 Go 入门，实际 %v", got)
	}
}

func TestSearchByTag(t *testing.T) {
	v := New()
	v.Add("A", "x", []string{"go", "教程"})
	v.Add("B", "x", []string{"py"})
	v.Add("C", "x", []string{"go"})
	got := v.Search("", "go")
	if len(got) != 2 {
		t.Fatalf("带 go 标签的应 2 篇，实际 %d", len(got))
	}
	got2 := v.Search("x", "go")
	if len(got2) != 2 {
		t.Fatalf("正文+标签组合应 2 篇，实际 %d", len(got2))
	}
}

func TestTagsDedup(t *testing.T) {
	v := New()
	v.Add("A", "x", []string{"go", "go", " 教程 "})
	tags := v.Tags()
	if len(tags) != 2 {
		t.Fatalf("标签应去重为 2，实际 %v", tags)
	}
}

func TestIDFormat(t *testing.T) {
	if formatID(1) != "d1" || formatID(42) != "d42" {
		t.Fatal("ID 格式不对")
	}
	if itoa(0) != "0" || itoa(123) != "123" {
		t.Fatal("itoa 不对")
	}
}
