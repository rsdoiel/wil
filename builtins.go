package wil

import (
	_ "embed"

	"github.com/rsdoiel/wil/internal/syntax"
)

// The compiler's helpers and built-ins, which are written to run on the seed,
// so the evaluator Eval uses takes them as they are; then what Eval adds.
var (
	//go:embed compiler/010-base.wil
	compilerBase string
	//go:embed compiler/050-builtins.wil
	compilerBuiltins string
	//go:embed eval.wil
	evalForms string
)

// expanding wraps source for eval.wil to expand and evaluate. A source that
// does not parse is given to the reader as it is, which reports the error.
func expanding(source string) string {
	if _, err := syntax.Parse([]byte(source)); err != nil {
		return source
	}
	// the newline ends a comment on the last line
	return "(c:eval (quote (" + source + "\n)))"
}

// ensureBuiltins loads the built-ins before the session's first Eval.
func (s *Session) ensureBuiltins() error {
	if s.builtins {
		return nil
	}
	for _, src := range []string{compilerBase, compilerBuiltins, evalForms} {
		if _, err := s.h.Eval(src); err != nil {
			return err
		}
	}
	s.builtins = true
	return nil
}
