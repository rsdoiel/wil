// Package replui is `wil repl`: a wil session behind the repl module's screen.
// It is apart from the wil package so that embedding wil does not bring in the
// terminal libraries.
package replui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/rsdoiel/repl"

	"github.com/rsdoiel/wil"
	"github.com/rsdoiel/wil/internal/diag"
)

const prompt = "wil> "

/** UI is one REPL: a screen and the session its lines are evaluated in.
 *
 * Example:
 *   u, err := replui.New()
 *   if err != nil { ... }
 *   defer u.Close()
 *   err = u.Run(ctx)
 *   os.Exit(u.Code())
 */
type UI struct {
	repl *repl.Repl

	// mu guards the rest: an aborted command may still be stopping when the
	// next one starts, and a session is for one goroutine at a time
	mu      sync.Mutex
	session *wil.Session // nil once closed
	out     *lines
	code    int
}

// lines is the session's output, which knows whether a line is unfinished.
type lines struct {
	to   io.Writer
	open bool
}

func (l *lines) Write(p []byte) (int, error) {
	if len(p) > 0 {
		l.open = p[len(p)-1] != '\n'
	}
	return l.to.Write(p)
}

// line writes text on a line of its own.
func (l *lines) line(text string) {
	if l.open {
		fmt.Fprintln(l)
	}
	fmt.Fprintln(l, text)
}

/** New makes a UI with a session that has the standard modules and Os.
 *
 * Returns:
 *   *UI — ready for Run
 *   error — the session did not start
 */
func New() (*UI, error) {
	u := &UI{repl: repl.New(repl.WithPrompt(prompt))}
	u.out = &lines{to: u.repl.Output()}
	// not a context that ends: a line is stopped by its own, and the session
	// carries on
	s, err := wil.New(context.Background(), wil.WithStreams(nil, u.out, u.out), wil.WithOs())
	if err != nil {
		u.repl.Close()
		return nil, err
	}
	u.session = s
	u.repl.Line(u.eval)
	u.repl.Complete(complete)
	u.repl.Unbind("esc") // wil code cannot be paused, so do not offer it
	fmt.Fprintf(u.repl.Output(), "wil %s. Ctrl+D on an empty line, or (Os.exit 0), leaves.\n", wil.Version)
	return u, nil
}

// eval is the handler for one input.
func (u *UI) eval(ctx context.Context, rs *repl.Session, input string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.session == nil {
		return nil
	}
	u.out.open = false // the screen starts each input on a new line
	// what this line writes goes to its Session, which makes a loop that
	// prints wait for the screen, and drops it after an abort
	u.out.to = rs
	defer func() { u.out.to = u.repl.Output() }()
	value, err := u.session.EvalContext(ctx, input)
	var exit *wil.ExitError
	var trap *wil.TrapError
	switch {
	case ctx.Err() != nil:
		return ctx.Err() // repl says how it ended
	case errors.As(err, &exit):
		u.code = exit.Code
		rs.Quit()
	case errors.As(err, &trap):
		u.out.line(describe(trap))
	case err != nil:
		return err
	case value != "":
		u.out.line(value)
	}
	return nil
}

/** Run shows the screen until the person leaves. */
func (u *UI) Run(ctx context.Context) error { return u.repl.Run(ctx) }

/** Code is the exit code: what Os.exit was given, else 0. */
func (u *UI) Code() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.code
}

/** Close stops a running line and ends the session. It may be called again. */
func (u *UI) Close() {
	u.repl.Close() // cancels the running line, which then lets go of mu
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.session != nil {
		u.session.Close()
		u.session = nil
	}
}

// complete reports whether every parenthesis and string of input is closed.
// One that closes too many is complete, so that the reader can say so.
func complete(input string) bool {
	depth, inString := 0, false
	for i := 0; i < len(input); i++ {
		switch c := input[i]; {
		case inString && c == '\\':
			i++
		case c == '"':
			inString = !inString
		case inString:
		case c == ';':
			if end := strings.IndexByte(input[i:], '\n'); end >= 0 {
				i += end
			} else {
				i = len(input)
			}
		case c == '(':
			depth++
		case c == ')':
			depth--
		}
	}
	return !inString && depth <= 0
}

// describe is the line for an error no guard caught.
func describe(trap *wil.TrapError) string {
	if trap.Code == 0 {
		first, _, _ := strings.Cut(trap.Error(), "\n")
		return first
	}
	words := trap.Message
	if words == "" {
		words = diag.ErrorWords[trap.Code]
		if trap.Value != nil {
			words += ": " + show(trap.Value)
		}
	}
	return fmt.Sprintf("wil error %d: %s", trap.Code, words)
}

// show gives the value an error carries much as wil writes it.
func show(v any) string {
	switch v := v.(type) {
	case bool:
		if v {
			return "#t"
		}
		return "#f"
	case string:
		return fmt.Sprintf("%q", v)
	case []any:
		parts := make([]string, len(v))
		for i, e := range v {
			parts[i] = show(e)
		}
		return "(" + strings.Join(parts, " ") + ")"
	}
	return fmt.Sprint(v)
}
