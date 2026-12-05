//go:build v8go

package cook

import (
	"fmt"
	"log"
	"time"

	v8 "rogchap.com/v8go"
)

func init() {
	engines["v8go"] = constructor{"rogchap.com/v8go v0.9.0 (V8 11.1)", func(b *Bundle, c Config) (Engine, error) {
		return NewV8go(b, c.Recycle)
	}}
}

// V8go runs the bundle in V8 through rogchap.com/v8go (cgo). v8go keeps every
// Value alive until its Context closes, so the isolate and context are
// re-created every recycle cooks to bound memory.
type V8go struct {
	iso     *v8.Isolate
	ctx     *v8.Context
	cook    *v8.Function
	bundle  *Bundle
	cur     HelperReplay
	recycle int
	cooks   int // since the last (re)init
	reinits []time.Duration
}

// NewV8go builds a context the way create_es6_context does.
func NewV8go(b *Bundle, recycle int) (*V8go, error) {
	e := &V8go{bundle: b, recycle: recycle}
	if err := e.init(); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *V8go) init() error {
	e.iso = v8.NewIsolate()
	global := v8.NewObjectTemplate(e.iso)
	logFn := v8.NewFunctionTemplate(e.iso, func(info *v8.FunctionCallbackInfo) *v8.Value {
		if a := info.Args(); len(a) == 2 && a[0].String() != "info" {
			log.Printf("v8go %s: %s", a[0].String(), a[1].String())
		}
		return nil
	})
	if err := global.Set("__disgo_log", logFn); err != nil {
		return err
	}
	if err := global.Set("__disgo_helper", v8.NewFunctionTemplate(e.iso, e.helper)); err != nil {
		return err
	}
	e.ctx = v8.NewContext(e.iso, global)
	for _, s := range e.bundle.Scripts() {
		if _, err := e.ctx.RunScript(s.Source, s.Name); err != nil {
			e.dispose()
			return fmt.Errorf("v8go eval %s: %w", s.Name, err)
		}
	}
	v, err := e.ctx.Global().Get("__disgo_cook")
	if err == nil {
		e.cook, err = v.AsFunction()
	}
	if err != nil {
		e.dispose()
		return fmt.Errorf("v8go: __disgo_cook: %w", err)
	}
	e.cooks = 0
	return nil
}

func (e *V8go) dispose() {
	if e.ctx != nil {
		e.ctx.Close()
		e.ctx = nil
	}
	if e.iso != nil {
		e.iso.Dispose()
		e.iso = nil
	}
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

// Cook implements Engine. A due recycle happens inside the call, so its cost
// is part of that cook's measured time.
func (e *V8go) Cook(raw string, opts map[string]any, helpers HelperReplay) (string, error) {
	if e.recycle > 0 && e.cooks >= e.recycle {
		start := time.Now()
		e.dispose()
		if err := e.init(); err != nil {
			return "", fmt.Errorf("recycle: %w", err)
		}
		e.reinits = append(e.reinits, time.Since(start))
	}
	e.cooks++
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

// Stats implements StatsReporter: recycle count and re-init cost.
func (e *V8go) Stats() map[string]any {
	st := map[string]any{"recycle_every": e.recycle, "recycles": len(e.reinits)}
	if len(e.reinits) > 0 {
		st["reinit_p50_ms"] = ms(percentile(e.reinits, 50))
		st["reinit_max_ms"] = ms(percentile(e.reinits, 100))
	}
	return st
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// Close implements Engine.
func (e *V8go) Close() error {
	e.dispose()
	return nil
}
