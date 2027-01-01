// Package diag words a compile error and says where in the source it is.
//
// The compiler writes the form it refused and the reason. It has no positions;
// instead it writes (%at N) as it starts on each form of the source, and the
// form it refused is looked for inside form N.
package diag

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/rsdoiel/wil/internal/syntax"
)

// ErrorWords says what each error code of the runtime means (CONTRACT.md,
// Errors).
var ErrorWords = map[int]string{
	1: "not a pair", 2: "not a number", 3: "number out of range",
	4: "division by zero", 5: "unbound symbol", 6: "not a procedure",
	7: "wrong number of arguments", 8: "wrong number of parts",
	9: "not a name", 10: "not a proper list", 11: "wrong type of object",
	12: "index, byte or length out of range", 13: "bad input text",
	14: "define below top level", 15: "evaluator stack full or empty",
	16: "out of memory", 17: "output buffer full",
	18: "value cannot be printed", 19: "no such primitive",
	20: "internal error: unknown stack frame", 21: "input or output failed",
	22: "no such method", 23: "stale instance",
	24: "a host function failed", 25: "exit requested",
	26: "error raised by the program",
	27: "interrupted",
}

// rejections are the reasons the compiler gives when it refuses a form. It has
// no error primitive, so each arrives as "FORMwil error 1: REASON".
var rejections = map[string]bool{
	"bad-form": true, "bad-constant": true, "define-below-top-level": true,
	"macro-name-reused": true, "macro-defined-twice": true,
	"macro-used-above-its-definition": true,
	"macro-named-like-a-primitive":    true, "too-many-symbol-names": true,
	"too-many-procedures": true,
	"main-exported":       true, "bad-main": true, "defined-twice": true,
	"reserved-name": true, "not-a-definition": true, "no-such-record": true,
	"bad-record-name": true, "duplicate-method": true, "no-symbol-file": true,
	"interface-below-top-level": true, "interface-outside-module": true,
	"method-below-top-level": true, "method-outside-module": true,
	"record-below-top-level": true, "record-outside-module": true,
	"unused-import": true, "unknown-name": true, "export-undefined": true,
	"after-module": true, "begin-not-last": true, "dot-in-definition": true,
	"method-arity": true, "method-receiver": true, "named-twice": true,
	"set-of-import": true, "set-of-primitive": true, "unknown-method": true,
	"built-in-macro-name": true, "built-in-procedure-name": true,
}

/** Place is a line and a column, counted from 1 (the column in bytes). The
 * zero Place means the position is not known.
 *
 * Example:
 *   p := Place{Line: 3, Col: 5}
 */
type Place struct{ Line, Col int }

/** Diag is a compile error worded for a person.
 *
 * Fields:
 *   Words — what is wrong, with no position in it
 *   Place — where, or the zero Place
 *   Also — the other places the refused form is written, inside the same
 *     form of the source
 *
 * Example:
 *   d := Explain([]byte("(if)"), false, 1, "(if)wil error 1: bad-form")
 */
type Diag struct {
	Words string
	Place Place
	Also  []Place
}

/** Suffix gives " (also at L:C, L:C)", or "" when there is no other place.
 *
 * Returns:
 *   string — the text to put after Words
 *
 * Example:
 *   s := Diag{Also: []Place{{7, 9}}}.Suffix() // " (also at 7:9)"
 */
func (d Diag) Suffix() string {
	if len(d.Also) == 0 {
		return ""
	}
	at := make([]string, len(d.Also))
	for i, p := range d.Also {
		at[i] = fmt.Sprintf("%d:%d", p.Line, p.Col)
	}
	return " (also at " + strings.Join(at, ", ") + ")"
}

/** Line gives the error as one line, "name:line:col: words", leaving out
 * the line and column when they are not known.
 *
 * Parameters:
 *   name (string) — the file or module, "" for none
 *
 * Returns:
 *   string — the line
 *
 * Example:
 *   s := Diag{Words: "bad form: (if)", Place: Place{3, 5}}.Line("bad.wil")
 */
func (d Diag) Line(name string) string {
	s := d.Words + d.Suffix()
	switch {
	case d.Place.Line > 0 && name != "":
		return fmt.Sprintf("%s:%d:%d: %s", name, d.Place.Line, d.Place.Col, s)
	case d.Place.Line > 0:
		return fmt.Sprintf("%d:%d: %s", d.Place.Line, d.Place.Col, s)
	case name != "":
		return name + ": " + s
	}
	return s
}

// marker is what the compiler writes as it starts on a form of the source.
var marker = regexp.MustCompile(`\(%at (-?[0-9]+)\)`)

/** NoAt is the form number of a source the compiler wrote no marker for. */
const NoAt = -1

/** Split takes the compiler's markers out of what it wrote to standard error.
 *
 * Parameters:
 *   stderr (string) — the compiler's standard error
 *
 * Returns:
 *   message (string) — what follows the last marker
 *   at (int) — the last marker's number, NoAt if there is none
 *
 * Example:
 *   m, at := Split("(%at 1)(%at 2)(if)wil error 1: bad-form") // "(if)wil error 1: bad-form", 2
 */
func Split(stderr string) (message string, at int) {
	all := marker.FindAllStringSubmatchIndex(stderr, -1)
	if all == nil {
		return stderr, NoAt
	}
	last := all[len(all)-1]
	n, err := strconv.Atoi(stderr[last[2]:last[3]])
	if err != nil {
		n = NoAt
	}
	return stderr[last[1]:], n
}

