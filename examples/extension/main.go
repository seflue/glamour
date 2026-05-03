// Demonstrates glamour.WithCustomRenderer by teaching Glamour to render
// <span style="color:NAME">…</span> as colored inline text.
package main

import (
	"bytes"
	"fmt"
	"io"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/seflue/glamour/v2"
	"github.com/seflue/glamour/v2/ansi"
)

var kindColorSpan = ast.NewNodeKind("ColorSpan")

type colorSpanNode struct {
	ast.BaseInline
	color string
}

func (n *colorSpanNode) Kind() ast.NodeKind        { return kindColorSpan }
func (n *colorSpanNode) Dump(src []byte, lvl int)  { ast.DumpHelper(n, src, lvl, nil, nil) }

type colorSpanParser struct{}

func (colorSpanParser) Trigger() []byte { return []byte{'<'} }

func (colorSpanParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, segment := block.PeekLine()
	openPrefix := []byte(`<span style="color:`)
	if !bytes.HasPrefix(line, openPrefix) {
		return nil
	}
	rest := line[len(openPrefix):]
	endColor := bytes.IndexByte(rest, '"')
	if endColor <= 0 {
		return nil
	}
	color := string(rest[:endColor])
	rest = rest[endColor:]
	if !bytes.HasPrefix(rest, []byte(`">`)) {
		return nil
	}
	rest = rest[2:]
	endTag := []byte(`</span>`)
	endIdx := bytes.Index(rest, endTag)
	if endIdx < 0 {
		return nil
	}
	innerStart := segment.Start + len(openPrefix) + endColor + 2
	innerStop := innerStart + endIdx
	totalLen := len(openPrefix) + endColor + 2 + endIdx + len(endTag)

	n := &colorSpanNode{color: color}
	n.AppendChild(n, ast.NewTextSegment(text.NewSegment(innerStart, innerStop)))
	block.Advance(totalLen)
	return n
}

type colorSpanExtender struct{}

func (colorSpanExtender) Extend(md goldmark.Markdown) {
	md.Parser().AddOptions(parser.WithInlineParsers(
		util.Prioritized(colorSpanParser{}, 99), // beat goldmark's default RawHTML inline parser
	))
}

type colorSpanElement struct {
	color    string
	children []ansi.ElementRenderer
}

func (e *colorSpanElement) Render(w io.Writer, ctx ansi.RenderContext) error {
	style := ansi.StylePrimitive{Color: &e.color}
	for _, child := range e.children {
		if r, ok := child.(ansi.StyleOverriderElementRenderer); ok {
			if err := r.StyleOverrideRender(w, ctx, style); err != nil {
				return fmt.Errorf("color span: %w", err)
			}
			continue
		}
		if err := child.Render(w, ctx); err != nil {
			return fmt.Errorf("color span: %w", err)
		}
	}
	return nil
}

func colorSpanFactory(node ast.Node, source []byte, tr *ansi.ANSIRenderer) ansi.Element {
	n := node.(*colorSpanNode)
	var children []ansi.ElementRenderer
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		children = append(children, tr.NewElement(c, source).Renderer)
	}
	return ansi.Element{
		Renderer: &colorSpanElement{color: n.color, children: children},
	}
}

func main() {
	in := `# Custom element via WithCustomRenderer

This word is <span style="color:#ff5555">red</span>, this one is
<span style="color:#50fa7b">green</span>, and this one is
<span style="color:#8be9fd">blue</span>.

Tags the parser doesn't recognise are stripped as before:
hello <em>world</em>.
`

	r, _ := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithCustomRenderer(
			colorSpanExtender{},
			map[ast.NodeKind]ansi.ElementFactory{
				kindColorSpan: {
					OwnsChildren: true,
					Build:        colorSpanFactory,
				},
			},
		),
	)
	out, _ := r.Render(in)
	fmt.Print(out)
}
