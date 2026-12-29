package markdown

import (
	"bytes"

	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

// ToHTML converts markdown content to HTML.
func ToHTML(content []byte) ([]byte, error) {
	p := parser.New(parser.WithExtensions(extension.NewGFMParser()))
	r := html.New(html.WithExtensions(extension.NewGFMHTMLRenderer()))

	var buf bytes.Buffer
	if err := r.Render(&buf, content, p.Parse(content)); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
