package replui

import (
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// A loop that prints waits for the screen: it does not queue output without
// limit. n counts the kilobytes it wrote while nothing was drawn.
func TestPrintingLoopIsHeldBack(t *testing.T) {
	x := newScreen(t)
	x.enter(`(define n 0) (define k (Strings.repeat "x" 1000))`)
	x.enter(`(define (f) (set! n (+ n 1)) (write-string k) (f))`)
	x.send(tea.PasteMsg{Content: `(f)`})
	x.key(tea.KeyEnter, 0)
	time.Sleep(2 * time.Second) // nothing draws meanwhile
	x.key('c', tea.ModCtrl)
	x.settle()
	x.enter(`(write-string "\ncount: ") n`)
	text := x.text()
	rows := strings.Fields(text[strings.LastIndex(text, "count: "):])
	n, err := strconv.Atoi(rows[1])
	t.Log("kilobytes written:", n)
	if err != nil || n > 3000 {
		t.Errorf("%d kilobytes queued (%v)", n, err)
	}
}
