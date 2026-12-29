package markdown

import (
	"bytes"
	"io"

	"github.com/yuin/goldmark"
	mdext "github.com/yuin/goldmark/extension"
	mdrender "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	mdutil "github.com/yuin/goldmark/util"
)

func Render(w io.Writer, source []byte, lineWidth int, leftPad int, opts ...Options) error {
	if bytes.IndexByte(source, '\x1b') >= 0 {
		source = []byte(stripANSI(string(source)))
	}

	reader := text.NewReader(source)
	nodes := defaultParser.Parse(reader)

	renderer := mdrender.NewRenderer(mdrender.WithNodeRenderers(mdutil.Prioritized(
		newRenderer(lineWidth, leftPad, opts...), 1000)),
	)

	return renderer.Render(w, source, nodes)
}

var defaultParser = goldmark.New(
	goldmark.WithExtensions(mdext.GFM, mdext.DefinitionList),
).Parser()
