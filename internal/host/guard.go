package host

import (
	"context"
	"fmt"
	"strings"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"

	"github.com/rsdoiel/wil/internal/diag"
)

// Error codes guard treats specially (CONTRACT.md, Errors).
const (
	stackCode     = 15 // the evaluator stack is full or empty
	memoryCode    = 16
	internalCode  = 20
	exitCode      = 25
	errorCode     = 26 // raised by error: the value is (message . value)
	interruptCode = 27 // the host asked the program to stop
)

// The layout of the record a handler is given: its name, and a layout key that
// only has to be the same each time.
const (
	errorType   = "wil.Error"
	errorKey    = 1
	errorFields = 3 // code, value, message
)

// guard is the host side of %guard in one runtime.
type guard struct {
	rt      wazero.Runtime
	runtime api.Module
	desc    uint64 // the error record's type, rooted; 0 before the first error
}

// installGuard puts the guard function in the runtime's guard table. The
// module "invoke" must be in rt.
func installGuard(ctx context.Context, rt wazero.Runtime, runtime api.Module) error {
	g := &guard{rt: rt, runtime: runtime}
	const name = "wil-guard"
	_, err := rt.NewHostModuleBuilder(name).NewFunctionBuilder().
		WithGoModuleFunction(api.GoModuleFunc(g.run), []api.ValueType{api.ValueTypeI64, api.ValueTypeI32}, []api.ValueType{api.ValueTypeI64}).
		Export("f0").Instantiate(ctx)
	if err == nil {
		_, err = rt.InstantiateWithConfig(ctx, glueInto(name, "guard_table", 1, 1, 0),
			wazero.NewModuleConfig().WithName(name+"-glue").WithStartFunctions())
	}
	if err != nil {
		return fmt.Errorf("loading guard: %w", err)
	}
	return nil
}

// must runs an export of the runtime; a trap in it ends the guard.
func (g *guard) must(ctx context.Context, name string, args ...uint64) uint64 {
	r, err := g.runtime.ExportedFunction(name).Call(ctx, args...)
	if err != nil {
		panic(err)
	}
	if len(r) == 0 {
		return 0
	}
	return r[0]
}

// invoke applies the wil procedure f, as Session.invoke does.
func (g *guard) invoke(ctx context.Context, f uint64, args ...uint64) (uint64, error) {
	for _, a := range args {
		g.must(ctx, "push", a)
	}
	r, err := g.rt.Module("invoke").ExportedFunction("invoke").Call(ctx, f, uint64(len(args)))
	if err != nil || len(r) == 0 {
		return 0, err
	}
	return r[0], nil
}

// run is what the guard table's slot runs: the body and the handler are the two
// words on the wil stack, where they stay rooted until it returns. The
// collector is not held, since the body is wil code like any other.
func (g *guard) run(ctx context.Context, _ api.Module, stack []uint64) {
	depth := g.must(ctx, "stack_depth")
	handler := g.must(ctx, "pop")
	body := g.must(ctx, "pop")
	g.must(ctx, "push", body)
	g.must(ctx, "push", handler)

	// an error that is caught is not written to standard error
	report := g.runtime.ExportedGlobal("report").(api.MutableGlobal)
	was := report.Get()
	report.Set(0)
	result, err := g.invoke(ctx, body)
	report.Set(was)

	if err != nil {
		code := api.DecodeI32(g.must(ctx, "err_code"))
		value := g.must(ctx, "err_value")
		switch code {
		case 0, stackCode, memoryCode, internalCode, exitCode, interruptCode: // not caught
			if ctx.Err() == nil && was != 0 && code != 0 && code != exitCode {
				// report it now, as it would have been without the guard
				g.must(ctx, "raise", uint64(code), value)
			}
			panic(err)
		}
		if ctx.Err() != nil {
			panic(err)
		}
		g.must(ctx, "stack_reset", depth) // the body and handler stay
		result, err = g.invoke(ctx, handler, g.errorRecord(ctx, code, value))
		if err != nil {
			panic(err)
		}
	}
	g.must(ctx, "stack_reset", depth-2)
	stack[0] = result
}

