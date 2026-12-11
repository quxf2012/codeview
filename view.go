package main

// /view/<path>：按真实类型返回文件，让浏览器直接渲染 HTML。
// 页面里相对路径的 css / js / 图片也走 /view/，按文件所在目录解析。
//
// 安全：响应带 CSP sandbox（不含 allow-same-origin），页面运行在独立的
// 匿名源里，脚本照常执行，但读不到 codeview 的接口（/api/...）和其他文件内容，
// 也不能读写 codeview 的 localStorage / cookie。

import (
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const viewCSP = "sandbox allow-scripts allow-forms allow-popups allow-popups-to-escape-sandbox allow-modals allow-downloads"

func (s *server) handleView(w http.ResponseWriter, r *http.Request) {
	reqPath := strings.TrimPrefix(r.URL.Path, "/view/")
	rel, abs, err := s.resolve(reqPath)
	if err != nil {
		http.Error(w, http.StatusText(statusOf(err)), statusOf(err))
		return
	}
	info, err := os.Stat(abs)
	if err != nil {
		http.Error(w, http.StatusText(statusOf(err)), statusOf(err))
		return
	}
	if info.IsDir() {
		// 目录：补上结尾的 /，让相对路径按目录解析；有 index.html 就显示它
		if !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, "/view/"+escapePath(rel)+"/", http.StatusMovedPermanently)
			return
		}
		idx := filepath.Join(abs, "index.html")
		if fi, err := os.Stat(idx); err == nil && !fi.IsDir() {
			abs, info = idx, fi
		} else {
			http.NotFound(w, r)
			return
		}
	}

	f, err := os.Open(abs)
	if err != nil {
		http.Error(w, http.StatusText(statusOf(err)), statusOf(err))
		return
	}
	defer f.Close()

	var head [8192]byte
	n, _ := io.ReadFull(f, head[:])
	f.Seek(0, io.SeekStart)

	ctype := mime.TypeByExtension(filepath.Ext(abs))
	switch {
	case ctype == "":
		if isBinary(head[:n]) {
			ctype = "application/octet-stream"
		} else {
			ctype = "text/plain; charset=utf-8"
		}
	case strings.HasPrefix(ctype, "text/"):
		// UTF-8 才写死 charset；GBK 等老文件交给页面里的 <meta charset> 或浏览器自己判断
		base, _, _ := strings.Cut(ctype, ";")
		if validUTF8Prefix(head[:n], n == len(head)) {
			ctype = base + "; charset=utf-8"
		} else {
			ctype = base
		}
	}

	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", viewCSP)
	h.Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func statusOf(err error) int {
	switch {
	case errors.Is(err, errForbidden):
		return http.StatusForbidden
	case errors.Is(err, fs.ErrNotExist):
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

// validUTF8Prefix 判断读到的开头部分是否是合法 UTF-8；
// 缓冲区读满时末尾可能截断半个字符，允许去掉最多 3 个字节再判断。
func validUTF8Prefix(b []byte, full bool) bool {
	if utf8.Valid(b) {
		return true
	}
	if !full {
		return false
	}
	for i := 1; i < utf8.UTFMax && i < len(b); i++ {
		if utf8.Valid(b[:len(b)-i]) {
			return true
		}
	}
	return false
}

func escapePath(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	return strings.Join(segs, "/")
}
