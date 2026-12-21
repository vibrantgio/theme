package system

import (
	"errors"
	"image/color"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// os/exec rather than cgo and NSUserDefaults: NSUserDefaults caches keys
// in-process and would need CFPreferencesAppSynchronize before every poll to see
// an external `defaults write`, while the `defaults` binary always reads fresh
// state through cfprefsd. Each `defaults` call is a fork and exec, measured at
// about 5.5 ms. So dark mode, which a UI must track promptly, is read on every
// Read, and the accent, which changes rarely, at most once per accentInterval.
type darwinSource struct {
	accentInterval time.Duration
	now            func() time.Time // injectable clock for tests
	readAccentFn   func() Accent    // injectable accent reader for tests

	mu         sync.Mutex
	accent     Accent
	accentRead bool
	accentAt   time.Time
}

// The accent key and the platform's colour set follow settings that a user
// changes by hand, where arriving within a poll or two is prompt enough.
const slowReadInterval = 10 * time.Second

func newDarwinSource() *darwinSource {
	return &darwinSource{
		accentInterval: slowReadInterval,
		now:            time.Now,
		readAccentFn:   readAccent,
	}
}

func (s *darwinSource) Read() (Appearance, error) {
	return Appearance{
		Dark:   readDark(),
		Accent: s.readAccentThrottled(),
	}, nil
}

// The first Read always execs, so the initial Appearance is accurate.
func (s *darwinSource) readAccentThrottled() Accent {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if !s.accentRead || now.Sub(s.accentAt) >= s.accentInterval {
		s.accent = s.readAccentFn()
		s.accentRead = true
		s.accentAt = now
	}
	return s.accent
}

// A missing key, the cfprefsd "does not exist" path, means light mode and is
// not an error.
func readDark() bool {
	out, err := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	if err != nil {
		// A missing key surfaces as an ExitError with stderr "does not exist". Any other
		// failure also collapses to light rather than to an error stream.
		var ee *exec.ExitError
		_ = errors.As(err, &ee)
		return false
	}
	return strings.TrimSpace(string(out)) == "Dark"
}

// A missing key is macOS's Multicolour default. The enum's zero value carries
// the no-accent meaning: a raw integer would conflate absent with red.
func readAccent() Accent {
	out, err := exec.Command("defaults", "read", "-g", "AppleAccentColor").Output()
	if err != nil {
		return AccentDefault
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return AccentDefault
	}
	return accentFromIndex(n)
}

// The mapping macOS has used since accent colours appeared in 10.14;
// Multicolour is the absent key, handled in readAccent. A value outside the
// range folds to AccentDefault rather than to a guess.
func accentFromIndex(n int) Accent {
	switch n {
	case -1:
		return AccentGraphite
	case 0:
		return AccentRed
	case 1:
		return AccentOrange
	case 2:
		return AccentYellow
	case 3:
		return AccentGreen
	case 4:
		return AccentBlue
	case 5:
		return AccentPurple
	case 6:
		return AccentPink
	}
	return AccentDefault
}

// systemBlue is the colour macOS paints an application that has chosen none of
// its own.
func platformColor() (color.NRGBA, bool) { return AccentBlue.Color() }

func defaultSource() Source { return newDarwinSource() }
