package markdown

import (
	"strings"
	"unicode"

	"github.com/gomarkdown/markdown/ast"
)

// TaskMarker is the checkbox of a list item like "- [x] done"
type TaskMarker struct {
	ast.Leaf

	Checked bool
}

var _ ast.Node = &TaskMarker{}

func splitSoftbreaks(node ast.Node) {
	container := node.AsContainer()
	if container == nil {
		return
	}

	children := container.Children
	if len(children) == 0 {
		return
	}

	newChildren := make([]ast.Node, 0, len(children))
	for _, child := range children {
		text, ok := child.(*ast.Text)
		if !ok || !shouldSplitSoftbreak(text) {
			splitSoftbreaks(child)
			newChildren = append(newChildren, child)
			continue
		}
		newChildren = append(newChildren, splitSoftbreak(text)...)
	}
	container.SetChildren(newChildren)
}

// shouldSplitSoftbreak reports whether a Text node has a soft break to split
func shouldSplitSoftbreak(text *ast.Text) bool {
	literal := string(text.Literal)
	if !strings.Contains(literal, "\n") || strings.Trim(literal, "\n") == "" {
		return false
	}

	for parent := text.GetParent(); parent != nil; parent = parent.GetParent() {
		switch parent.(type) {
		case *ast.Image, *ast.Link:
			return false
		}
	}

	return true
}

// splitSoftbreak replaces a Text node by its lines separated by Softbreak nodes
func splitSoftbreak(text *ast.Text) []ast.Node {
	lines := strings.Split(string(text.Literal), "\n")

	if shouldCleanText(text) {
		// same trimming rules as removeLineBreak, so the soft break
		// renders as a single space
		for i := range lines {
			switch i {
			case 0:
				lines[i] = strings.TrimRightFunc(lines[i], unicode.IsSpace)
			case len(lines) - 1:
				lines[i] = strings.TrimLeftFunc(lines[i], unicode.IsSpace)
			default:
				lines[i] = strings.TrimFunc(lines[i], unicode.IsSpace)
			}
		}
	}

	parent := text.GetParent()

	nodes := make([]ast.Node, 0, 2*len(lines)-1)
	for i, line := range lines {
		if i > 0 {
			softbreak := &ast.Softbreak{}
			softbreak.SetParent(parent)
			nodes = append(nodes, softbreak)
		}
		text := &ast.Text{Leaf: ast.Leaf{Literal: []byte(line)}}
		text.SetParent(parent)
		nodes = append(nodes, text)
	}
	return nodes
}

func markTaskListItems(node ast.Node) {
	container := node.AsContainer()
	if container == nil {
		return
	}

	for _, child := range container.Children {
		if item, ok := child.(*ast.ListItem); ok {
			markTaskItem(item)
		}
		markTaskListItems(child)
	}
}

func markTaskItem(item *ast.ListItem) {
	// definition lists have no checkboxes
	if item.ListFlags&(ast.ListTypeTerm|ast.ListTypeDefinition) != 0 {
		return
	}

	children := item.GetChildren()
	if len(children) == 0 {
		return
	}
	paragraph, ok := children[0].(*ast.Paragraph)
	if !ok {
		return
	}

	inline := paragraph.GetChildren()
	if len(inline) == 0 {
		return
	}
	text, ok := inline[0].(*ast.Text)
	if !ok {
		return
	}

	checked, content, found := parseTaskMarker(string(text.Literal))
	if !found {
		return
	}

	text.Literal = []byte(content)

	marker := &TaskMarker{Checked: checked}
	marker.SetParent(paragraph)

	paragraph.SetChildren(append([]ast.Node{marker}, inline...))
}

// parseTaskMarker detects a "[ ]", "[x]" or "[X]" marker at the start of
// content
func parseTaskMarker(content string) (checked bool, rest string, found bool) {
	content = strings.TrimLeft(content, " ")
	if len(content) < 3 || content[0] != '[' || content[2] != ']' {
		return false, "", false
	}

	switch content[1] {
	case ' ':
	case 'x', 'X':
		checked = true
	default:
		return false, "", false
	}

	rest = content[3:]
	if rest != "" && rest[0] != ' ' {
		return false, "", false
	}

	return checked, strings.TrimLeft(rest, " "), true
}
