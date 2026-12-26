//go:build go1.18

package markdown

import (
	"bytes"
	"testing"
)

func FuzzRender(f *testing.F) {
	seeds := []string{
		"# Heading\n\nSome **bold** and `code`.\n",
		"```go\npackage main\nfunc main() {}\n```\n",
		"| a | b |\n|---|----|\n| 1 | 2  |\n",
		"> blockquote\n>\n> with *emphasis*\n",
		"1. item one\n2. item two\n",
		"- [x] done\n- [ ] todo\n",
		"soft line\nbreak inside a paragraph\n",
		"<span><a href=\"https://example.com\">link</a></span>\n",
		"~~strike~~ and [inline](https://example.com)\n",
		"",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		var buf bytes.Buffer
		_ = Render(&buf, []byte(source), 80, 6)
	})
}
