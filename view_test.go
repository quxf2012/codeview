package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandleView(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "site"), 0o755)
	os.MkdirAll(filepath.Join(root, ".git"), 0o755)
	os.WriteFile(filepath.Join(root, "site", "index.html"), []byte("<h1>中文</h1>"), 0o644)
	os.WriteFile(filepath.Join(root, "site", "a.css"), []byte("h1{}"), 0o644)
	os.WriteFile(filepath.Join(root, "gbk.html"), []byte{'<', 'p', '>', 0xd6, 0xd0, '<'}, 0o644)
	os.WriteFile(filepath.Join(root, ".git", "config"), []byte("x"), 0o644)
	real, _ := filepath.EvalSymlinks(root)
	s := newServer(&config{root: real, ignore: map[string]bool{".git": true}})

	cases := []struct {
		path, ctype string
		code        int
	}{
		{"/view/site/index.html", "text/html; charset=utf-8", 200},
		{"/view/site/a.css", "text/css; charset=utf-8", 200},
		{"/view/gbk.html", "text/html", 200},
		{"/view/site", "", 301},
		{"/view/site/", "text/html; charset=utf-8", 200},
		{"/view/.git/config", "", 403},
		{"/view/nope.html", "", 404},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		if rec.Code != c.code {
			t.Errorf("%s: code %d, want %d", c.path, rec.Code, c.code)
			continue
		}
		if c.code != 200 {
			continue
		}
		if got := rec.Header().Get("Content-Type"); got != c.ctype {
			t.Errorf("%s: content-type %q, want %q", c.path, got, c.ctype)
		}
		if csp := rec.Header().Get("Content-Security-Policy"); !strings.HasPrefix(csp, "sandbox ") || strings.Contains(csp, "allow-same-origin") {
			t.Errorf("%s: bad CSP %q", c.path, csp)
		}
	}
}
