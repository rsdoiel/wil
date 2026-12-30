package cli

import (
	"strings"
	"testing"
)

// A bare program catches errors too, and one it does not catch ends it.
func TestRunGuard(t *testing.T) {
	code, stdout, stderr := run(t,
		`(write-string (guard (e (error-message e)) (error "caught" 1)))`, "")
	if code != 0 || stdout != "caught: 1" || stderr != "" {
		t.Errorf("code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, _, stderr = run(t, `(error "not caught" (cons 1 2))`, "")
	if code != 1 || !strings.Contains(stderr, "wil error 26: not caught: (1 . 2)") {
		t.Errorf("code %d, stderr %q", code, stderr)
	}
}
