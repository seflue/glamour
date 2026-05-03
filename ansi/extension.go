package ansi

import (
	"github.com/yuin/goldmark/ast"
)

// ElementFactory creates a render Element for nodes of a custom AST kind.
// Factories are registered through Options.ElementFactories and let callers
// teach Glamour how to render AST nodes produced by goldmark extensions it
// does not otherwise know about.
type ElementFactory struct {
	// OwnsChildren marks the factory's node as a container whose descendants
	// are rendered by Build itself. When set, goldmark's walker skips the
	// children, mirroring how built-in inline elements like Emphasis handle
	// their inline content.
	OwnsChildren bool

	// Build returns the Element used to render the node. The renderer is
	// passed so container factories can recurse via tr.NewElement(child, source).
	Build func(node ast.Node, source []byte, tr *ANSIRenderer) Element
}
