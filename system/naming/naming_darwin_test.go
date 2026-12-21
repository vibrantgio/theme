//go:build darwin && cgo

package naming

import "testing"

// The test reads the platform's own comparison, so it runs only in a build that
// can ask it. The one measured divergence, the sharp s against a name spelled
// with "ss", is in no fixture row.
func TestPlatformAndGoAgree(t *testing.T) {
	sign := func(n int) int {
		switch {
		case n < 0:
			return -1
		case n > 0:
			return 1
		}
		return 0
	}
	for _, a := range fixture {
		for _, b := range fixture {
			if p, g := sign(platformCompare(a, b)), sign(compareGo(a, b)); p != g {
				t.Errorf("%q against %q: the platform answers %d, the Go order %d", a, b, p, g)
			}
		}
	}
}
