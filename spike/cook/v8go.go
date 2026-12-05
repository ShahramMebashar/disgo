//go:build cgo

package cook

import (
	"fmt"
	"log"

	v8 "rogchap.com/v8go"
)

func init() {
	engines["v8go"] = constructor{"rogchap.com/v8go v0.9.0", func(b *Bundle) (Engine, error) { return NewV8go(b) }}
}

// V8go runs the bundle in V8 through rogchap.com/v8go (cgo).
type V8go struct {
	iso    *v8.Isolate
	ctx    *v8.Context
	cook   *v8.Function
	bundle *Bundle
	cur    HelperReplay
}

// NewV8go builds a context the way create_es6_context does.
func NewV8go(b *Bundle) (*V8go, error) {
	e := &V8go{iso: v8.NewIsolate(), bundle: b}
	global := v8.NewObjectTemplate(e.iso)
	logFn := v8.NewFunctionTemplate(e.iso, func(info *v8.FunctionCallbackInfo) *v8.Value {
		if a := info.Args(); len(a) == 2 && a[0].String() != "info" {
			log.Printf("v8go %s: %s", a[0].String(), a[1].String())
		}
		return nil
	})
	if err := global.Set("__disgo_log", logFn); err != nil {
		return nil, err
	}
	if err := global.Set("__disgo_helper", v8.NewFunctionTemplate(e.iso, e.helper)); err != nil {
		return nil, err
	}
	e.ctx = v8.NewContext(e.iso, global)
	scripts := append([]Script{{"prelude.js", b.PreludeJS()}, {"pretty-text.js", b.Core}}, b.Extras...)
	scripts = append(scripts, Script{"setup.js", b.SetupJS()})
	for _, s := range scripts {
		if _, err := e.ctx.RunScript(s.Source, s.Name); err != nil {
			_ = e.Close()
			return nil, fmt.Errorf("v8go eval %s: %w", s.Name, err)
		}
	}
	v, err := e.ctx.Global().Get("__disgo_cook")
	if err == nil {
		e.cook, err = v.AsFunction()
	}
	if err != nil {
		_ = e.Close()
		return nil, fmt.Errorf("v8go: __disgo_cook: %w", err)
	}
	return e, nil
}

func (e *V8go) helper(info *v8.FunctionCallbackInfo) *v8.Value {
	a := info.Args()
	if len(a) != 2 {
		return e.throw("__disgo_helper needs (method, argsJSON)")
	}
	res, err := e.cur.CallJSON(a[0].String(), []byte(a[1].String()))
	if err != nil {
		return e.throw(err.Error())
	}
	v, err := v8.NewValue(e.iso, string(res))
	if err != nil {
		return e.throw(err.Error())
	}
	return v
}

func (e *V8go) throw(msg string) *v8.Value {
	v, _ := v8.NewValue(e.iso, msg)
	return e.iso.ThrowException(v)
}

// Name implements Engine.
func (e *V8go) Name() string { return "v8go" }

// Cook implements Engine.
func (e *V8go) Cook(raw string, opts map[string]any, helpers HelperReplay) (string, error) {
	o, err := e.bundle.OptionsJSON(opts)
	if err != nil {
		return "", err
	}
	e.cur = helpers
	text, err := v8.NewValue(e.iso, raw)
	if err != nil {
		return "", err
	}
	optJSON, err := v8.NewValue(e.iso, string(o))
	if err != nil {
		return "", err
	}
	v, err := e.cook.Call(v8.Undefined(e.iso), text, optJSON)
	if err != nil {
		return "", err
	}
	return v.String(), nil
}

// Close implements Engine.
func (e *V8go) Close() error {
	if e.ctx != nil {
		e.ctx.Close()
	}
	e.iso.Dispose()
	return nil
}
