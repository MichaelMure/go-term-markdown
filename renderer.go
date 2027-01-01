package markdown

import (
	"bytes"
	"fmt"
	stdcolor "image/color"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"

	text "github.com/MichaelMure/go-term-text"
	"github.com/alecthomas/chroma"
	"github.com/alecthomas/chroma/formatters"
	"github.com/alecthomas/chroma/lexers"
	"github.com/alecthomas/chroma/styles"
	"github.com/eliukblau/pixterm/pkg/ansimage"
	"github.com/fatih/color"
	"github.com/kyokomi/emoji/v2"
	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	mdrender "github.com/yuin/goldmark/renderer"
	mdtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"

	htmlWalker "github.com/MichaelMure/go-term-markdown/html"
)

/*

Here are the possible cases for the AST. You can render it using PlantUML.

@startuml

(*) --> Document
Blockquote --> Blockquote
Blockquote --> CodeBlock
Blockquote --> List
Blockquote --> Paragraph
CodeSpan --> Text
Document --> Blockquote
Document --> CodeBlock
Document --> FencedCodeBlock
Document --> Heading
Document --> HTMLBlock
Document --> List
Document --> Paragraph
Document --> Table
Document --> TextBlock
Document --> ThematicBreak
Emphasis --> Emphasis
Emphasis --> Text
Heading --> CodeSpan
Heading --> Emphasis
Heading --> Image
Heading --> Link
Heading --> RawHTML
Heading --> Strikethrough
Heading --> Text
Image --> Text
Link --> Image
Link --> Text
ListItem --> List
ListItem --> Paragraph
ListItem --> TextBlock
List --> ListItem
Paragraph --> AutoLink
Paragraph --> CodeSpan
Paragraph --> Emphasis
Paragraph --> Image
Paragraph --> Link
Paragraph --> RawHTML
Paragraph --> Strikethrough
Paragraph --> Text
Strikethrough --> Emphasis
Strikethrough --> Text
TableCell --> CodeSpan
TableCell --> Emphasis
TableCell --> Image
TableCell --> Link
TableCell --> RawHTML
TableCell --> Strikethrough
TableCell --> Text
TableHeader --> TableCell
TableRow --> TableCell
Table --> TableHeader
Table --> TableRow
TextBlock --> AutoLink
TextBlock --> CodeSpan
TextBlock --> Emphasis
TextBlock --> Link
TextBlock --> TaskCheckBox
TextBlock --> Text

@enduml

*/

var _ mdrender.NodeRenderer = &renderer{}

type config struct {
	// maximum line width allowed
	lineWidth int
	// constant left padding to apply
	leftPad int

	// Dithering mode for ansimage
	// Default is fine directly through a terminal
	// DitheringWithBlocks is recommended if a terminal UI library is used
	imageDithering ansimage.DitheringMode

	headingShade levelShadeFmt

	blockQuoteShade levelShadeFmt
}

type renderer struct {
	config

	// all the custom left paddings, without the fixed space from leftPad
	padAccumulator []string

	// one-shot indent for the first line of the inline content
	indent string

	// for Heading, Paragraph, HTMLBlock and TableCell, accumulate the content of
	// the child nodes (Link, Text, Image, formatting ...). The result
	// is then rendered appropriately when exiting the node.
	inlineAccumulator strings.Builder

	// consecutive text nodes are combined before filtering escape sequences
	pendingText strings.Builder

	// record the heading numbering
	headingNumbering headingNumbering

	// record the depth of blockquotes
	blockQuoteLevel int

	linksRefs *linkRefs

	tables []tableState
}

type tableState struct {
	renderer *tableRenderer
	nested   bool
	inHeader bool
}

func (r *renderer) RegisterFuncs(reg mdrender.NodeRendererFuncRegisterer) {
	// blocks
	reg.Register(ast.KindDocument, r.render)
	reg.Register(ast.KindHeading, r.render)
	reg.Register(ast.KindBlockquote, r.render)
	reg.Register(ast.KindCodeBlock, r.render)
	reg.Register(ast.KindFencedCodeBlock, r.render)
	reg.Register(ast.KindHTMLBlock, r.render)
	reg.Register(ast.KindList, r.render)
	reg.Register(ast.KindListItem, r.render)
	reg.Register(ast.KindParagraph, r.render)
	reg.Register(ast.KindTextBlock, r.render)
	reg.Register(ast.KindThematicBreak, r.render)

	// inlines
	reg.Register(ast.KindAutoLink, r.render)
	reg.Register(ast.KindCodeSpan, r.render)
	reg.Register(ast.KindEmphasis, r.render)
	reg.Register(ast.KindImage, r.render)
	reg.Register(ast.KindLink, r.render)
	reg.Register(ast.KindRawHTML, r.render)
	reg.Register(ast.KindText, r.render)
	reg.Register(ast.KindString, r.render)

	// extensions
	reg.Register(extast.KindTaskCheckBox, r.render)
	reg.Register(extast.KindStrikethrough, r.render)
	reg.Register(extast.KindTable, r.render)
	reg.Register(extast.KindTableHeader, r.render)
	reg.Register(extast.KindTableRow, r.render)
	reg.Register(extast.KindTableCell, r.render)
	reg.Register(extast.KindDefinitionList, r.render)
	reg.Register(extast.KindDefinitionTerm, r.render)
	reg.Register(extast.KindDefinitionDescription, r.render)
}

