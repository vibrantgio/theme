package system

import (
	"os/exec"
	"testing"
	"time"
)

// On the development machine this reports about 5.5 ms/op for a single key, so
// an unthrottled two-exec Read is about 11 ms, about 1.1% CPU at a 1 s poll.
func BenchmarkDarwinDefaultsExec(b *testing.B) {
	if _, err := exec.LookPath("defaults"); err != nil {
		b.Skipf("defaults binary unavailable: %v", err)
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = readDark()
	}
}

// An injected clock and a counting accent reader keep the assertion
// deterministic, with no fork and exec.
func TestDarwinAccentThrottledBelowDark(t *testing.T) {
	var clock time.Time
	accentReads := 0

	src := &darwinSource{
		accentInterval: 10 * time.Second,
		now:            func() time.Time { return clock },
		readAccentFn: func() Accent {
			accentReads++
			return AccentGraphite
		},
	}

	// A 1 s poll over 60 s, with a 10 s accent interval.
	const polls = 60
	for i := range polls {
		a, err := src.Read()
		if err != nil {
			t.Fatalf("Read() %d: %v", i, err)
		}
		if a.Accent != AccentGraphite {
			t.Fatalf("Read() %d: Accent=%d; want AccentGraphite (cached or fresh)", i, a.Accent)
		}
		clock = clock.Add(time.Second)
	}

	// Reads at t = 0, 10, 20, 30, 40 and 50 s: 6 reads.
	if accentReads > 6 {
		t.Errorf("accent read %d times over %d polls; want ≤ 6 (once per 10 s)", accentReads, polls)
	}
	if accentReads >= polls {
		t.Fatalf("accent not throttled: read %d times for %d polls", accentReads, polls)
	}
	t.Logf("accent read %d times over %d one-second polls (throttle working)", accentReads, polls)
}

func TestDarwinAccentReadOnFirstCall(t *testing.T) {
	var clock time.Time
	accentReads := 0
	src := &darwinSource{
		accentInterval: 10 * time.Second,
		now:            func() time.Time { return clock },
		readAccentFn: func() Accent {
			accentReads++
			return AccentGreen
		},
	}
	a, err := src.Read()
	if err != nil {
		t.Fatalf("Read(): %v", err)
	}
	if accentReads != 1 {
		t.Fatalf("first Read() performed %d accent reads; want exactly 1", accentReads)
	}
	if a.Accent != AccentGreen {
		t.Errorf("first Read() Accent=%d; want AccentGreen", a.Accent)
	}
}

func TestDarwinAccentRefreshesAfterInterval(t *testing.T) {
	var clock time.Time
	value := AccentOrange
	src := &darwinSource{
		accentInterval: 10 * time.Second,
		now:            func() time.Time { return clock },
		readAccentFn:   func() Accent { return value },
	}

	if a, _ := src.Read(); a.Accent != AccentOrange {
		t.Fatalf("initial accent=%d; want AccentOrange", a.Accent)
	}
	value = AccentPurple
	clock = clock.Add(9 * time.Second)
	if a, _ := src.Read(); a.Accent != AccentOrange {
		t.Errorf("accent before interval=%d; want cached AccentOrange", a.Accent)
	}
	clock = clock.Add(2 * time.Second) // total 11 s ≥ 10 s
	if a, _ := src.Read(); a.Accent != AccentPurple {
		t.Errorf("accent after interval=%d; want refreshed AccentPurple", a.Accent)
	}
}
