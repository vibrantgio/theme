package system_test

// A stream that ran a poll loop per subscription would show the read counts
// diverging (4 reads for one subscriber against 222 for three, measured). The
// next value is released only after every subscriber reported the previous one,
// so conflation cannot skip an emission that a subscriber is still owed.

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/theme/a11y"
	"github.com/vibrantgio/theme/system"
)

// reads counts completed reads: the values that the poll loop consumed.
type gatedSource struct {
	vals  chan system.Appearance
	reads atomic.Int32
}

func newGatedSource() *gatedSource {
	return &gatedSource{vals: make(chan system.Appearance)}
}

func (g *gatedSource) Read() (system.Appearance, error) {
	v := <-g.vals
	g.reads.Add(1)
	return v, nil
}

type gatedA11ySource struct {
	vals  chan a11y.A11yPrefs
	reads atomic.Int32
}

func newGatedA11ySource() *gatedA11ySource {
	return &gatedA11ySource{vals: make(chan a11y.A11yPrefs)}
}

func (g *gatedA11ySource) Read() (a11y.A11yPrefs, error) {
	v := <-g.vals
	g.reads.Add(1)
	return v, nil
}

func subscribeCounting[T any](t *testing.T, obs rx.Observable[T], n int) (<-chan struct{}, []rx.Subscription) {
	t.Helper()
	emitted := make(chan struct{}, 64)
	subs := make([]rx.Subscription, 0, n)
	for i := 0; i < n; i++ {
		sub := obs.Subscribe(rx.GoroutineContext(), func(_ T, _ error, done bool) {
			if !done {
				emitted <- struct{}{}
			}
		})
		subs = append(subs, sub)
	}
	return emitted, subs
}

func awaitEmissions(t *testing.T, emitted <-chan struct{}, n int, what string) {
	t.Helper()
	for i := 0; i < n; i++ {
		select {
		case <-emitted:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: got %d of %d expected emissions before timeout "+
				"(a cold, per-subscriber poll loop starves subscribers of a gated source)", what, i, n)
		}
	}
}

func feed[T any](t *testing.T, ch chan<- T, v T, what string) {
	t.Helper()
	select {
	case ch <- v:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: no poll loop consumed the value within the timeout", what)
	}
}

func appearanceReadsAt(t *testing.T, n int) int32 {
	t.Helper()
	src := newGatedSource()
	obs := system.FromSource(src, time.Millisecond)

	emitted, subs := subscribeCounting(t, obs, n)
	defer func() {
		for _, s := range subs {
			s.Unsubscribe()
		}
	}()

	feed(t, src.vals, system.Appearance{Dark: false}, "light value")
	awaitEmissions(t, emitted, n, "light emissions")
	feed(t, src.vals, system.Appearance{Dark: true}, "dark value")
	awaitEmissions(t, emitted, n, "dark emissions")

	return src.reads.Load()
}

func TestFromSourceSharesOnePollLoop(t *testing.T) {
	one := appearanceReadsAt(t, 1)
	three := appearanceReadsAt(t, 3)
	if one != three {
		t.Fatalf("source reads: %d at one subscriber, %d at three — subscribers are not sharing one poll loop", one, three)
	}
	if one != 2 {
		t.Errorf("source reads at one subscriber = %d, want exactly 2 (one per fed value)", one)
	}
}

func a11yReadsAt(t *testing.T, n int) int32 {
	t.Helper()
	src := newGatedA11ySource()
	obs := a11y.FromSource(src, time.Millisecond)

	emitted, subs := subscribeCounting(t, obs, n)
	defer func() {
		for _, s := range subs {
			s.Unsubscribe()
		}
	}()

	feed(t, src.vals, a11y.A11yPrefs{}, "all-off prefs")
	awaitEmissions(t, emitted, n, "all-off emissions")
	feed(t, src.vals, a11y.A11yPrefs{ReduceMotion: true}, "reduce-motion prefs")
	awaitEmissions(t, emitted, n, "reduce-motion emissions")

	return src.reads.Load()
}

func TestA11yFromSourceSharesOnePollLoop(t *testing.T) {
	one := a11yReadsAt(t, 1)
	three := a11yReadsAt(t, 3)
	if one != three {
		t.Fatalf("a11y source reads: %d at one subscriber, %d at three — subscribers are not sharing one poll loop", one, three)
	}
	if one != 2 {
		t.Errorf("a11y source reads at one subscriber = %d, want exactly 2 (one per fed value)", one)
	}
}

func themeReadsAt(t *testing.T, n int) (appearance, prefs int32) {
	t.Helper()
	appSrc := newGatedSource()
	a11ySrc := newGatedA11ySource()
	obs := system.FromSourceTheme(appSrc, time.Millisecond, system.WithA11ySource(a11ySrc))

	emitted, subs := subscribeCounting(t, obs, n)
	defer func() {
		for _, s := range subs {
			s.Unsubscribe()
		}
	}()

	// CombineLatest2 emits once both halves have a value.
	feed(t, appSrc.vals, system.Appearance{Dark: false}, "light value")
	feed(t, a11ySrc.vals, a11y.A11yPrefs{}, "all-off prefs")
	awaitEmissions(t, emitted, n, "light theme emissions")
	feed(t, appSrc.vals, system.Appearance{Dark: true}, "dark value")
	awaitEmissions(t, emitted, n, "dark theme emissions")

	return appSrc.reads.Load(), a11ySrc.reads.Load()
}

func TestFromSourceThemeSharesOnePollLoopPerSource(t *testing.T) {
	app1, prefs1 := themeReadsAt(t, 1)
	app3, prefs3 := themeReadsAt(t, 3)
	if app1 != app3 {
		t.Fatalf("appearance reads: %d at one subscriber, %d at three — theme subscribers are not sharing one appearance poll loop", app1, app3)
	}
	if prefs1 != prefs3 {
		t.Fatalf("a11y reads: %d at one subscriber, %d at three — theme subscribers are not sharing one a11y poll loop", prefs1, prefs3)
	}
	if app1 != 2 {
		t.Errorf("appearance reads at one subscriber = %d, want exactly 2 (one per fed value)", app1)
	}
	if prefs1 != 1 {
		t.Errorf("a11y reads at one subscriber = %d, want exactly 1 (one fed value)", prefs1)
	}
}

func TestFromSourceLateSubscriberReplaysLatest(t *testing.T) {
	src := newGatedSource()
	obs := system.FromSource(src, time.Hour) // one read, then nothing for an hour

	emitted, subs := subscribeCounting(t, obs, 1)
	defer func() {
		for _, s := range subs {
			s.Unsubscribe()
		}
	}()

	want := system.Appearance{Dark: true}
	feed(t, src.vals, want, "dark value")
	awaitEmissions(t, emitted, 1, "first subscriber's emission")

	late := make(chan system.Appearance, 1)
	lateSub := obs.Subscribe(rx.GoroutineContext(), func(a system.Appearance, _ error, done bool) {
		if !done {
			select {
			case late <- a:
			default:
			}
		}
	})
	defer lateSub.Unsubscribe()

	select {
	case got := <-late:
		if got != want {
			t.Fatalf("late subscriber replayed %+v, want %+v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("late subscriber received nothing: the shared stream must replay the latest value immediately")
	}
	if got := src.reads.Load(); got != 1 {
		t.Errorf("late subscriber cost %d extra reads, want 0 (reads = %d, want 1)", got-1, got)
	}
}