// errorRecord builds the record a handler is given. What it builds is pushed,
// so the stack cut at the end of run lets it go.
func (g *guard) errorRecord(ctx context.Context, code int32, value uint64) uint64 {
	const unspecified = 34
	g.must(ctx, "push", value)
	message := diag.ErrorWords[int(code)]
	words, value, raised := g.raised(ctx, code, value)
	switch {
	case raised:
		message = words
	case value != unspecified:
		if text, ok := g.show(ctx, value, code == hostErrorCode); ok {
			message += ": " + text
		}
	}
	msg := g.newString(ctx, message)
	g.must(ctx, "push", msg)
	if g.desc == 0 {
		name := g.newName(ctx, errorType)
		g.desc = g.must(ctx, "make_type", name, fixnum(errorKey))
		g.must(ctx, "root_add", g.desc)
		g.runtime.ExportedGlobal("error_type").(api.MutableGlobal).Set(g.desc)
	}
	r := g.must(ctx, "make_record", g.desc, fixnum(errorFields))
	for i, v := range []uint64{fixnum(int64(code)), value, msg} {
		g.must(ctx, "record_set", r, g.desc, fixnum(int64(i)), v)
	}
	return r
}

// raised takes apart the value of an error raised by error, (message . value):
// the words it prints and the value. For any other error it gives the value
// back and false. The value is on the stack already, so both parts stay rooted.
func (g *guard) raised(ctx context.Context, code int32, value uint64) (string, uint64, bool) {
	if code != errorCode || g.must(ctx, "is_pair", value) == 0 {
		return "", value, false
	}
	words, ok := errorWords(ctx, g.runtime, value)
	if !ok {
		words = diag.ErrorWords[errorCode]
	}
	return words, g.must(ctx, "cdr", value), true
}

// errorWords is "message" or "message: value" for the (message . value) that
// error raises with, false if the value cannot be printed.
func errorWords(ctx context.Context, runtime api.Module, pair uint64) (string, bool) {
	call := func(name string, args ...uint64) (uint64, error) {
		r, err := runtime.ExportedFunction(name).Call(ctx, args...)
		if err != nil || len(r) == 0 {
			return 0, err
		}
		return r[0], nil
	}
	call("out_reset")
	defer call("out_reset") // what is printed next must not follow it
	if _, err := call("print_error_value", pair); err != nil {
		return "", false
	}
	n, err := call("out_len")
	if err != nil {
		return "", false
	}
	b, ok := runtime.Memory().Read(outbuf, uint32(n))
	return string(b), ok // a copy, made before the buffer is used again
}

// show gives a value as the runtime prints it, or the bytes of the string it
// is when plain, false if it cannot be printed.
func (g *guard) show(ctx context.Context, v uint64, plain bool) (string, bool) {
	mem := g.runtime.Memory()
	if plain {
		n := g.must(ctx, "string_length", v) >> 1
		if b, ok := mem.Read(uint32(v)+4, uint32(n)); ok {
			return string(b), true
		}
		return "", false
	}
	g.must(ctx, "out_reset")
	if _, err := g.runtime.ExportedFunction("print").Call(ctx, v); err != nil {
		g.must(ctx, "stack_reset", g.must(ctx, "stack_depth")) // clear the error
		return "", false
	}
	b, ok := mem.Read(outbuf, uint32(g.must(ctx, "out_len")))
	text := string(b)        // a copy, before the buffer is used again
	g.must(ctx, "out_reset") // what is printed next must not follow it
	return text, ok
}

func (g *guard) newName(ctx context.Context, name string) uint64 {
	g.runtime.Memory().WriteString(outbuf, name)
	return g.must(ctx, "intern", outbuf, uint64(len(name)))
}

func (g *guard) newString(ctx context.Context, s string) uint64 {
	if len(s) > 1024 { // the message of a huge value is cut short
		s = strings.ToValidUTF8(s[:1024], "")
	}
	g.runtime.Memory().WriteString(outbuf, s)
	return g.must(ctx, "make_string", outbuf, uint64(len(s)))
}

// fixnum is the word of the fixnum n.
func fixnum(n int64) uint64 { return uint64(n<<1 | 1) }
