package naming

import (
	"sync"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// Zero only for names that are equal byte for byte: two names that differ only
// in a way the collation ignores still order. It needs no window and no
// NSApplication, and any goroutine may call it.
func Compare(a, b string) int { return platformCompare(a, b) }

// A caller with a tie rule of its own must use a stable sort, since Compare
// answers zero only for names that are equal.
func Less(a, b string) bool { return Compare(a, b) < 0 }

// The options are the three that localizedStandardCompare: carries. A
// collate.Collator keeps a working buffer and so is not safe for concurrent
// use; the mutex is for that constraint, not for contention.
var (
	collatorMu sync.Mutex
	collator   = collate.New(language.Und, collate.Numeric, collate.Force)
)

// Where two digit runs spell the same number, macOS puts the one with fewer
// leading zeros first and the collator puts it last, so the zeros are dropped for
// the collation and break the tie afterwards. The sharp s against "ss" orders the
// other way round on macOS; where no platform decides, the collator's order
// stands.
func compareGo(a, b string) int {
	ka, za := dropLeadingZeros(a)
	kb, zb := dropLeadingZeros(b)
	collatorMu.Lock()
	c := collator.CompareString(ka, kb)
	collatorMu.Unlock()
	if c != 0 {
		return c
	}
	// Equal collation of the stripped names means the same run structure,
	// so the two zero counts line up run for run.
	for i := 0; i < len(za) && i < len(zb); i++ {
		if za[i] != zb[i] {
			if za[i] < zb[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(za) < len(zb):
		return -1
	case len(za) > len(zb):
		return 1
	}
	return 0
}

// A run of zeros keeps its last digit, so "000" reads as "0". The second result
// holds how many zeros each run lost, in the order of the runs.
func dropLeadingZeros(s string) (string, []int) {
	var zeros []int
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); {
		if !isDigit(s[i]) {
			out = append(out, s[i])
			i++
			continue
		}
		run := i
		for run < len(s) && isDigit(s[run]) {
			run++
		}
		start := i
		for start < run-1 && s[start] == '0' {
			start++
		}
		zeros = append(zeros, start-i)
		out = append(out, s[start:run]...)
		i = run
	}
	return string(out), zeros
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }
