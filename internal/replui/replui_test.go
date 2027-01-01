package replui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestComplete(t *testing.T) {
	for _, c := range []struct {
		src  string
		want bool
	}{
		{"", true}, {"x", true}, {"(f)", true}, {"(f", false}, {"(f (g)", false},
		{"(f))", true}, {")", true}, {`"a`, false}, {`"a"`, true}, {`"(" `, true},
		{`"a\"`, false}, {`"a\\"`, true}, {"; (", true}, {"(f ; )", false},
		{"(f ; )\n)", true}, {`(f ")")`, true}, {`a"(`, false},
	} {
		if got := complete(c.src); got != c.want {
			t.Errorf("complete(%q) = %v", c.src, got)
		}
	}
}

type screen struct {
	t *testing.T
	u *UI
}

func newScreen(t *testing.T) *screen {
	u, err := New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(u.Close)
	x := &screen{t, u}
	x.send(tea.WindowSizeMsg{Width: 60, Height: 20})
	return x
}

func (x *screen) send(m tea.Msg)           { x.u.repl.Update(m) }
func (x *screen) text() string             { return ansi.Strip(x.u.repl.View().Content) }
func (x *screen) key(c rune, m tea.KeyMod) { x.send(tea.KeyPressMsg{Code: c, Mod: m}) }

func (x *screen) settle() {
	x.t.Helper()
	end := time.Now().Add(30 * time.Second)
	for x.u.repl.Busy() {
		if time.Now().After(end) {
			x.t.Fatalf("still busy:\n%s", x.text())
		}
		x.u.repl.Update(x.u.repl.Init()())
	}
}

func (x *screen) enter(line string) {
	x.t.Helper()
	x.send(tea.PasteMsg{Content: line})
	x.key(tea.KeyEnter, 0)
	x.settle()
}

func (x *screen) shows(want ...string) {
	x.t.Helper()
	for _, w := range want {
		if !strings.Contains(x.text(), w) {
			x.t.Errorf("no %q on the screen:\n%s", w, x.text())
		}
	}
}

func TestValuesDefinitionsAndOutput(t *testing.T) {
	x := newScreen(t)
	x.enter(`(define (f n) (* n 7))`)
	x.enter(`(f 6)`)
	x.enter(`(write-string "hi\n")`)
	x.enter(`(write-error (list 1 2))`)
	x.enter(`(eof-object? (read))`)
	x.shows("wil> (f 6)", "\n42", "\nhi", "(1 2)", "\n#t")
}

func TestContinuationLine(t *testing.T) {
	x := newScreen(t)
	x.enter(`(+ 1`)
	x.shows("wil> (+ 1⏎")
	x.enter(`2)`)
	x.shows("\n3")
}

func TestErrors(t *testing.T) {
	x := newScreen(t)
	for _, c := range []struct{ src, want string }{
		{`(car 5)`, "wil error 1: not a pair: 5"},
		{`nope`, "wil error 5: unbound symbol: nope"},
		{`(error "no" 7)`, "wil error 26: no: 7"},
		{`)`, "wil error 13: bad input text"},
	} {
		x.enter(c.src)
		x.shows(c.want)
	}
	x.enter(`(+ 20 22)`)
	x.shows("\n42")
}

// Ctrl+C stops a loop and the definitions stay; Esc does not pause.
func TestCancelAndNoPause(t *testing.T) {
	x := newScreen(t)
	x.enter(`(define x 99) (define (spin) (spin))`)
	x.send(tea.PasteMsg{Content: `(spin)`})
	x.key(tea.KeyEnter, 0)
	x.key(tea.KeyEsc, 0)
	if strings.Contains(x.text(), "paused") {
		t.Errorf("paused:\n%s", x.text())
	}
	x.key('c', tea.ModCtrl)
	x.settle()
	x.shows("cancelled")
	x.enter(`x`)
	x.shows("\n99")
}

// An aborted loop may still be stopping when the next line runs.
func TestAbortThenRunAtOnce(t *testing.T) {
	x := newScreen(t)
	x.enter(`(define (spin) (spin))`)
	for range 5 {
		x.send(tea.PasteMsg{Content: `(spin)`})
		x.key(tea.KeyEnter, 0)
		x.key('\\', tea.ModCtrl)
		x.enter(`(+ 40 2)`)
	}
	x.shows("aborted", "\n42")
}

func TestExit(t *testing.T) {
	x := newScreen(t)
	x.enter(`(Os.exit 3)`)
	if code := x.u.Code(); code != 3 {
		t.Errorf("code %d", code)
	}
}

// Closing with a loop running stops it and does not wait for ever.
func TestCloseWhileRunning(t *testing.T) {
	x := newScreen(t)
	x.enter(`(define (spin) (spin))`)
	x.send(tea.PasteMsg{Content: `(spin)`})
	x.key(tea.KeyEnter, 0)
	done := make(chan struct{})
	go func() { x.u.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("Close did not return")
	}
}
