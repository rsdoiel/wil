package diag

import "testing"

func TestSplit(t *testing.T) {
	for _, c := range []struct {
		in, message string
		at          int
	}{
		{"(%at 1)(%at 2)(if)wil error 1: bad-form", "(if)wil error 1: bad-form", 2},
		{"wil error 13", "wil error 13", NoAt},
		{"(%at -1)nameswil error 1: too-many-symbol-names", "nameswil error 1: too-many-symbol-names", -1},
	} {
		if m, at := Split(c.in); m != c.message || at != c.at {
			t.Errorf("Split(%q) = %q, %d, want %q, %d", c.in, m, at, c.message, c.at)
		}
	}
}

// With no form number there is no place.
func TestExplainNoPlace(t *testing.T) {
	d := Explain([]byte("(define names 1)"), false, -1, "nameswil error 1: too-many-symbol-names")
	if d.Place != (Place{}) || d.Line("a.wil") != "a.wil: too many symbol names: names" {
		t.Errorf("got %+v", d)
	}
}
