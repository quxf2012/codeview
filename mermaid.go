package main

// Mermaid 图表：```mermaid 代码块不走语法高亮，而是输出成
// <div class="mermaid-block"><pre class="mermaid-src">源码</pre></div>，
// 前端再用打包在二进制里的 mermaid.js 渲染成 SVG（不访问外网）。

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// mermaid.min.js 以 gzip 形式打包（原始约 5.7 MB，压缩后约 1.5 MB），
// 由 scripts/update-mermaid.sh 从 npm 下载生成。
//
//go:embed third_party/mermaid/mermaid.min.js.gz
var mermaidJSGz []byte

//go:embed third_party/mermaid/VERSION
var mermaidVersion string

// ---------- AST ----------

var kindMermaid = ast.NewNodeKind("Mermaid")

type mermaidBlock struct{ ast.BaseBlock }

func (n *mermaidBlock) Kind() ast.NodeKind { return kindMermaid }
func (n *mermaidBlock) IsRaw() bool        { return true }
func (n *mermaidBlock) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, nil, nil)
}

// mermaidTransformer 把语言为 mermaid 的围栏代码块换成 mermaidBlock。
type mermaidTransformer struct{}

func (mermaidTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	src := reader.Source()
	var found []*ast.FencedCodeBlock
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if fc, ok := n.(*ast.FencedCodeBlock); ok && entering {
			if strings.EqualFold(string(fc.Language(src)), "mermaid") {
				found = append(found, fc)
			}
		}
		return ast.WalkContinue, nil
	})
	for _, fc := range found {
		m := &mermaidBlock{}
		m.SetLines(fc.Lines())
		fc.Parent().ReplaceChild(fc.Parent(), fc, m)
	}
}

type mermaidRenderer struct{}

func (mermaidRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindMermaid, func(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		w.WriteString(`<div class="mermaid-block"`)
		for _, name := range []string{"data-sl", "data-el"} {
			if v, ok := n.AttributeString(name); ok {
				if b, ok := v.([]byte); ok {
					fmt.Fprintf(w, ` %s="%s"`, name, b)
				}
			}
		}
		w.WriteString(`><pre class="mermaid-src"><code>`)
		var buf bytes.Buffer
		ls := n.Lines()
		for i := 0; i < ls.Len(); i++ {
			seg := ls.At(i)
			buf.Write(seg.Value(src))
		}
		w.WriteString(html.EscapeString(buf.String()))
		w.WriteString("</code></pre></div>\n")
		return ast.WalkSkipChildren, nil
	})
}

type mermaidExt struct{}

func (mermaidExt) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithASTTransformers(util.Prioritized(mermaidTransformer{}, 100)))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(mermaidRenderer{}, 100)))
}

// ---------- 静态文件 ----------

// handleMermaidJS 直接发送 gzip 内容；极少数不接受 gzip 的客户端现场解压。
func handleMermaidJS(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/javascript; charset=utf-8")
	h.Set("Cache-Control", "public, max-age=31536000, immutable") // URL 带 ?v=版本号
	h.Set("Vary", "Accept-Encoding")
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		h.Set("Content-Length", fmt.Sprint(len(mermaidJSGz)))
		w.Write(mermaidJSGz)
		return
	}
	zr, err := gzip.NewReader(bytes.NewReader(mermaidJSGz))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	io.Copy(w, zr)
}
