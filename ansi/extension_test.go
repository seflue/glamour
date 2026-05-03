package ansi

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var kindProbeLeaf = ast.NewNodeKind("ProbeLeaf")

type probeLeaf struct{ ast.BaseInline }

func (n *probeLeaf) Kind() ast.NodeKind         { return kindProbeLeaf }
func (n *probeLeaf) Dump(src []byte, lvl int)   { ast.DumpHelper(n, src, lvl, nil, nil) }

var kindProbeContainer = ast.NewNodeKind("ProbeContainer")

type probeContainer struct{ ast.BaseInline }

func (n *probeContainer) Kind() ast.NodeKind        { return kindProbeContainer }
func (n *probeContainer) Dump(src []byte, lvl int)  { ast.DumpHelper(n, src, lvl, nil, nil) }

func renderDoc(t *testing.T, opts Options, build func(doc, para ast.Node)) string {
	t.Helper()
	ar := NewRenderer(opts)
	md := goldmark.New()
	md.SetRenderer(renderer.NewRenderer(
		renderer.WithNodeRenderers(util.Prioritized(ar, 1000)),
	))
	src := []byte("hello")
	doc := md.Parser().Parse(text.NewReader(src))
	para := doc.FirstChild()
	if para == nil {
		t.Fatalf("no paragraph in parsed doc")
	}
	build(doc, para)
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, src, doc); err != nil {
		t.Fatalf("render: %v", err)
	}
	return buf.String()
}

func TestExtension_LeafFactoryDispatched(t *testing.T) {
	opts := Options{
		WordWrap: 80,
		ElementFactories: map[ast.NodeKind]ElementFactory{
			kindProbeLeaf: {
				Build: func(_ ast.Node, _ []byte, _ *ANSIRenderer) Element {
					return Element{Renderer: &BaseElement{Token: "<<LEAF>>"}}
				},
			},
		},
	}
	got := renderDoc(t, opts, func(_, para ast.Node) {
		para.AppendChild(para, &probeLeaf{})
	})
	if !strings.Contains(got, "<<LEAF>>") {
		t.Fatalf("leaf factory not dispatched: %q", got)
	}
}

func TestExtension_ContainerSkipsChildren(t *testing.T) {
	opts := Options{
		WordWrap: 80,
		ElementFactories: map[ast.NodeKind]ElementFactory{
			kindProbeContainer: {
				OwnsChildren: true,
				Build: func(_ ast.Node, _ []byte, _ *ANSIRenderer) Element {
					return Element{Renderer: &BaseElement{Token: "<<C>>"}}
				},
			},
		},
	}
	got := renderDoc(t, opts, func(_, para ast.Node) {
		c := &probeContainer{}
		para.AppendChild(para, c)
		seg := text.NewSegment(0, 5) // "hello"
		c.AppendChild(c, ast.NewTextSegment(seg))
	})
	if !strings.Contains(got, "<<C>>") {
		t.Fatalf("container factory not dispatched: %q", got)
	}
	// The child text "hello" exists in the source twice: once as the paragraph's
	// own text, once as our injected child. With OwnsChildren=true, goldmark's
	// walker must skip the injected one — so "hello" appears exactly once.
	if n := strings.Count(got, "hello"); n != 1 {
		t.Fatalf("OwnsChildren did not suppress child walk: %d hellos in %q", n, got)
	}
}

func TestExtension_ContainerWithoutOwnsChildrenWalks(t *testing.T) {
	opts := Options{
		WordWrap: 80,
		ElementFactories: map[ast.NodeKind]ElementFactory{
			kindProbeContainer: {
				Build: func(_ ast.Node, _ []byte, _ *ANSIRenderer) Element {
					return Element{Renderer: &BaseElement{Token: "<<C>>"}}
				},
			},
		},
	}
	got := renderDoc(t, opts, func(_, para ast.Node) {
		c := &probeContainer{}
		para.AppendChild(para, c)
		seg := text.NewSegment(0, 5)
		c.AppendChild(c, ast.NewTextSegment(seg))
	})
	if n := strings.Count(got, "hello"); n != 2 {
		t.Fatalf("without OwnsChildren the child walk should run: expected 2 hellos, got %d in %q", n, got)
	}
}

func TestExtension_NoFactoryFallsThrough(t *testing.T) {
	opts := Options{WordWrap: 80}
	got := renderDoc(t, opts, func(_, _ ast.Node) {})
	if !strings.Contains(got, "hello") {
		t.Fatalf("baseline render broken: %q", got)
	}
}