func newRenderer(lineWidth int, leftPad int, opts ...Options) *renderer {
	r := &renderer{
		config: config{
			lineWidth:       lineWidth,
			leftPad:         leftPad,
			headingShade:    shade(defaultHeadingShades),
			blockQuoteShade: shade(defaultQuoteShades),
		},
		padAccumulator: make([]string, 0, 10),
		linksRefs:      newLinkRefs(),
	}
	for _, opt := range opts {
		opt(&r.config)
	}
	return r
}

func (r *renderer) pad() string {
	return strings.Repeat(" ", r.leftPad) + strings.Join(r.padAccumulator, "")
}

func (r *renderer) addPad(pad string) {
	r.padAccumulator = append(r.padAccumulator, pad)
}

func (r *renderer) popPad() {
	r.padAccumulator = r.padAccumulator[:len(r.padAccumulator)-1]
}

func decodeLinkField(source []byte) string {
	var decoded strings.Builder
	Write(&decoded, source)
	return stripANSI(decoded.String())
}

func (r *renderer) flushPendingText() {
	if r.pendingText.Len() == 0 {
		return
	}
	content := stripANSI(r.pendingText.String())
	r.pendingText.Reset()
	r.inlineAccumulator.WriteString(content)
}

func (r *renderer) currentTable() *tableState {
	if len(r.tables) == 0 {
		return nil
	}
	return &r.tables[len(r.tables)-1]
}

func (r *renderer) pushTable(state tableState) {
	r.tables = append(r.tables, state)
}

func (r *renderer) popTable() tableState {
	state := r.tables[len(r.tables)-1]
	r.tables = r.tables[:len(r.tables)-1]
	return state
}

