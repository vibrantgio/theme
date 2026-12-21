package system

import (
	"image/color"

	"golang.org/x/sys/windows/registry"
)

// golang.org/x/sys/windows/registry is pure syscalls, no cgo. Unlike the darwin
// source there is no throttle: a registry query is a few syscalls, microseconds
// against the poll interval.
type windowsSource struct {
	readAccentFn func() (color.NRGBA, bool) // injectable for tests
}

func newWindowsSource() *windowsSource {
	return &windowsSource{readAccentFn: readAccentColor}
}

func (s *windowsSource) Read() (Appearance, error) {
	c, ok := s.readAccentFn()
	return Appearance{
		AccentColor:    c,
		AccentColorSet: ok,
	}, nil
}

func readAccentColor() (color.NRGBA, bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\DWM`, registry.QUERY_VALUE)
	if err != nil {
		return color.NRGBA{}, false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AccentColor")
	if err != nil {
		return color.NRGBA{}, false
	}
	return nrgbaFromABGR(uint32(v)), true
}

// The DWM AccentColor is the user's own choice and arrives as
// Appearance.AccentColor, so Windows publishes no colour that an application
// that has chosen none should paint itself with.
func platformColor() (color.NRGBA, bool) { return color.NRGBA{}, false }

func defaultSource() Source { return newWindowsSource() }
