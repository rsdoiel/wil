package cli

import (
	"context"
	"io"
	"os"

	"github.com/charmbracelet/x/term"

	"github.com/rsdoiel/wil/internal/replui"
)

const exitIO = 74

// runRepl is wil repl. The screen takes the terminal itself, so both ends of
// it must be one.
func runRepl(args []string, stdin io.Reader, stdout io.Writer, fail func(int, string, ...any) int) int {
	if len(args) != 0 {
		return fail(exitUsage, "repl takes no arguments")
	}
	if !isTerminal(stdin) || !isTerminal(stdout) {
		return fail(exitIO, "repl needs a terminal")
	}
	u, err := replui.New()
	if err != nil {
		return fail(exitInternal, "repl: %v", err)
	}
	defer u.Close()
	if err := u.Run(context.Background()); err != nil {
		return fail(exitIO, "repl: %v", err)
	}
	return u.Code()
}

func isTerminal(stream any) bool {
	f, ok := stream.(*os.File)
	return ok && term.IsTerminal(f.Fd())
}
