package view

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func validFS() fstest.MapFS {
	return fstest.MapFS{
		"templates/partials.html": &fstest.MapFile{
			Data: []byte(`{{ define "partial" }}<span>hi</span>{{ end }}`),
		},
		"templates/ticket/new.html": &fstest.MapFile{
			Data: []byte(`{{ define "page" }}{{ template "partial" . }}{{ end }}`),
		},
		"templates/ticket/xss.html": &fstest.MapFile{
			Data: []byte(`{{ define "xss" }}{{ safeHTML . }}{{ end }}`),
		},
		"templates/auth/login.html": &fstest.MapFile{
			Data: []byte(`{{ define "login" }}login{{ end }}`),
		},
		"templates/operator/list.html": &fstest.MapFile{
			Data: []byte(`{{ define "list_operators" }}list{{ end }}`),
		},
		"templates/account/password.html": &fstest.MapFile{
			Data: []byte(`{{ define "password" }}password{{ end }}`),
		},
	}
}

func TestNewParsesTemplates(t *testing.T) {
	r, err := New(validFS())
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	if r == nil {
		t.Fatal("renderer is nil")
	}
}

func TestNewFailsOnInvalidTemplate(t *testing.T) {
	fsys := fstest.MapFS{
		"templates/partials.html": &fstest.MapFile{
			Data: []byte(`{{ define "partial" }}{{ .Broken `),
		},
		"templates/ticket/new.html": &fstest.MapFile{
			Data: []byte(`{{ define "page" }}ok{{ end }}`),
		},
	}

	_, err := New(fsys)
	if err == nil {
		t.Fatal("New should fail with an invalid template")
	}
	if !strings.Contains(err.Error(), "parse templates") {
		t.Errorf("error = %v, want parse templates error", err)
	}
}

func TestRender(t *testing.T) {
	r, err := New(validFS())
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	var buf bytes.Buffer
	if err := r.Render(&buf, "page", nil); err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if got := buf.String(); got != "<span>hi</span>" {
		t.Errorf("rendered = %q, want %q", got, "<span>hi</span>")
	}
}

func TestRenderUnknownTemplate(t *testing.T) {
	r, err := New(validFS())
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	var buf bytes.Buffer
	err = r.Render(&buf, "does-not-exist", nil)
	if err == nil {
		t.Fatal("Render with an unknown template should fail")
	}
	if !strings.Contains(err.Error(), "execute template") {
		t.Errorf("error = %v, want execute template error", err)
	}
}

func TestFormatTime(t *testing.T) {
	ts := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	if got := formatTime(ts); got != "04/03/2026 05:06" {
		t.Errorf("formatTime = %q, want %q", got, "04/03/2026 05:06")
	}
}

func TestSafeHTML(t *testing.T) {
	got := string(safeHTML(`<b>x</b>`))
	if got != `<b>x</b>` {
		t.Errorf("safeHTML = %q, want unescaped HTML", got)
	}
}

func TestRenderSafeHTML(t *testing.T) {
	r, err := New(validFS())
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	var buf bytes.Buffer
	if err := r.Render(&buf, "xss", `<script>alert(1)</script>`); err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if got := buf.String(); got != `<script>alert(1)</script>` {
		t.Errorf("rendered = %q, want raw script (stored XSS)", got)
	}
}
