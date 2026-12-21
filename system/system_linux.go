package system

import (
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// Older GNOME has no accent-color key, and the gsettings error folds to no
// accent. The KDE key exists only when the user picked an explicit accent. The
// GNOME read is a fork and exec of gsettings, too costly per poll tick, so the
// accent is re-read at most once per accentInterval.
type linuxSource struct {
	accentInterval time.Duration
	now            func() time.Time           // injectable clock for tests
	readAccentFn   func() (color.NRGBA, bool) // injectable accent reader for tests

	mu         sync.Mutex
	color      color.NRGBA
	colorSet   bool
	accentRead bool
	accentAt   time.Time
}

func newLinuxSource() *linuxSource {
	return &linuxSource{
		accentInterval: 10 * time.Second,
		now:            time.Now,
		readAccentFn:   readLinuxAccent,
	}
}

func (s *linuxSource) Read() (Appearance, error) {
	c, ok := s.readAccentThrottled()
	return Appearance{
		AccentColor:    c,
		AccentColorSet: ok,
	}, nil
}

// The first Read always reads, so the initial Appearance is accurate.
func (s *linuxSource) readAccentThrottled() (color.NRGBA, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if !s.accentRead || now.Sub(s.accentAt) >= s.accentInterval {
		s.color, s.colorSet = s.readAccentFn()
		s.accentRead = true
		s.accentAt = now
	}
	return s.color, s.colorSet
}

func readLinuxAccent() (color.NRGBA, bool) {
	switch desktopFromXDG(os.Getenv("XDG_CURRENT_DESKTOP")) {
	case "gnome":
		return readGNOMEAccent()
	case "kde":
		return readKDEAccent()
	}
	return color.NRGBA{}, false
}

func readGNOMEAccent() (color.NRGBA, bool) {
	out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface", "accent-color").Output()
	if err != nil {
		return color.NRGBA{}, false
	}
	return gnomeAccentColor(string(out))
}

func readKDEAccent() (color.NRGBA, bool) {
	content, err := os.ReadFile(filepath.Join(configHome(), "kdeglobals"))
	if err != nil {
		return color.NRGBA{}, false
	}
	return kdeGlobalsAccent(string(content))
}

// KDE keeps kdeglobals in $XDG_CONFIG_HOME, which the basedir spec defaults to
// ~/.config.
func configHome() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config")
}

// A Linux desktop publishes no colour that an application that has chosen none
// should paint itself with.
func platformColor() (color.NRGBA, bool) { return color.NRGBA{}, false }

func defaultSource() Source { return newLinuxSource() }
