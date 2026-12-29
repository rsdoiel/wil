package testmod

import "testing"

func TestOrigin(t *testing.T) {
	module := []byte("(module A (export f)\n  (define (f)\n    1))")
	test := []byte("(module A (import Test)\n\n  (define (test-a t)\n    (if)))")
	// the result: (module A, import, export, 2 lines of the module, 2 of the test
	for _, c := range []struct {
		line, col int
		file      string
		l, c      int
		ok        bool
	}{
		{1, 1, "", 0, 0, false},
		{4, 1, "module", 2, 3, true},
		{5, 5, "module", 3, 5, true},
		{6, 1, "test", 3, 3, true},
		{7, 5, "test", 4, 5, true},
		{8, 1, "", 0, 0, false},
		{0, 0, "", 0, 0, false},
	} {
		file, l, col, ok := Origin(module, test, c.line, c.col)
		if file != c.file || l != c.l || col != c.c || ok != c.ok {
			t.Errorf("Origin(%d, %d) = %q %d %d %v, want %q %d %d %v", c.line, c.col, file, l, col, ok, c.file, c.l, c.c, c.ok)
		}
	}
}
