package wil_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/rsdoiel/wil"
)

// guardModule exports one procedure of no arguments for each case below.
const guardModule = `(module G
  (export value caught raised message with-value string-value pair-value
          builtin unbound nested handler-fails handler-raises name-is-local
          closed-over looped effects bad-message not-a-record unhandled)
  ; all gives the three parts of the error thunk raises
  (define (all thunk)
    (guard (e (list (error-code e) (error-message e))) (thunk)))
  (define (value) (guard (e 0) 1 2))
  (define (caught) (guard (e 1 2) (car 5) 9))
  (define (raised) (all (lambda () (error "boom"))))
  (define (message) (guard (e (error-message e)) (error "boom")))
  (define (with-value)
    (guard (e (list (error-value e) (error-message e))) (error "bad size" 7)))
  (define (string-value)
    (guard (e (list (error-value e) (error-message e))) (error "no such name" "Ada")))
  (define (pair-value)
    (guard (e (car (error-value e))) (error "a pair" (cons 4 5))))
  (define (builtin) (guard (e (list (error-code e) (error-value e) (error-message e))) (car 5)))
  (define (unbound) (all (lambda () (eval (quote nope)))))
  (define (nested) (+ 100 (guard (e 9) (+ 1 (guard (e 2) (error "in"))))))
  (define (handler-fails)
    (guard (outer (error-message outer))
      (guard (e (cdr 2)) (car 1))))
  (define (handler-raises)
    (guard (outer (error-message outer))
      (guard (e (error "again" (error-message e))) (error "first"))))
  (define (name-is-local)
    (let ((e 5))
      (list (guard (e (error-code e)) (error "x")) e)))
  (define (closed-over)
    (let ((a 2) (b 3))
      (guard (e (+ b (error-value e))) (error "x" a))))
  (define (loop n acc)
    (if (= n 0)
        acc
        (loop (- n 1) (guard (e (+ acc (car (error-value e)))) (error "x" (cons 1 n))))))
  (define (looped) (loop 20000 0))
  (define (effects)
    (let ((x 1))
      (guard (e x) (set! x 2) (car 0))))
  (define (bad-message) (guard (e (error-code e)) (error 5)))
  (define (not-a-record) (guard (e (error-code e)) (error-code 5)))
  (define (unhandled) (error "nothing catches this" 42)))`

func TestGuardInModules(t *testing.T) {
	var out, errs strings.Builder
	s := embedSession(t, wil.WithStreams(nil, &out, &errs))
	if err := s.LoadSource("G", guardModule); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, want string }{
		{"value", "2"},
		{"caught", "2"},
		{"raised", `(26 "boom")`},
		{"message", `"boom"`},
		{"with-value", `(7 "bad size: 7")`},
		{"string-value", `("Ada" "no such name: \"Ada\"")`},
		{"pair-value", "4"},
		{"builtin", `(1 5 "not a pair: 5")`},
		{"unbound", `(5 "unbound symbol: nope")`},
		{"nested", "103"},
		{"handler-fails", `"not a pair: 2"`},
		{"handler-raises", `"again: \"first\""`},
		{"name-is-local", "(26 5)"},
		{"closed-over", "5"},
		{"looped", "20000"},
		{"effects", "2"},
		{"bad-message", "11"},
		{"not-a-record", "11"},
	} {
		got, err := s.Eval("(G." + c.name + ")")
		if err != nil || got != c.want {
			t.Errorf("%s gave %q, %v; want %q", c.name, got, err, c.want)
		}
	}
	if errs.Len() != 0 {
		t.Errorf("caught errors were written: %q", errs.String())
	}

	_, err := s.Eval("(G.unhandled)")
	var trap *wil.TrapError
	if !errors.As(err, &trap) || trap.Code != 26 || trap.Message != "nothing catches this: 42" || trap.Value != int64(42) {
		t.Errorf("unhandled gave %#v", err)
	}
}

func TestGuardRefusals(t *testing.T) {
	s := embedSession(t)
	for _, c := range []struct{ body, want string }{
		{`(define (f) (guard (e) 1))`, "bad form"},
		{`(define (f) (guard (e 1)))`, "bad form"},
		{`(define (f) (guard e 1))`, "bad form"},
		{`(define (f) (guard () 1))`, "bad form"},
		{`(define (f) (guard (5 1) 1))`, "bad form"},
		{`(define guard 1)`, "built in macro name"},
		{`(define (error x) x)`, "built in procedure name"},
		{`(define (error-code x) x)`, "built in procedure name"},
		{`(define (error-value x) x)`, "built in procedure name"},
		{`(define (error-message x) x)`, "built in procedure name"},
	} {
		err := s.LoadSource("R", "(module R (export) "+c.body+")")
		var ce *wil.CompileError
		if !errors.As(err, &ce) || !strings.HasPrefix(ce.Message, c.want) {
			t.Errorf("%s gave %v, want %q", c.body, err, c.want)
		}
	}
}