func (r *renderer) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if node.Kind() != ast.KindText {
		r.flushPendingText()
	}

	switch node := node.(type) {
	case *ast.Document:
		if !entering {
			if r.linksRefs.Count() > 0 {
				_, _ = fmt.Fprintln(w)
				r.renderLinkRefsIfAny(w)
			}
		}

	case *ast.Blockquote:
		// set and remove a colored bar on the left
		if entering {
			r.blockQuoteLevel++
			r.addPad(r.blockQuoteShade(r.blockQuoteLevel)("┃ "))
		} else {
			r.blockQuoteLevel--
			r.popPad()
			// extra line break in some cases to separate elements in the terminal
			// rendering.
			if node.Parent().Kind() == ast.KindDocument && node.NextSibling() != nil {
				_, _ = fmt.Fprintln(w)
			}

			// render the links if any after a blockquote attached to the root
			if node.Parent().Kind() == ast.KindDocument {
				r.renderLinkRefsIfAny(w)
			}
		}

	case *ast.List:
		if !entering {
			// extra new line at the end of a list *if* there is something next and
			// we are not in a nested list
			_, parentIsListItem := node.Parent().(*ast.ListItem)
			if !parentIsListItem && node.NextSibling() != nil {
				_, _ = fmt.Fprintln(w)
			}

			// render the links if any after a list attached to the root
			if node.Parent().Kind() == ast.KindDocument {
				r.renderLinkRefsIfAny(w)
			}
		}

	case *ast.ListItem:
		list := node.Parent().(*ast.List)

		// write the prefix, add a padding if needed, and let Paragraph handle the rest
		if entering {
			switch {
			// numbered list
			case list.IsOrdered():
				itemNumber := list.Start
				for sibling := list.FirstChild(); sibling != nil; sibling = sibling.NextSibling() {
					if sibling == node {
						break
					}
					itemNumber++
				}
				prefix := fmt.Sprintf("%d. ", itemNumber)
				r.indent = r.pad() + Green(prefix)
				r.addPad(strings.Repeat(" ", text.Len(prefix)))

			// normal bullet point list
			default:
				r.indent = r.pad() + Green("• ")
				r.addPad("  ")
			}
		} else {
			r.popPad()
		}

	case *extast.TaskCheckBox:
		if entering {
			if node.IsChecked {
				r.inlineAccumulator.WriteString("[X] ")
			} else {
				r.inlineAccumulator.WriteString("[ ] ")
			}
		}

	case *extast.DefinitionList:
		if !entering {
			// extra new line at the end of a def. list *if* there is
			// something next and we are not nested inside a description
			_, parentIsDescription := node.Parent().(*extast.DefinitionDescription)
			if !parentIsDescription && node.NextSibling() != nil {
				_, _ = fmt.Fprintln(w)
			}

			// render the links if any after a definition list attached to the root
			if node.Parent().Kind() == ast.KindDocument {
				r.renderLinkRefsIfAny(w)
			}
		}

	case *extast.DefinitionTerm:
		if entering {
			r.inlineAccumulator.WriteString(greenOn)
		} else {
			r.inlineAccumulator.WriteString(colorOff)
			content := r.inlineAccumulator.String()
			r.inlineAccumulator.Reset()
			out, _ := text.WrapWithPad(content, r.lineWidth, r.pad())
			_, _ = fmt.Fprint(w, out, "\n")
		}

	case *extast.DefinitionDescription:
		if entering {
			r.addPad("  ")
		} else {
			r.popPad()
			_, _ = fmt.Fprintln(w)
		}

	// TextBlock: block of text within something else (ListItem)
	// OR a link ref definition block
	case *ast.TextBlock:
		if isLinkRefDefinition(node) {
			break
		}

		// on exiting, collect and format the accumulated content
		if !entering {
			content := r.inlineAccumulator.String()
			r.inlineAccumulator.Reset()

			var out string
			if r.indent != "" {
				out, _ = text.WrapWithPadIndent(content, r.lineWidth, r.indent, r.pad())
				r.indent = ""
			} else {
				out, _ = text.WrapWithPad(content, r.lineWidth, r.pad())
			}
			_, _ = fmt.Fprint(w, out, "\n")
		}

	// Paragraph: standalone block of text
	case *ast.Paragraph:
		// on exiting, collect and format the accumulated content
		if !entering {
			content := r.inlineAccumulator.String()
			r.inlineAccumulator.Reset()

			// emoji support !
			content = emoji.Sprint(content)

			var out string
			if r.indent != "" {
				out, _ = text.WrapWithPadIndent(content, r.lineWidth, r.indent, r.pad())
				r.indent = ""
			} else {
				out, _ = text.WrapWithPad(content, r.lineWidth, r.pad())
			}
			_, _ = fmt.Fprint(w, out, "\n")

			// extra line break in some cases to separate elements in the terminal
			// rendering.
			if node.Parent().Kind() == ast.KindDocument && node.NextSibling() != nil {
				_, _ = fmt.Fprintln(w)

				// also render the links if any
				r.renderLinkRefsIfAny(w)
			}
		}

	case *ast.Heading:
		if !entering {
			r.renderHeading(w, node.Level)

			// render the links if any
			r.renderLinkRefsIfAny(w)
		}

	case *ast.ThematicBreak:
		if entering {
			r.renderHorizontalRule(w)
		}

	case *ast.Emphasis:
		switch node.Level {
		case 1: // italic
			if entering {
				r.inlineAccumulator.WriteString(italicOn)
			} else {
				r.inlineAccumulator.WriteString(italicOff)
			}
		case 2: // strong/bold
			if entering {
				r.inlineAccumulator.WriteString(boldOn)
			} else {
				// This is super silly but some terminals, instead of having
				// the ANSI code SGR 21 do "bold off" like the logic would guide,
				// do "double underline" instead. This is madness.

				// To resolve that problem, we take a snapshot of the escape state,
				// remove the bold, then output "reset all" + snapshot
				es := text.EscapeState{}
				es.Witness(r.inlineAccumulator.String())
				es.Bold = false
				r.inlineAccumulator.WriteString(resetAll)
				if !es.IsZero() {
					r.inlineAccumulator.WriteString(es.FormatString())
				}
			}
		}

	case *extast.Strikethrough:
		if entering {
			r.inlineAccumulator.WriteString(crossedOutOn)
		} else {
			r.inlineAccumulator.WriteString(crossedOutOff)
		}

	case *ast.Link:
		// links are forced into the inline ref (no destination) + list style later
		// list of refs is written later when convenient
		if entering {
			r.inlineAccumulator.WriteString("[")
		} else {
			label := r.linksRefs.Add(decodeLinkField(node.Destination), decodeLinkField(node.Title))
			r.inlineAccumulator.WriteString("][")
			r.inlineAccumulator.WriteString(label)
			r.inlineAccumulator.WriteString("]")
		}

	case *ast.AutoLink:
		// like Link, the URL goes into the link reference list
		// the visible text is the URL or email itself
		if entering {
			r.inlineAccumulator.WriteString("[")
			r.inlineAccumulator.WriteString(stripANSI(string(node.Label(source))))
		} else {
			destination := stripANSI(string(node.URL(source)))
			if node.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(strings.ToLower(destination), "mailto:") {
				destination = "mailto:" + destination
			}
			label := r.linksRefs.Add(destination, "")
			r.inlineAccumulator.WriteString("][")
			r.inlineAccumulator.WriteString(label)
			r.inlineAccumulator.WriteString("]")
		}

	case *ast.Image:
		// if it's attached to the root (ie, not inline) we shitty render it
		// ^ alive internet theory 🥰
		t, nextIsText := node.NextSibling().(*ast.Text)
		nextIsSoftBreak := nextIsText && t.SoftLineBreak()
		isRootImage := node.Parent().Kind() == ast.KindParagraph && node.PreviousSibling() == nil && (node.NextSibling() == nil || nextIsSoftBreak)

		if isRootImage {
			if entering {
				_ = r.renderImage(&r.inlineAccumulator, r.lineWidth-r.leftPad, decodeLinkField(node.Destination))
				r.inlineAccumulator.WriteString("![")
			} else {
				label := r.linksRefs.Add(decodeLinkField(node.Destination), decodeLinkField(node.Title))
				r.inlineAccumulator.WriteString("][")
				r.inlineAccumulator.WriteString(label)
				r.inlineAccumulator.WriteString("]")
				r.inlineAccumulator.WriteString("\n")
			}
			return ast.WalkContinue, nil
		}

		if entering {
			r.inlineAccumulator.WriteString("![")
		} else {
			label := r.linksRefs.Add(decodeLinkField(node.Destination), decodeLinkField(node.Title))
			r.inlineAccumulator.WriteString("][")
			r.inlineAccumulator.WriteString(label)
			r.inlineAccumulator.WriteString("]")
		}

	// a single inline piece of text
	case *ast.Text:
		if entering {
			if node.IsRaw() {
				r.flushPendingText()
				val := stripANSI(string(node.Segment.Value(source)))
				RawWrite(&r.inlineAccumulator, []byte(val))
			} else {
				var decoded strings.Builder
				Write(&decoded, node.Segment.Value(source))
				r.pendingText.WriteString(decoded.String())

				// the parser remove all new lines so we need to put them back on
				// softbreak.
				if node.HardLineBreak() || node.SoftLineBreak() {
					r.flushPendingText()
					r.inlineAccumulator.WriteByte('\n')
				}
			}
		}

	case *ast.FencedCodeBlock:
		if entering {
			r.renderCodeBlock(w, source, node.Lines(), string(node.Language(source)))
		} else {
			// extra line break in some cases to separate elements in the terminal
			// rendering.
			if node.Parent().Kind() == ast.KindDocument && node.NextSibling() != nil {
				_, _ = fmt.Fprintln(w)
			}
		}

	case *ast.CodeBlock:
		if entering {
			r.renderCodeBlock(w, source, node.Lines(), "")
		} else {
			// extra line break in some cases to separate elements in the terminal
			// rendering.
			if node.Parent().Kind() == ast.KindDocument && node.NextSibling() != nil {
				_, _ = fmt.Fprintln(w)
			}
		}

	case *ast.CodeSpan:
		if entering {
			for c := node.FirstChild(); c != nil; c = c.NextSibling() {
				segment := c.(*ast.Text).Segment
				value := stripANSI(string(segment.Value(source)))
				if strings.HasSuffix(value, "\n") {
					r.inlineAccumulator.WriteString(BlueBgItalic(value[:len(value)-1]))
					if c != node.LastChild() {
						r.inlineAccumulator.Write([]byte(" "))
					}
				} else {
					r.inlineAccumulator.WriteString(BlueBgItalic(value))
				}
			}
			return ast.WalkSkipChildren, nil
		}

	case *ast.HTMLBlock:
		if entering {
			r.renderHTMLBlock(w, source, node)
		}

	// something that looks like a HTML tag
	// Sadly even when concatenated they are parsed into independent pieces in the AST,
	// which sort of make sense because where does a "piece of HTML" end within a block
	// of text ? What happen when the closing tag don't match ?
	case *ast.RawHTML:
		if entering {
			content := stripANSI(accumulateSegments(node.Segments, source))
			r.inlineAccumulator.WriteString(Red(content))
		}

	case *extast.Table:
		if entering {
			r.pushTable(tableState{renderer: newTableRenderer()})
		} else {
			state := r.popTable()
			if state.renderer != nil {
				state.renderer.Render(w, r.leftPad, r.lineWidth)
			}

			// render the links if any (table is always attached to the root)
			r.renderLinkRefsIfAny(w)
		}

	case *extast.TableCell:
		if !entering {
			state := r.currentTable()
			if state == nil || state.nested || state.renderer == nil {
				break
			}

			content := r.inlineAccumulator.String()
			r.inlineAccumulator.Reset()

			align := CellAlignLeft
			switch node.Alignment {
			case extast.AlignRight:
				align = CellAlignRight
			case extast.AlignCenter:
				align = CellAlignCenter
			}

			if node.Parent().Kind() == extast.KindTableHeader {
				state.renderer.AddHeaderCell(content, align)
			} else {
				state.renderer.AddBodyCell(content, CellAlignCopyHeader)
			}
		}

	case *extast.TableHeader:
		// nothing to do

	case *extast.TableRow:
		if entering {
			if state := r.currentTable(); state != nil && !state.nested && state.renderer != nil {
				state.renderer.NextBodyRow()
			}
		}

	case *ast.String:
		panic("this type is for the typographer extension which is not enabled ")

	default:
		panic(fmt.Sprintf("Unknown node type %T", node))
	}

	return ast.WalkContinue, nil
}

