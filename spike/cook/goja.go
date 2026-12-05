package cook

import (
	"fmt"
	"log"

	"github.com/dop251/goja"
)

// Goja runs the bundle in github.com/dop251/goja (pure Go).
type Goja struct {
	vm     *goja.Runtime
	cook   goja.Callable
	bundle *Bundle
	cur    HelperReplay
}

// NewGoja builds a context the way create_es6_context does.
func NewGoja(b *Bundle) (*Goja, error) {
	g := &Goja{vm: goja.New(), bundle: b}
	if err := g.vm.Set("__disgo_log", func(level, msg string) {
		if level != "info" {
			log.Printf("goja %s: %s", level, msg)
		}
	}); err != nil {
		return nil, err
	}
	if err := g.vm.Set("__disgo_helper", g.helper); err != nil {
		return nil, err
	}
	scripts := append([]Script{{"prelude.js", b.PreludeJS()}, {"pretty-text.js", b.Core}}, b.Extras...)
	scripts = append(scripts, Script{"setup.js", b.SetupJS()})
	for _, s := range scripts {
		if _, err := g.vm.RunScript(s.Name, s.Source); err != nil {
			return nil, fmt.Errorf("goja eval %s: %w", s.Name, err)
		}
	}
	fn, ok := goja.AssertFunction(g.vm.Get("__disgo_cook"))
	if !ok {
		return nil, fmt.Errorf("goja: __disgo_cook is not a function")
	}
	g.cook = fn
	return g, nil
}

func (g *Goja) helper(method, args string) string {
	res, err := g.cur.CallJSON(method, []byte(args))
	if err != nil {
		panic(g.vm.NewGoError(err))
	}
	return string(res)
}

// Name implements Engine.
func (g *Goja) Name() string { return "goja" }

// Cook implements Engine.
func (g *Goja) Cook(raw string, opts map[string]any, helpers HelperReplay) (string, error) {
	o, err := g.bundle.OptionsJSON(opts)
	if err != nil {
		return "", err
	}
	g.cur = helpers
	v, err := g.cook(goja.Undefined(), g.vm.ToValue(raw), g.vm.ToValue(string(o)))
	if err != nil {
		return "", err
	}
	return v.String(), nil
}

// Close implements Engine.
func (g *Goja) Close() error { return nil }
