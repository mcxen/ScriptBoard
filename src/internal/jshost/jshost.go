// Package jshost owns the embedded JavaScript host helpers shared by the
// engine (script cards) and the .bar runtime.
//
// The heavy source text is parsed/compiled once with moejs.CompileScript (the
// resulting *moejs.Script is immutable and safe to run on many runtimes); each
// engine invoke() creates a fresh Runtime, so Decorate runs the cached program
// in that runtime and calls the returned decorate function.
package jshost

import (
	_ "embed"
	"sync"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"
)

// CoreSource is the dependency-free formatting/i18n core (globalThis.__SB).
// The .bar bundle prepends it to source_helpers.js so both sandboxes share one
// implementation.
//
//go:embed core.js
var CoreSource string

// DecoratorSource augments an engine ctx object (ctx.t / ctx.format).
//
//go:embed decorator.js
var DecoratorSource string

var (
	decoratorOnce sync.Once
	decoratorProg *moejs.Script
	decoratorErr  error
)

// DecoratorScript returns the cached compiled core+decorator program. The
// program's completion value is the decorate(ctx) function.
func DecoratorScript() (*moejs.Script, error) {
	decoratorOnce.Do(func() {
		decoratorProg, decoratorErr = moejs.CompileScript(
			"scriptboard-jshost-decorator.js",
			CoreSource+"\n;\n"+DecoratorSource,
		)
	})
	return decoratorProg, decoratorErr
}

// Decorate augments the parsed argv[0] object in rt with ctx.t and
// ctx.format. Non-object arguments are returned unchanged. It is safe to call
// with a nil/undefined ctx: nothing is done.
//
// The compiled program is cached process-wide; only its execution is per
// runtime because moejs Runtime instances are not shared across goroutines.
func Decorate(rt *moejs.Runtime, ctx moejs.Value) (moejs.Value, error) {
	if rt == nil || !ctx.IsObject() {
		return ctx, nil
	}
	if err := InstallTZ(rt); err != nil {
		return moejs.Undefined(), err
	}
	prog, err := DecoratorScript()
	if err != nil {
		return moejs.Undefined(), err
	}
	fn, err := rt.RunScript(prog)
	if err != nil {
		return moejs.Undefined(), err
	}
	if !engine.IsCallable(fn) {
		// Defensive: completion value must be the decorate function.
		return ctx, nil
	}
	return rt.CallFunction(fn, moejs.Undefined(), ctx)
}
