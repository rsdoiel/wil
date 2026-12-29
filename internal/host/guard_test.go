package host

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

// guardSession is a session and what it writes to standard output and error.
func guardSession(t *testing.T, c Config) (*Session, *bytes.Buffer) {
	t.Helper()
	var errs bytes.Buffer
	c.Stderr = &errs
	s, err := NewSessionWith(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s, &errs
}

func TestGuard(t *testing.T) {
	s, errs := guardSession(t, Config{})
	for _, c := range []struct{ name, expr, want string }{
		{"no error", "(%guard (lambda () 5) (lambda (e) 9))", "5"},
		{"caught", "(%guard (lambda () (car 5)) (lambda (e) 7))", "7"},
		{"the record", "(%guard (lambda () (car 5)) (lambda (e) e))", `#<wil.Error 1 5 "not a pair: 5">`},
		{"no value", "(%guard (lambda () (quotient 1 0)) (lambda (e) e))", `#<wil.Error 4 1 "division by zero: 1">`},
		{"unbound", "(%guard (lambda () (nope)) (lambda (e) e))", `#<wil.Error 5 nope "unbound symbol: nope">`},
		{"nested", "(%guard (lambda () (+ 1 (%guard (lambda () (car 1)) (lambda (e) 2)))) (lambda (e) 9))", "3"},
		{"handler fails", "(%guard (lambda () (%guard (lambda () (car 1)) (lambda (e) (cdr 2)))) (lambda (e) e))", `#<wil.Error 1 2 "not a pair: 2">`},
		{"in a loop", "(begin (define (f n acc) (if (= n 0) acc (f (- n 1) (+ acc (%guard (lambda () (car n)) (lambda (e) 1)))))) (f 200 0))", "200"},
		{"effects stay", "(begin (define x 1) (%guard (lambda () (begin (set! x 2) (car 0))) (lambda (e) x)))", "2"},
	} {
		evalIs(t, s, c.name, c.expr, c.want)
	}
	if errs.Len() != 0 {
		t.Errorf("caught errors were written: %q", errs.String())
	}
}

// Running out of stack is not caught.
func TestGuardLetsStackErrorsThrough(t *testing.T) {
	s, _ := guardSession(t, Config{})
	_, err := s.Eval("(begin (define (f n) (+ 1 (f n))) (%guard (lambda () (f 0)) (lambda (e) 7)))")
	var trap *TrapError
	if !errors.As(err, &trap) || (trap.Code != stackCode && trap.Code != memoryCode && trap.Code != 0) {
		t.Fatalf("got %v", err)
	}
}

// Collections run while a body does, and what the caller holds survives them.
func TestGuardCollects(t *testing.T) {
	s, _ := guardSession(t, Config{GCLimit: 4096})
	evalIs(t, s, "collects in a body", `(begin
		(define (make n acc) (if (= n 0) acc (make (- n 1) (cons n acc))))
		(define (sum l a) (if (null? l) a (sum (cdr l) (+ a (car l)))))
		(define (churn n) (if (= n 0) 0 (begin (make 100 (quote ())) (churn (- n 1)))))
		(define keep (make 100 (quote ())))
		(+ (sum (make 100 (quote ())) 0)
		   (%guard (lambda () (begin (churn 200) (car 5)))
		           (lambda (e) (begin (churn 200) (sum keep 0))))))`, "10100")
	if n := s.runtime.ExportedGlobal("gc_count").Get(); n == 0 {
		t.Error("no collection ran")
	}
}

// A program run without a session has guard too, and a caught error is quiet.
func TestGuardWithoutASession(t *testing.T) {
	for _, c := range []struct{ source, out, errs string }{
		{"(write (%guard (lambda () (car 5)) (lambda (e) 7)))", "7", ""},
		{"(%guard (lambda () (car 5)) (lambda (e) (cdr 6)))", "", "wil error 1: 6\n"},
		{"(define (f n) (+ 1 (f n))) (%guard (lambda () (f 0)) (lambda (e) 7))", "", "wil error"},
	} {
		module, err := Compile(context.Background(), []byte(c.source))
		if err != nil {
			t.Fatalf("%s: %v", c.source, err)
		}
		var out, errs bytes.Buffer
		Run(context.Background(), module, strings.NewReader(""), &out, &errs)
		if out.String() != c.out || !strings.HasPrefix(errs.String(), c.errs) {
			t.Errorf("%s: out %q errs %q", c.source, out.String(), errs.String())
		}
	}
}
