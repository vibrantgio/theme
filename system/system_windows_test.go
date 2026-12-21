package system

import (
	"image/color"
	"testing"
)

func TestWindowsSourceCarriesAccentColor(t *testing.T) {
	want := color.NRGBA{R: 0x00, G: 0x78, B: 0xD7, A: 0xFF}
	src := &windowsSource{
		readAccentFn: func() (color.NRGBA, bool) { return want, true },
	}
	a, err := src.Read()
	if err != nil {
		t.Fatalf("Read(): %v", err)
	}
	if !a.AccentColorSet || a.AccentColor != want {
		t.Errorf("Read() AccentColor=%+v set=%v; want %+v, true", a.AccentColor, a.AccentColorSet, want)
	}
	if a.Dark {
		t.Error("Dark = true; Windows dark mode is not read yet")
	}
}

func TestWindowsSourceNoAccent(t *testing.T) {
	src := &windowsSource{
		readAccentFn: func() (color.NRGBA, bool) { return color.NRGBA{}, false },
	}
	a, err := src.Read()
	if err != nil {
		t.Fatalf("Read(): %v", err)
	}
	if a != (Appearance{}) {
		t.Errorf("no-accent Read() = %+v; want the zero Appearance", a)
	}
}

func TestReadAccentColorLive(t *testing.T) {
	c, ok := readAccentColor()
	t.Logf("live DWM AccentColor: %+v (set=%v)", c, ok)
	if ok && c.A != 0xFF {
		t.Errorf("live c alpha = %#02x; want opaque", c.A)
	}
}
