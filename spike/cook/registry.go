package cook

import "fmt"

// Config tunes engine construction.
type Config struct {
	// Recycle disposes and re-creates the engine's isolate and context
	// every Recycle cooks (0 = never). Only v8go honours it.
	Recycle int
}

// StatsReporter is implemented by engines with extra counters for results.json.
type StatsReporter interface {
	Stats() map[string]any
}

type constructor struct {
	variant string
	build   func(*Bundle, Config) (Engine, error)
}

// engines is filled by each engine file; v8go registers only with -tags v8go.
var engines = map[string]constructor{
	"goja": {"github.com/dop251/goja", func(b *Bundle, _ Config) (Engine, error) { return NewGoja(b) }},
	"node": {"node sidecar (node-host.mjs)", func(b *Bundle, _ Config) (Engine, error) { return NewNode(b) }},
}

// NewEngine builds the named engine over b.
func NewEngine(name string, b *Bundle, c Config) (Engine, error) {
	k, ok := engines[name]
	if !ok {
		return nil, fmt.Errorf("engine %q not available in this build (v8go needs -tags v8go and cgo)", name)
	}
	return k.build(b, c)
}

// EngineVariant names the library behind an engine.
func EngineVariant(name string) string { return engines[name].variant }