/** Explain words what the compiler wrote when it refused a source, and finds
 * the place.
 *
 * Parameters:
 *   source ([]byte) — what was compiled, without the imports' symbol forms
 *   module (bool) — the source is one module form, not a program
 *   at (int) — the form the compiler was on, as Split gives it
 *   message (string) — the compiler's message, as Split gives it
 *
 * Returns:
 *   Diag — the words and the place; the words are message itself, on one line,
 *     if it is not a wil error
 *
 * Example:
 *   d := Explain([]byte("(if)"), false, 1, "(if)wil error 1: bad-form") // "bad form: (if)" at 1:1
 */
func Explain(source []byte, module bool, at int, message string) Diag {
	message = strings.ReplaceAll(strings.TrimSpace(message), "\n", " ")
	i := strings.LastIndex(message, "wil error ")
	if i < 0 {
		return Diag{Words: message}
	}
	form := message[:i]
	number, value, _ := strings.Cut(message[i+len("wil error "):], ":")
	value = strings.TrimSpace(value)
	code, err := strconv.Atoi(number)
	words, known := ErrorWords[code]
	if err != nil || !known {
		return Diag{Words: message}
	}
	if code == 13 {
		if problem, place := unbalanced(source); problem != "" {
			return Diag{Words: problem, Place: place}
		}
	}
	rejected := code == 1 && form != "" && rejections[value]
	if rejected {
		d := Diag{Words: strings.ReplaceAll(value, "-", " ") + ": " + form}
		d.locate(source, module, at, form)
		return d
	}
	if value != "" {
		words += ": " + value
	}
	if form != "" {
		words += " (after writing " + form + ")"
	}
	d := Diag{Words: words}
	d.locate(source, module, at, "")
	return d
}

// locate finds form inside form number at of the source, all of the source when
// at is 0. Where it is not found, the place is the start of form number at.
func (d *Diag) locate(source []byte, module bool, at int, form string) {
	if at < 0 {
		return
	}
	file, err := syntax.Parse(source)
	if err != nil {
		return
	}
	region := forms(file.Nodes)
	var start *syntax.Node
	if module && len(region) > 0 {
		if at > 0 {
			region = region[0].Forms()
		}
	}
	if at > 0 {
		// a module's items count from 0, "module"; a program's forms from 1
		i := at
		if !module {
			i = at - 1
		}
		if i >= len(region) {
			return
		}
		start = region[i]
		region = region[i : i+1]
	}
	var found []Place
	if want := parseForm(form); want != nil {
		var walk func(n *syntax.Node)
		walk = func(n *syntax.Node) {
			if same(n, want) {
				found = append(found, Place{n.Line, n.Col})
				return
			}
			for _, item := range forms(n.Items) {
				walk(item)
			}
		}
		for _, n := range region {
			walk(n)
		}
	}
	switch {
	case len(found) > 0:
		d.Place, d.Also = found[0], found[1:]
	case start != nil:
		d.Place = Place{start.Line, start.Col}
	}
}

// forms gives the nodes that are not comments.
func forms(nodes []*syntax.Node) []*syntax.Node {
	out := make([]*syntax.Node, 0, len(nodes))
	for _, n := range nodes {
		if n.Kind != syntax.Comment {
			out = append(out, n)
		}
	}
	return out
}

// parseForm reads the one form the compiler wrote, nil if it is not one.
func parseForm(form string) *syntax.Node {
	if form == "" {
		return nil
	}
	file, err := syntax.Parse([]byte(form))
	if err != nil {
		return nil
	}
	if n := forms(file.Nodes); len(n) == 1 {
		return n[0]
	}
	return nil
}

// same says whether two nodes read as the same value.
func same(a, b *syntax.Node) bool {
	if a.Kind != b.Kind {
		return false
	}
	if a.Kind != syntax.List {
		return a.Text == b.Text
	}
	x, y := forms(a.Items), forms(b.Items)
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if !same(x[i], y[i]) {
			return false
		}
	}
	return true
}

/** unbalanced finds the parenthesis that has no partner, reading comments and
 * strings as the reader does.
 *
 * Parameters:
 *   source ([]byte) — a program
 *
 * Returns:
 *   string — what is wrong, or "" if they all match
 *   Place — the parenthesis
 *
 * Example:
 *   unbalanced([]byte("(a\n(b)")) // "the ( is never closed", 1:1
 */
func unbalanced(source []byte) (string, Place) {
	var open []Place // each ( still open
	line, col, comment, quoted, escaped := 1, 0, false, false, false
	for _, b := range source {
		col++
		switch {
		case b == '\n':
			line, col, comment = line+1, 0, false
			escaped = false
		case comment:
		case quoted:
			switch {
			case escaped:
				escaped = false
			case b == '\\':
				escaped = true
			case b == '"':
				quoted = false
			}
		case b == '"':
			quoted = true
		case b == ';':
			comment = true
		case b == '(':
			open = append(open, Place{line, col})
		case b == ')':
			if len(open) == 0 {
				return "the ) closes nothing", Place{line, col}
			}
			open = open[:len(open)-1]
		}
	}
	if len(open) == 0 {
		return "", Place{}
	}
	// the outermost: a missing ) leaves the whole top-level form open
	return "the ( is never closed", open[0]
}
