package system

import (
	"image/color"
	"testing"
	"time"
)

var testColor = color.NRGBA{R: 0x35, G: 0x84, B: 0xE4, A: 0xFF}

// An injected clock and a counting reader keep the assertion deterministic,
// with no exec.
func TestLinuxAccentThrottled(t *testing.T) {
	var clock time.Time
	accentReads := 0

	src := &linuxSource{
		accentInterval: 10 * time.Second,
		now:            func() time.Time { return clock },
		readAccentFn: func() (color.NRGBA, bool) {
			accentReads++
			return testColor, true
		},
	}

	const polls = 60
	for i := range polls {
		a, err := src.Read()
		if err != nil {
			t.Fatalf("Read() %d: %v", i, err)
		}
		if !a.AccentColorSet || a.AccentColor != testColor {
			t.Fatalf("Read() %d: AccentColor=%+v set=%v; want the cached or a fresh colour", i, a.AccentColor, a.AccentColorSet)
		}
		clock = clock.Add(time.Second)
	}

	// Over 60 s at a 10 s interval: reads at t=0,10,20,30,40,50 → 6 reads.
	if accentReads > 6 {
		t.Errorf("accent read %d times over %d polls; want ≤ 6 (once per 10 s)", accentReads, polls)
	}
	if accentReads >= polls {
		t.Fatalf("accent not throttled: read %d times for %d polls", accentReads, polls)
	}
}

func TestLinuxAccentReadOnFirstCall(t *testing.T) {
	var clock time.Time
	accentReads := 0
	src := &linuxSource{
		accentInterval: 10 * time.Second,
		now:            func() time.Time { return clock },
		readAccentFn: func() (color.NRGBA, bool) {
			accentReads++
			return testColor, true
		},
	}
	a, err := src.Read()
	if err != nil {
		t.Fatalf("Read(): %v", err)
	}
	if accentReads != 1 {
		t.Fatalf("first Read() performed %d accent reads; want exactly 1", accentReads)
	}
	if !a.AccentColorSet || a.AccentColor != testColor {
		t.Errorf("first Read() AccentColor=%+v set=%v; want the injected colour", a.AccentColor, a.AccentColorSet)
	}
}

func TestLinuxAccentRefreshesAfterInterval(t *testing.T) {
	var clock time.Time
	c, set := testColor, true
	src := &linuxSource{
		accentInterval: 10 * time.Second,
		now:            func() time.Time { return clock },
		readAccentFn:   func() (color.NRGBA, bool) { return c, set },
	}

	if a, _ := src.Read(); !a.AccentColorSet || a.AccentColor != testColor {
		t.Fatalf("initial accent=%+v set=%v; want the colour", a.AccentColor, a.AccentColorSet)
	}
	c, set = color.NRGBA{}, false
	clock = clock.Add(9 * time.Second)
	if a, _ := src.Read(); !a.AccentColorSet {
		t.Errorf("accent before interval cleared; want the cached colour")
	}
	clock = clock.Add(2 * time.Second) // total 11 s ≥ 10 s
	if a, _ := src.Read(); a.AccentColorSet {
		t.Errorf("accent after interval still set; want no accent")
	}
}

func TestLinuxSourceNoAccent(t *testing.T) {
	src := &linuxSource{
		accentInterval: 10 * time.Second,
		now:            time.Now,
		readAccentFn:   func() (color.NRGBA, bool) { return color.NRGBA{}, false },
	}
	a, err := src.Read()
	if err != nil {
		t.Fatalf("Read(): %v", err)
	}
	if a != (Appearance{}) {
		t.Errorf("no-accent Read() = %+v; want the zero Appearance", a)
	}
}