func (r *renderer) renderHorizontalRule(w io.Writer) {
	width := max(0, r.lineWidth-text.Len(r.pad()))
	_, _ = fmt.Fprintf(w, "%s%s\n\n", r.pad(), strings.Repeat("─", width))
}

// level = 1 = h1 = title
// level = 2 = h2
// ...
func (r *renderer) renderHeading(w io.Writer, level int) {
	content := r.inlineAccumulator.String()
	r.inlineAccumulator.Reset()

	// render the full line with the headingNumbering
	r.headingNumbering.Observe(level)
	if level != 1 {
		content = fmt.Sprintf("%s %s", r.headingNumbering.Render(), content)
	}

	if level == 1 { // = title
		innerWidth := r.lineWidth - text.Len(r.pad()) - 2
		if innerWidth < 1 {
			wrapped, _ := text.WrapWithPad(content, r.lineWidth, r.pad())
			_, _ = fmt.Fprintln(w, wrapped)
			_, _ = fmt.Fprintln(w)
			return
		}

		// wrap if needed
		wrapped, lines := text.WrapWithPadAlign(content, innerWidth, "", text.AlignCenter)
		split := strings.Split(wrapped, "\n")

		_, _ = fmt.Fprintf(w, "%s╔%s╗\n", r.pad(), strings.Repeat("═", innerWidth))
		for i := 0; i < lines; i++ {
			_, _ = fmt.Fprintf(w, "%s║%s", r.pad(), split[i])
			_, _ = fmt.Fprintf(w, "%s║\n", strings.Repeat(" ", innerWidth-text.Len(split[i])))
		}
		_, _ = fmt.Fprintf(w, "%s╚%s╝\n", r.pad(), strings.Repeat("═", innerWidth))
	} else {
		content = r.headingShade(level)(content)
		// wrap if needed
		wrapped, _ := text.WrapWithPad(content, r.lineWidth, r.pad())
		_, _ = fmt.Fprintln(w, wrapped)
	}

	_, _ = fmt.Fprintln(w)
}

