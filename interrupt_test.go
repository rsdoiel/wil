package wil_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rsdoiel/wil"
)

const interrupted = 27

// spinModule has a compiled loop, and Call.nest calls it from a Go function.
const spinModule = `(module M (export spin) (define (spin) (spin)))`

func interruptSession(t *testing.T) *wil.Session {
	t.Helper()
	// a session context with a deadline, so that a loop nothing interrupts
	// fails the test and does not hang it
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	s, err := wil.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

// stops runs source with a context that ends after a moment.
func stops(t *testing.T, s *wil.Session, source string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_, err := s.EvalContext(ctx, source)
	var te *wil.TrapError
	if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &te) || te.Code != interrupted {
		t.Fatalf("%s: %v", source, err)
	}
}

func still(t *testing.T, s *wil.Session, source, want string) {
	t.Helper()
	if got, err := s.Eval(source); err != nil || got != want {
		t.Fatalf("%s: got %q, %v; want %q", source, got, err, want)
	}
}

// A loop is stopped, interpreted or compiled, and what was defined before it,
// or done by it, stays.
func TestEvalContextStopsALoop(t *testing.T) {
	s := interruptSession(t)
	if err := s.LoadSource("M", spinModule); err != nil {
		t.Fatal(err)
	}
	still(t, s, `(define x (list 1 2)) (define n 0) (define (spin) (spin))`, "")
	for _, src := range []string{
		`(set! n 1) (spin)`,
		`(M.spin)`,
		`(map (lambda (v) (spin)) x)`,
		// allocates, so collections run while it is looping
		`(define (churn) (cons 1 2) (churn)) (churn)`,
	} {
		stops(t, s, src)
		still(t, s, `x`, "(1 2)")
	}
	still(t, s, `n`, "1")
}

// guard does not catch an interrupt, or a program could ignore it.
func TestGuardDoesNotCatchAnInterrupt(t *testing.T) {
	s := interruptSession(t)
	still(t, s, `(define (spin) (spin))`, "")
	stops(t, s, `(guard (e 5) (spin))`)
	stops(t, s, `(guard (e 5) (guard (f 6) (spin)))`)
	still(t, s, `(guard (e 5) (car 1))`, "5")
}

// A Go function that calls back into wil is interrupted too, and one that
// throws that error away does not save the loop.
func TestInterruptThroughAGoFunction(t *testing.T) {
	s := interruptSession(t)
	apply := func(swallow bool) wil.Func {
		return func(c *wil.Call, a []wil.Value) (wil.Value, error) {
			v, err := c.CallGeneric("Io.write", a[0], a[1])
			if swallow {
				return c.Int(1)
			}
			return v, err
		}
	}
	if err := s.Register(wil.Module{Name: "Back", Exports: []wil.Export{
		{Name: "pass", Argc: 2, Fn: apply(false)}, {Name: "swallow", Argc: 2, Fn: apply(true)},
	}}); err != nil {
		t.Fatal(err)
	}
	src := `(module W (import Io) (export w)
	  (record W n)
	  (define (spin) (spin))
	  (method W (Io.write self s) (spin))
	  (define (w) (make-W 1)))`
	if err := s.LoadSource("W", src); err != nil {
		t.Fatal(err)
	}
	still(t, s, `(define x 1) (define (spin) (spin))`, "")
	stops(t, s, `(Back.pass (W.w) "a")`)
	stops(t, s, `(Back.swallow (W.w) "a") (spin)`)
	still(t, s, `x`, "1")
}

// A context that is already done runs nothing; one that is never done changes
// nothing; and one that ends after its call has returned does not touch the next.
func TestEvalContextOutsideTheRun(t *testing.T) {
	s := interruptSession(t)
	done, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.EvalContext(done, `(define y 1)`); !errors.Is(err, context.Canceled) {
		t.Fatalf("done context: %v", err)
	}
	if _, err := s.Eval(`y`); err == nil {
		t.Fatal("y was defined")
	}
	ctx, cancel := context.WithCancel(t.Context())
	if got, err := s.EvalContext(ctx, `(+ 1 2)`); err != nil || got != "3" {
		t.Fatalf("%q, %v", got, err)
	}
	cancel()
	still(t, s, `(define (f n) (if (= n 0) 0 (f (- n 1)))) (f 5000)`, "0")
}
