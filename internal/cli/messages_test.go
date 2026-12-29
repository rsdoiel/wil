package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// What wil says when the compiler refuses a source.
func TestCompileMessages(t *testing.T) {
	for _, c := range []struct{ source, want string }{
		{"(write (quote a)", ":1:1: the ( is never closed"},
		{"(define (f)\n  1\n\n(f)", ":1:1: the ( is never closed"},
		{"; a ) here\n(write 1))", ":2:10: the ) closes nothing"},
		{"(write 1)\n)", ":2:1: the ) closes nothing"},
		{"(define (f x)\n  (let ((y 1))\n    (if x)))", ":3:5: bad form: (if x)"},
		{"(define (a) 1)\n(define (b)\n  (if 1) (if 1))", ":3:3: bad form: (if 1) (also at 3:10)"},
		{"(define-macro (m) (list (quote if) 1))\n(write 1)\n  (m)", ":3:3: bad form: (if 1)"},
		{"(write 1)\n(define-macro (m) (car 5))\n(m)", ":3:1: not a pair: 5"},
		{"(write 1)\n(define (f)\n  (define y 1) y)", ":3:3: define below top level: (define y 1)"},
		{"(write (quote (. a)))", "bad input text"},
		{"(write 5000000000000000000)", "number out of range"},
		{"(if)", ":1:1: bad form: (if)"},
		{"(define-macro (m) (car 5)) (m)", ":1:28: not a pair: 5"},
		{"(define-macro (m) (nope)) (m)", ":1:27: unbound symbol: nope"},
	} {
		code, _, stderr := run(t, c.source, "")
		if code != 65 || !strings.Contains(stderr, ".wil"+colon(c.want)) || strings.Contains(stderr, "wil error") {
			t.Errorf("%q: code %d, stderr %q, want %q", c.source, code, stderr, c.want)
		}
	}
}

// A module's main is private: the compile verb says so in words.
func TestCompileMainMessages(t *testing.T) {
	for _, c := range []struct{ name, source, want string }{
		{"A", "(module A (export main) (define (main) 1))", "main exported: main"},
		{"B", "(module B (define (main x) x))", "bad main: main"},
	} {
		file := filepath.Join(t.TempDir(), c.name+".wil")
		if err := os.WriteFile(file, []byte(c.source), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := Run("wil", []string{"compile", file}, strings.NewReader(""), &stdout, &stderr)
		if code != 65 || !strings.Contains(stderr.String(), c.want) || strings.Contains(stderr.String(), "wil error") {
			t.Errorf("%s: code %d, stderr %q, want %q", c.name, code, stderr.String(), c.want)
		}
	}
}

// A _test.wil file beside a module never reaches what wil builds:
// compile and build give the same bytes with and without one.
func TestTestFileNotInBuild(t *testing.T) {
	dir := t.TempDir()
	source := "(module Calc (export twice)\n  (define (twice n) (* 2 n))\n  (define (main) (write (twice 21))))\n"
	if err := os.WriteFile(filepath.Join(dir, "Calc.wil"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	build := func() map[string][]byte {
		out := map[string][]byte{}
		var stdout, stderr bytes.Buffer
		if code := Run("wil", []string{"compile", filepath.Join(dir, "Calc.wil")}, strings.NewReader(""), &stdout, &stderr); code != 0 {
			t.Fatalf("compile: %d %s", code, stderr.String())
		}
		app := filepath.Join(dir, "app")
		os.RemoveAll(app)
		if code := Run("wil", []string{"build", "-o", app, filepath.Join(dir, "Calc.wil")}, strings.NewReader(""), &stdout, &stderr); code != 0 {
			t.Fatalf("build: %d %s", code, stderr.String())
		}
		for _, f := range []string{"Calc.wasm", "Calc.symb", "app/Calc.wasm", "app/Calc.symb", "app/wil.imports"} {
			b, err := os.ReadFile(filepath.Join(dir, f))
			if err != nil {
				t.Fatal(err)
			}
			out[f] = b
		}
		return out
	}
	before := build()
	test := "(module Calc (import Test)\n  (define (test-twice t) (Test.error t \"never\")))\n"
	if err := os.WriteFile(filepath.Join(dir, "Calc_test.wil"), []byte(test), 0o644); err != nil {
		t.Fatal(err)
	}
	after := build()
	// wil.imports records when the directory was built, to the second, so two
	// builds may differ in that one line; the date is not what is tested.
	built := regexp.MustCompile(`\(date-built "[^"]*"\)`)
	same := func(b []byte) []byte { return built.ReplaceAll(b, []byte(`(date-built "")`)) }
	for f, b := range before {
		if !bytes.Equal(same(b), same(after[f])) {
			t.Errorf("%s changed when Calc_test.wil was added", f)
		}
	}
}

// colon puts ": " before the words of a message that has no position.
func colon(want string) string {
	if strings.HasPrefix(want, ":") {
		return want
	}
	return ": " + want
}

// Where a module's compile error is.
func TestCompileModulePlaces(t *testing.T) {
	for _, c := range []struct{ name, source, want string }{
		{"A", "(module A (export f)\n  (define (f) 1)\n  (define (g)\n    (frob 2)))", "4:6: unknown name: frob"},
		{"B", "(module B\n  (export f g)\n  (define (f) 1))", "2:13: export undefined: g"},
		{"C", "(module C\n  (import Os)\n  (define x 1))", "2:11: unused import: Os"},
		{"D", "(module D\n  (define x 1)\n  (define x 2))", "3:11: defined twice: x"},
		{"E", "; one\n(module E\n  (define (main a) a))", "3:12: bad main: main"},
		{"F", "(module F\n  (define (f) (set! nope 1)))", "2:21: unknown name: nope"},
	} {
		file := filepath.Join(t.TempDir(), c.name+".wil")
		if err := os.WriteFile(file, []byte(c.source), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := Run("wil", []string{"compile", file}, strings.NewReader(""), &stdout, &stderr)
		if want := file + ":" + c.want + "\n"; code != 65 || stderr.String() != want {
			t.Errorf("%s: code %d, stderr %q, want %q", c.name, code, stderr.String(), want)
		}
	}
}
