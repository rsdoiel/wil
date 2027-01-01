package cli

import (
	"strings"
	"testing"
)

// The REPL needs a terminal: anything else is refused with one line.
func TestReplNeedsATerminal(t *testing.T) {
	code, out, errs := run(t, "", "(+ 1 2)\n", "repl")
	if code != 74 || out != "" || errs != "wil: repl needs a terminal\n" {
		t.Errorf("exit %d, out %q, err %q", code, out, errs)
	}
}

func TestReplTakesNoArguments(t *testing.T) {
	code, _, errs := run(t, "", "", "repl", "x.wil")
	if code != 2 || !strings.Contains(errs, "repl takes no arguments") {
		t.Errorf("exit %d, err %q", code, errs)
	}
}
