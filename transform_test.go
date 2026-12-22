package markdown

import (
	"testing"

	md "github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parseDoc(t *testing.T, source string) ast.Node {
	t.Helper()
	p := parser.NewWithExtensions(Extensions())
	return md.Parse([]byte(source), p)
}

func TestParseTaskMarker(t *testing.T) {
	tests := []struct {
		input   string
		checked bool
		rest    string
		found   bool
	}{
		{"[ ] todo", false, "todo", true},
		{"[x] done", true, "done", true},
		{"[X] done", true, "done", true},
		{"[ ]", false, "", true},
		{"  [x] indented", true, "indented", true},
		{"[x]   spaced", true, "spaced", true},
		{"[y] invalid", false, "", false},
		{"[] empty", false, "", false},
		{"[xnospace", false, "", false},
		{"not[ ] inline", false, "", false},
		{"[x]no space", false, "", false},
		{"", false, "", false},
	}
	for _, tt := range tests {
		checked, rest, found := parseTaskMarker(tt.input)
		assert.Equal(t, tt.found, found, tt.input)
		if tt.found {
			assert.Equal(t, tt.checked, checked, tt.input)
			assert.Equal(t, tt.rest, rest, tt.input)
		}
	}
}

func TestSplitSoftbreaks(t *testing.T) {
	// whitespace is trimmed like removeLineBreak does
	doc := parseDoc(t, "first line\n  second line\nthird line \n")
	splitSoftbreaks(doc)

	paragraph := doc.GetChildren()[0].(*ast.Paragraph)
	require.Len(t, paragraph.GetChildren(), 5)
	assert.Equal(t, "first line", string(paragraph.GetChildren()[0].(*ast.Text).Literal))
	assert.IsType(t, &ast.Softbreak{}, paragraph.GetChildren()[1])
	assert.Equal(t, "second line", string(paragraph.GetChildren()[2].(*ast.Text).Literal))
	assert.IsType(t, &ast.Softbreak{}, paragraph.GetChildren()[3])
	assert.Equal(t, "third line", string(paragraph.GetChildren()[4].(*ast.Text).Literal))

	// inside a blockquote, whitespace is kept
	doc = parseDoc(t, "> quoted\n>  spaced\n")
	splitSoftbreaks(doc)

	blockquote := doc.GetChildren()[0].(*ast.BlockQuote)
	paragraph = blockquote.GetChildren()[0].(*ast.Paragraph)
	require.Len(t, paragraph.GetChildren(), 3)
	assert.Equal(t, "quoted", string(paragraph.GetChildren()[0].(*ast.Text).Literal))
	assert.IsType(t, &ast.Softbreak{}, paragraph.GetChildren()[1])
	assert.Equal(t, " spaced", string(paragraph.GetChildren()[2].(*ast.Text).Literal))

	// hard breaks are left alone
	doc = parseDoc(t, "line  \nnext\n")
	splitSoftbreaks(doc)

	paragraph = doc.GetChildren()[0].(*ast.Paragraph)
	require.Len(t, paragraph.GetChildren(), 3)
	assert.Equal(t, "line", string(paragraph.GetChildren()[0].(*ast.Text).Literal))
	assert.IsType(t, &ast.Hardbreak{}, paragraph.GetChildren()[1])
	assert.Equal(t, "next", string(paragraph.GetChildren()[2].(*ast.Text).Literal))
}

func TestMarkTaskListItems(t *testing.T) {
	doc := parseDoc(t, "- [ ] todo\n- [x] done\n- plain\n")
	markTaskListItems(doc)

	list := doc.GetChildren()[0].(*ast.List)
	require.Len(t, list.GetChildren(), 3)

	first := list.GetChildren()[0].GetChildren()[0].(*ast.Paragraph)
	require.Len(t, first.GetChildren(), 2)
	marker, ok := first.GetChildren()[0].(*TaskMarker)
	require.True(t, ok)
	assert.False(t, marker.Checked)
	assert.Equal(t, "todo", string(first.GetChildren()[1].(*ast.Text).Literal))

	second := list.GetChildren()[1].GetChildren()[0].(*ast.Paragraph)
	marker, ok = second.GetChildren()[0].(*TaskMarker)
	require.True(t, ok)
	assert.True(t, marker.Checked)
	assert.Equal(t, "done", string(second.GetChildren()[1].(*ast.Text).Literal))

	// a plain item is left untouched
	third := list.GetChildren()[2].GetChildren()[0].(*ast.Paragraph)
	require.IsType(t, &ast.Text{}, third.GetChildren()[0])
	assert.Equal(t, "plain", string(third.GetChildren()[0].(*ast.Text).Literal))
}

func TestRenderStripsTerminalEscapes(t *testing.T) {
	// escape sequences in the markdown content must not reach the output
	output := string(Render("hello \x1b[31mred\x1b[0m world", 40, 0))
	assert.NotContains(t, output, "\x1b[31m")
	assert.Contains(t, output, "hello red world")

	// code spans and links
	output = string(Render("`code \x1b[31mred\x1b[0m`", 40, 0))
	assert.NotContains(t, output, "\x1b[31m")

	output = string(Render("[label](\x1b]8;;http://x.com\x07http://x.com\x1b\\)", 40, 0))
	assert.NotContains(t, output, "\x1b]")
}

func TestOrderedListItemNumbering(t *testing.T) {
	// a list not starting at 1 keeps its start number
	output := stripANSI(string(Render("8. eight\n9. nine\n", 40, 0)))
	assert.Contains(t, output, "8. eight")
	assert.Contains(t, output, "9. nine")

	// nested lists are numbered independently
	output = stripANSI(string(Render("- a\n  1. one\n  2. two\n- b\n", 40, 0)))
	assert.Contains(t, output, "1. one")
	assert.Contains(t, output, "2. two")
}

func TestRenderTaskList(t *testing.T) {
	output := stripANSI(string(Render("- [x] done\n- [ ] todo\n", 40, 0)))
	assert.Contains(t, output, "☑ done")
	assert.Contains(t, output, "☐ todo")

	// markers not at the start of the item stay literal
	output = stripANSI(string(Render("- not[ ] a task\n- [y] invalid\n", 40, 0)))
	assert.Contains(t, output, "not[ ] a task")
	assert.Contains(t, output, "[y] invalid")
}
