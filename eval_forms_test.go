package wil_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/rsdoiel/wil"
)

// Eval knows the built-in forms and procedures that a program and a module have.
func TestEvalBuiltins(t *testing.T) {
	s, err := wil.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, c := range []struct{ src, want string }{
		{`(cond (#f 1) (else 2))`, "2"},
		{`(and 1 2)`, "2"},
		{`(or #f 3)`, "3"},
		{`(let* ((a 1) (b (+ a 1))) b)`, "2"},
		{`(guard (e (error-code e)) (car 5))`, "1"},
		{`(guard (e (error-message e)) (error "no" 7))`, `"no: 7"`},
		{`(map (lambda (a b) (+ a b)) (list 1 2) (list 10 20))`, "(11 22)"},
		{`(filter (lambda (n) (> n 1)) (list 1 2 3))`, "(2 3)"},
		{`(reverse (list 1 2))`, "(2 1)"},
		{`(for-each (lambda (n) n) (list 1))`, ""},
		{`(member 2 (list 1 2 3))`, "(2 3)"},
		{`(assoc "b" (list (cons "a" 1) (cons "b" 2)))`, `("b" . 2)`},
		{`(equal? (list "a") (list "a"))`, "#t"},
		{`(<= 1 1)`, "#t"},
		{`(>= 1 2)`, "#f"},
		{`(define (f n) (cond ((<= n 0) 0) (else (f (- n 1))))) (f 10000)`, "0"},
	} {
		got, err := s.Eval(c.src)
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.src, got, err, c.want)
		}
	}
}

// A first Eval that fails, and a session under Eval that then loads a module,
// both still work; Eval writes nothing of its own to the streams.
func TestEvalBuiltinsBesideModules(t *testing.T) {
	var out, errw bytes.Buffer
	s, err := wil.New(t.Context(), wil.WithStreams(nil, &out, &errw))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var te *wil.TrapError
	if _, err := s.Eval(`(car 5)`); !errors.As(err, &te) || te.Code != 1 {
		t.Fatalf("(car 5): %v", err)
	}
	if out.Len() != 0 || errw.Len() != 0 {
		t.Errorf("streams: %q %q", out.String(), errw.String())
	}
	src := `(module M (export f) (define (f) (map (lambda (n) (* n 2)) (list 1 2))))`
	if err := s.LoadSource("M", src); err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{`(M.f)`, `(map (lambda (n) (* n 2)) (list 1 2))`} {
		if got, err := s.Eval(src); err != nil || got != "(2 4)" {
			t.Errorf("%s: %q, %v", src, got, err)
		}
	}
}

// A built-in form in a loop is expanded once, not each time it is reached: as
// re-expansion, this loop took about 50 s on a Raspberry Pi 5.
func TestEvalExpandsOnce(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	s, err := wil.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	src := `(define (h n) (cond ((= n 0) 0) (else (let* ((m (- n 1))) (and #t (h m)))))) (h 10000)`
	if got, err := s.Eval(src); err != nil || got != "0" {
		t.Fatalf("%q, %v", got, err)
	}
}

// Expanding leaves alone what is not a use of a built-in form.
func TestEvalExpandKeeps(t *testing.T) {
	s, err := wil.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, c := range []struct{ src, want string }{
		{`(quote (cond (and 1)))`, "(cond (and 1))"},
		{`(define (f cond and) (+ cond and)) (f 1 2)`, "3"},
		{`((lambda (or) or) 4)`, "4"},
		{`(let ((guard 5)) guard)`, "5"},
		{`((lambda args args) 1 2)`, "(1 2)"},
		{`(define-macro (the x) (list (quote quote) x)) (the (and 1 2))`, "(and 1 2)"},
		{`(define-macro (pick a) (list (quote cond) (list a 1) (list (quote else) 2))) (pick #f)`, "2"},
		{`(define (map f) 9) (map 1)`, "9"},
		{`(define y 1) y (define z 2)`, ""},
	} {
		got, err := s.Eval(c.src)
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.src, got, err, c.want)
		}
	}
}

// A built-in form cannot be redefined, as in a program: the definition would
// never be used.
func TestEvalRefusesDefiningABuiltinForm(t *testing.T) {
	s, err := wil.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, src := range []string{`(define (and a b) a)`, `(define cond 1)`, `(define-macro (or) 1)`} {
		if _, err := s.Eval(src); err == nil {
			t.Errorf("%s: accepted", src)
		}
	}
}

// A source that does not read is refused as before, and (read) still takes the
// program's input, not the rest of the source.
func TestEvalSourceAndInput(t *testing.T) {
	s, err := wil.New(t.Context(), wil.WithStreams(strings.NewReader("(in put)"), nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, c := range []struct {
		src  string
		code int
	}{{`(+ 1 2`, 13}, {`)`, 13}, {`1)) (car 5`, 13}, {`"abc`, 13}} {
		var te *wil.TrapError
		if _, err := s.Eval(c.src); !errors.As(err, &te) || te.Code != c.code {
			t.Errorf("%q: %v", c.src, err)
		}
	}
	for _, c := range []struct{ src, want string }{
		{"(read) ; the input\n", "(in put)"},
		{"1 ; last", "1"},
		{"", ""},
		{"; only a comment", ""},
	} {
		if got, err := s.Eval(c.src); err != nil || got != c.want {
			t.Errorf("%q: got %q, %v; want %q", c.src, got, err, c.want)
		}
	}
}