func (r *renderer) renderCodeBlock(w io.Writer, source []byte, lines *mdtext.Segments, language string) {
	code := stripANSI(accumulateSegments(lines, source))
	// code = strings.TrimSuffix(code, "\n")

	var lexer chroma.Lexer
	// try to get the lexer from the language tag if any
	if len(language) > 0 {
		lexer = lexers.Get(language)
	}
	// fallback on detection
	if lexer == nil {
		lexer = lexers.Analyse(code)
	}
	// all failed :-(
	if lexer == nil {
		lexer = lexers.Fallback
	}
	// simplify the lexer output
	lexer = chroma.Coalesce(lexer)

	var formatter chroma.Formatter
	if color.NoColor {
		formatter = formatters.Fallback
	} else {
		formatter = formatters.TTY8
	}

	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		// Something failed, falling back to no highlight render
		r.renderFormattedCodeBlock(w, code)
		return
	}

	buf := &bytes.Buffer{}

	err = formatter.Format(buf, styles.Pygments, iterator)
	if err != nil {
		// Something failed, falling back to no highlight render
		r.renderFormattedCodeBlock(w, code)
		return
	}

	r.renderFormattedCodeBlock(w, buf.String())
}

func (r *renderer) renderFormattedCodeBlock(w io.Writer, code string) {
	// remove the trailing line break
	code = strings.TrimRight(code, "\n")

	r.addPad(GreenBold("┃ "))
	output, _ := text.WrapWithPad(code, r.lineWidth, r.pad())
	r.popPad()

	_, _ = fmt.Fprintln(w, output)
}

