package cook

import "fmt"

type constructor struct {
	variant string
	build   func(*Bundle) (Engine, error)
}

// engines is filled by each engine file; v8go registers only in cgo builds.
var engines = map[string]constructor{
	"goja": {"github.com/dop251/goja", func(b *Bundle) (Engine, error) { return NewGoja(b) }},
	"node": {"node sidecar (node-host.mjs)", func(b *Bundle) (Engine, error) { return NewNode(b) }},
}

// NewEngine builds the named engine over b.
func NewEngine(name string, b *Bundle) (Engine, error) {
	c, ok := engines[name]
	if !ok {
		return nil, fmt.Errorf("engine %q not available in this build (v8go needs cgo)", name)
	}
	return c.build(b)
}

// EngineVariant names the library behind an engine.
func EngineVariant(name string) string { return engines[name].variant }