func (r *renderer) renderHTMLBlock(w io.Writer, source []byte, node *ast.HTMLBlock) {
	var buf bytes.Buffer

	flushInline := func() {
		if r.inlineAccumulator.Len() <= 0 {
			return
		}
		content := r.inlineAccumulator.String()
		r.inlineAccumulator.Reset()
		out, _ := text.WrapWithPad(content, r.lineWidth, r.pad())
		_, _ = fmt.Fprint(&buf, out, "\n\n")
	}

	data := accumulateSegments(node.Lines(), source)
	doc, err := html.Parse(strings.NewReader(data))
	if err != nil {
		// if there is a parsing error, fallback to a simple render
		r.inlineAccumulator.Reset()
		content := Red(stripANSI(data))
		out, _ := text.WrapWithPad(content, r.lineWidth, r.pad())
		_, _ = fmt.Fprint(w, out, "\n\n")
		return
	}

	htmlWalker.WalkFunc(doc, func(node *html.Node, entering bool) htmlWalker.WalkStatus {
		// if node.Type != html.TextNode {
		// 	fmt.Println(node.Type, "(", node.Data, ")", entering)
		// }

		switch node.Type {
		case html.CommentNode, html.DoctypeNode:
			// Not rendered

		case html.DocumentNode:

		case html.ElementNode:
			switch node.Data {
			case "html", "body":
				return htmlWalker.GoToNext

			case "head":
				return htmlWalker.SkipChildren

			case "div", "p":
				if entering {
					flushInline()
				} else {
					content := r.inlineAccumulator.String()
					r.inlineAccumulator.Reset()
					if len(content) == 0 {
						return htmlWalker.GoToNext
					}
					// remove all line breaks, those are fully managed in HTML
					content = strings.Replace(content, "\n", "", -1)
					align := getDivHTMLAttr(node.Attr)
					content, _ = text.WrapWithPadAlign(content, r.lineWidth, r.pad(), align)
					_, _ = fmt.Fprint(&buf, content, "\n\n")
				}

			case "h1":
				if !entering {
					r.renderHeading(&buf, 1)
				}
			case "h2":
				if !entering {
					r.renderHeading(&buf, 2)
				}
			case "h3":
				if !entering {
					r.renderHeading(&buf, 3)
				}
			case "h4":
				if !entering {
					r.renderHeading(&buf, 4)
				}
			case "h5":
				if !entering {
					r.renderHeading(&buf, 5)
				}
			case "h6":
				if !entering {
					r.renderHeading(&buf, 6)
				}

			case "hr":
				flushInline()
				r.renderHorizontalRule(&buf)

			case "ul", "ol":
				if !entering {
					if node.NextSibling == nil {
						_, _ = fmt.Fprint(&buf, "\n")
						return htmlWalker.GoToNext
					}
					switch node.NextSibling.Data {
					case "ul", "ol":
					default:
						_, _ = fmt.Fprint(&buf, "\n")
					}
				}

			case "li":
				if entering {
					switch node.Parent.Data {
					case "ul":
						r.indent = r.pad() + Green("• ")
						r.addPad("  ")

					case "ol":
						itemNumber := 1
						previous := node.PrevSibling
						for previous != nil {
							itemNumber++
							previous = previous.PrevSibling
						}
						prefix := fmt.Sprintf("%d. ", itemNumber)
						r.indent = r.pad() + Green(prefix)
						r.addPad(strings.Repeat(" ", text.Len(prefix)))

					default:
						r.inlineAccumulator.WriteString(Red(stripANSI(renderRawHtml(node))))
						return htmlWalker.SkipChildren
					}
				} else {
					switch node.Parent.Data {
					case "ul", "ol":
						content := r.inlineAccumulator.String()
						r.inlineAccumulator.Reset()
						out, _ := text.WrapWithPadIndent(content, r.lineWidth, r.indent, r.pad())
						r.indent = ""
						_, _ = fmt.Fprint(&buf, out, "\n")
						r.popPad()
					}
				}

			case "a":
				if entering {
					r.inlineAccumulator.WriteString("[")
				} else {
					href, alt := getAHTMLAttr(node.Attr)
					r.inlineAccumulator.WriteString("](")
					r.inlineAccumulator.WriteString(Blue(stripANSI(href)))
					if len(alt) > 0 {
						r.inlineAccumulator.WriteString(" ")
						r.inlineAccumulator.WriteString(stripANSI(alt))
					}
					r.inlineAccumulator.WriteString(")")
				}

			case "br":
				if entering {
					r.inlineAccumulator.WriteString("\n")
				}

			case "table":
				if entering {
					nested := len(r.tables) > 0
					if !nested {
						flushInline()
					}
					state := tableState{nested: nested}
					if !nested {
						state.renderer = newTableRenderer()
					}
					r.pushTable(state)
				} else {
					state := r.popTable()
					if !state.nested && state.renderer != nil {
						state.renderer.Render(&buf, r.leftPad, r.lineWidth)
					}
				}

			case "thead", "tbody":
				// nothing to do

			case "tr":
				state := r.currentTable()
				if state == nil || state.nested || state.renderer == nil {
					return htmlWalker.GoToNext
				}
				if entering {
					state.inHeader = node.Parent != nil && node.Parent.Data == "thead"
					if !state.inHeader {
						state.renderer.NextBodyRow()
					}
				} else {
					state.inHeader = false
				}

			case "th":
				if !entering {
					state := r.currentTable()
					if state == nil || state.nested || state.renderer == nil {
						return htmlWalker.GoToNext
					}
					content := r.inlineAccumulator.String()
					r.inlineAccumulator.Reset()

					align := getTdHTMLAttr(node.Attr)
					state.renderer.AddHeaderCell(content, align)
				}

			case "td":
				if !entering {
					state := r.currentTable()
					if state == nil || state.nested || state.renderer == nil {
						return htmlWalker.GoToNext
					}
					content := r.inlineAccumulator.String()
					r.inlineAccumulator.Reset()

					align := getTdHTMLAttr(node.Attr)
					if state.inHeader {
						state.renderer.AddHeaderCell(content, align)
					} else {
						state.renderer.AddBodyCell(content, align)
					}
				}

			case "strong", "b":
				if entering {
					r.inlineAccumulator.WriteString(boldOn)
				} else {
					// This is super silly but some terminals, instead of having
					// the ANSI code SGR 21 do "bold off" like the logic would guide,
					// do "double underline" instead. This is madness.

					// To resolve that problem, we take a snapshot of the escape state,
					// remove the bold, then output "reset all" + snapshot
					es := text.EscapeState{}
					es.Witness(r.inlineAccumulator.String())
					es.Bold = false
					r.inlineAccumulator.WriteString(resetAll)
					r.inlineAccumulator.WriteString(es.FormatString())
				}

			case "i", "em":
				if entering {
					r.inlineAccumulator.WriteString(italicOn)
				} else {
					r.inlineAccumulator.WriteString(italicOff)
				}

			case "s":
				if entering {
					r.inlineAccumulator.WriteString(crossedOutOn)
				} else {
					r.inlineAccumulator.WriteString(crossedOutOff)
				}

			default:
				r.inlineAccumulator.WriteString(Red(stripANSI(renderRawHtml(node))))
			}

		case html.TextNode:
			t := stripANSI(strings.TrimSpace(node.Data))
			t = strings.ReplaceAll(t, "\n", "")
			r.inlineAccumulator.WriteString(t)

		default:
			panic("unhandled case")
		}

		return htmlWalker.GoToNext
	})

	flushInline()
	_, _ = fmt.Fprint(w, buf.String())
	r.inlineAccumulator.Reset()

	// 		// dl + (dt+dd)
	//
	// 		// details
	// 		// summary
	//
}

func (r *renderer) renderLinkRefsIfAny(w io.Writer) {
	r.linksRefs.Render(w, r.leftPad, r.lineWidth)
	r.linksRefs.Reset()
}

func getDivHTMLAttr(attrs []html.Attribute) text.Alignment {
	for _, attr := range attrs {
		switch attr.Key {
		case "align":
			switch attr.Val {
			case "left":
				return text.AlignLeft
			case "center":
				return text.AlignCenter
			case "right":
				return text.AlignRight
			}
		}
	}
	return text.AlignLeft
}

func getImgHTMLAttr(attrs []html.Attribute) (src, title string) {
	for _, attr := range attrs {
		switch attr.Key {
		case "src":
			src = attr.Val
		case "alt":
			title = attr.Val
		}
	}
	return
}

func getAHTMLAttr(attrs []html.Attribute) (href, alt string) {
	for _, attr := range attrs {
		switch attr.Key {
		case "href":
			href = attr.Val
		case "alt":
			alt = attr.Val
		}
	}
	return
}

func getTdHTMLAttr(attrs []html.Attribute) CellAlign {
	for _, attr := range attrs {
		switch attr.Key {
		case "align":
			switch attr.Val {
			case "right":
				return CellAlignRight
			case "left":
				return CellAlignLeft
			case "center":
				return CellAlignCenter
			}

		case "style":
			for _, pair := range strings.Split(attr.Val, " ") {
				split := strings.Split(pair, ":")
				if split[0] != "text-align" || len(split) != 2 {
					continue
				}
				switch split[1] {
				case "right":
					return CellAlignRight
				case "left":
					return CellAlignLeft
				case "center":
					return CellAlignCenter
				}
			}
		}
	}
	return CellAlignLeft
}

func renderRawHtml(node *html.Node) string {
	var result strings.Builder
	openContent := make([]string, 0, 8)

	openContent = append(openContent, node.Data)
	for _, attr := range node.Attr {
		openContent = append(openContent, fmt.Sprintf("%s=\"%s\"", attr.Key, attr.Val))
	}

	result.WriteString("<")
	result.WriteString(strings.Join(openContent, " "))

	if node.FirstChild == nil {
		result.WriteString("/>")
		return result.String()
	}

	result.WriteString(">")

	child := node.FirstChild
	for child != nil {
		if child.Type == html.TextNode {
			t := strings.TrimSpace(child.Data)
			result.WriteString(t)
			child = child.NextSibling
			continue
		}

		switch node.Data {
		case "ul", "p":
			result.WriteString("\n  ")
		}

		result.WriteString(renderRawHtml(child))
		child = child.NextSibling
	}

	switch node.Data {
	case "ul", "p":
		result.WriteString("\n")
	}

	result.WriteString("</")
	result.WriteString(node.Data)
	result.WriteString(">")

	return result.String()
}

func (r *renderer) renderImage(w io.Writer, width int, dest string) error {
	dest = stripANSI(dest)
	reader, err := imageFromDestination(dest)
	if err != nil {
		return err
	}
	defer reader.Close()

	if r.imageDithering == ansimage.DitheringWithChars || r.imageDithering == ansimage.DitheringWithBlocks {
		// not sure why this is needed by ansimage
		// x *= 4
	}

	img, err := ansimage.NewScaledFromReader(reader, math.MaxInt32, width,
		stdcolor.Black, ansimage.ScaleModeFit, r.imageDithering)
	if err != nil {
		return err
	}

	rendered := strings.TrimSpace(img.Render())

	_, _ = io.WriteString(w, rendered)
	_, _ = io.WriteString(w, "\n")
	return nil
}

// TODO: make image size cap customiseable (?)
const maxImageSize = 10 << 20 // 10 MiB

// reads at most maxImageSize bytes, then closes the underlying source
type limitedReader struct {
	io.Reader
	io.Closer
}

func imageFromDestination(dest string) (io.ReadCloser, error) {
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	if strings.HasPrefix(dest, "http://") || strings.HasPrefix(dest, "https://") {
		res, err := client.Get(dest)
		if err != nil {
			return nil, err
		}
		if res.StatusCode != http.StatusOK {
			_ = res.Body.Close()
			return nil, fmt.Errorf("http: %v", http.StatusText(res.StatusCode))
		}

		return limitedReader{io.LimitReader(res.Body, maxImageSize), res.Body}, nil
	}

	file, err := os.Open(dest)
	if err != nil {
		return nil, err
	}
	return limitedReader{io.LimitReader(file, maxImageSize), file}, nil
}

func removeLineBreak(text string) string {
	lines := strings.Split(text, "\n")

	if len(lines) <= 1 {
		return text
	}

	for i, l := range lines {
		switch i {
		case 0:
			lines[i] = strings.TrimRightFunc(l, unicode.IsSpace)
		case len(lines) - 1:
			lines[i] = strings.TrimLeftFunc(l, unicode.IsSpace)
		default:
			lines[i] = strings.TrimFunc(l, unicode.IsSpace)
		}
	}
	return strings.Join(lines, " ")
}

func accumulateSegments(lines *mdtext.Segments, source []byte) string {
	var builder strings.Builder
	l := lines.Len()
	for i := 0; i < l; i++ {
		line := lines.At(i)
		builder.Write(line.Value(source))
	}
	return builder.String()
}

func isLinkRefDefinition(node ast.Node) bool {
	// Don't ask me why but somehow the parser return an empty
	// TextBlock when a Link reference definition block happen.

	// Yes, this makes me sad as well

	tb, ok := node.(*ast.TextBlock)

	if ok && tb.Lines().Len() == 0 &&
		node.Parent() != nil &&
		node.Parent().Kind() == ast.KindDocument {
		return true
	}
	return false
}
