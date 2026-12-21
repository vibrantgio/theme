package preferences_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/theme/a11y"
	"github.com/vibrantgio/theme/preferences"
)

func collect[T any](obs rx.Observable[T]) ([]T, error) {
	var out []T
	err := obs.Subscribe(context.Background(), func(v T, _ error, done bool) {
		if !done {
			out = append(out, v)
		}
	}).Wait()
	return out, err
}

// The two LoadFrom calls share no in-memory state: only the bytes on disk cross
// the simulated restart.
func TestPreferencesSurviveRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")

	first, err := preferences.LoadFrom(path)
	if err != nil {
		t.Fatalf("first load: %v", err)
	}
	if first != preferences.Default {
		t.Fatalf("first load: got %+v, want Default %+v", first, preferences.Default)
	}

	saved := preferences.Preferences{
		Theme: "dark",
		A11y: a11y.A11yPrefs{
			ReduceMotion:     true,
			HighContrast:     true,
			IncreaseTextSize: true,
		},
	}
	if err := preferences.SaveTo(path, saved); err != nil {
		t.Fatalf("save: %v", err)
	}

	second, err := preferences.LoadFrom(path)
	if err != nil {
		t.Fatalf("second load: %v", err)
	}
	if second != saved {
		t.Errorf("post-restart load: got %+v, want %+v", second, saved)
	}
}

// The stream is live and never completes, so the launch value is the first
// emission, Take(1), rather than the whole stream.
func TestPreferencesSurviveRestartViaObserve(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")

	saved := preferences.Preferences{
		Theme: "auto",
		A11y:  a11y.A11yPrefs{ReduceMotion: true},
	}
	if err := preferences.SaveTo(path, saved); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := collect(preferences.ObserveFrom(path).Take(1))
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 emission on launch, got %d", len(got))
	}
	if got[0] != saved {
		t.Errorf("launch emission: got %+v, want %+v", got[0], saved)
	}
}

func TestObserveEmitsOnSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")

	emissions := make(chan preferences.Preferences, 8)
	sub := preferences.ObserveFrom(path).Subscribe(rx.GoroutineContext(),
		func(p preferences.Preferences, _ error, done bool) {
			if !done {
				emissions <- p
			}
		})
	defer sub.Unsubscribe()

	await := func(what string) preferences.Preferences {
		t.Helper()
		select {
		case p := <-emissions:
			return p
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for %s", what)
			panic("unreachable")
		}
	}

	if got := await("the launch emission"); got != preferences.Default {
		t.Fatalf("launch emission: got %+v, want Default %+v", got, preferences.Default)
	}

	first := preferences.Preferences{Theme: "dark"}
	if err := preferences.SaveTo(path, first); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if got := await("the first save"); got != first {
		t.Fatalf("after first save: got %+v, want %+v", got, first)
	}

	second := preferences.Preferences{Theme: "auto", A11y: a11y.A11yPrefs{HighContrast: true}}
	if err := preferences.SaveTo(path, second); err != nil {
		t.Fatalf("second save: %v", err)
	}
	if got := await("the second save"); got != second {
		t.Fatalf("after second save: got %+v, want %+v", got, second)
	}
}

func TestObserveSharesSavesAcrossSubscriptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")

	firstEmissions := make(chan preferences.Preferences, 8)
	first := preferences.ObserveFrom(path).Subscribe(rx.GoroutineContext(),
		func(p preferences.Preferences, _ error, done bool) {
			if !done {
				firstEmissions <- p
			}
		})
	defer first.Unsubscribe()

	await := func(ch chan preferences.Preferences, what string) preferences.Preferences {
		t.Helper()
		select {
		case p := <-ch:
			return p
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for %s", what)
			panic("unreachable")
		}
	}

	if got := await(firstEmissions, "subscriber 1's launch emission"); got != preferences.Default {
		t.Fatalf("subscriber 1 launch: got %+v, want Default", got)
	}

	saved := preferences.Preferences{Theme: "dark"}
	if err := preferences.SaveTo(path, saved); err != nil {
		t.Fatalf("save: %v", err)
	}
	if got := await(firstEmissions, "subscriber 1's save emission"); got != saved {
		t.Fatalf("subscriber 1 after save: got %+v, want %+v", got, saved)
	}

	got, err := collect(preferences.ObserveFrom(path).Take(1))
	if err != nil {
		t.Fatalf("late observe: %v", err)
	}
	if len(got) != 1 || got[0] != saved {
		t.Fatalf("late subscriber: got %+v, want [%+v]", got, saved)
	}
}

func TestLoadMissingFileReturnsDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist.json")

	got, err := preferences.LoadFrom(path)
	if err != nil {
		t.Fatalf("missing file should not error, got %v", err)
	}
	if got != preferences.Default {
		t.Errorf("missing file: got %+v, want Default %+v", got, preferences.Default)
	}
}

func TestSaveCreatesIntermediateDirs(t *testing.T) {
	// The config directory often does not exist on first launch, so Save must
	// create it.
	path := filepath.Join(t.TempDir(), "fresh", "nested", "preferences.json")

	if err := preferences.SaveTo(path, preferences.Preferences{Theme: "light"}); err != nil {
		t.Fatalf("save into fresh dir: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected file to exist at %s: %v", path, err)
	}
}

func TestPathUsesOSConfigDir(t *testing.T) {
	got, err := preferences.Path("vibrantgio-test")
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	want, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir: %v", err)
	}
	rel, err := filepath.Rel(want, got)
	if err != nil || rel == "" || rel[:2] == ".." {
		t.Errorf("Path %q is not under UserConfigDir %q", got, want)
	}
	if filepath.Base(got) != "preferences.json" {
		t.Errorf("Path basename: got %q, want preferences.json", filepath.Base(got))
	}
}

func TestSaveOverwrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")

	if err := preferences.SaveTo(path, preferences.Preferences{Theme: "light"}); err != nil {
		t.Fatalf("first save: %v", err)
	}
	want := preferences.Preferences{Theme: "dark", A11y: a11y.A11yPrefs{HighContrast: true}}
	if err := preferences.SaveTo(path, want); err != nil {
		t.Fatalf("second save: %v", err)
	}
	got, err := preferences.LoadFrom(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The stream registry is process-global and never pruned, so a window that
// opens and closes again observes one path over and over. Under a bare
// rx.Subject the 33rd Observe on one path failed with "out of subject
// subscriptions", and each departure left a frozen cursor that would pin SaveTo.
func TestObserveSurvivesShellChurn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")

	// rx.GoroutineContext, because that is what an application subscribes on
	// and it is the scheduler the defect needs: a trampoline runs the
	// departing receiver to completion, which parks its cursor and hides the
	// leak, while a concurrent one is cancelled before it can.
	for i := range 100 {
		want := preferences.Preferences{Theme: string(rune('a' + i%26))}
		if err := preferences.SaveTo(path, want); err != nil {
			t.Fatalf("shell %d: save: %v", i, err)
		}

		values := make(chan preferences.Preferences, 4)
		errs := make(chan error, 1)
		sub := preferences.ObserveFrom(path).Subscribe(rx.GoroutineContext(),
			func(p preferences.Preferences, err error, done bool) {
				switch {
				case err != nil:
					select {
					case errs <- err:
					default:
					}
				case !done:
					select {
					case values <- p:
					default:
					}
				}
			})
		select {
		case got := <-values:
			if got != want {
				t.Fatalf("shell %d: got %+v, want %+v", i, got, want)
			}
		case err := <-errs:
			t.Fatalf("shell %d: observe failed: %v", i, err)
		case <-time.After(5 * time.Second):
			t.Fatalf("shell %d: no emission", i)
		}
		sub.Unsubscribe()
	}
}

// If a stalled observer pinned the ring buffer's window, SaveTo would block
// forever after bufCap more values, on the goroutine that called Save, which in
// an application lays out the frame.
func TestSaveIsNotBlockedByAStalledObserver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")

	block := make(chan struct{})
	stalled := preferences.ObserveFrom(path).Subscribe(rx.GoroutineContext(),
		func(preferences.Preferences, error, bool) { <-block })
	defer func() { close(block); stalled.Unsubscribe() }()
	time.Sleep(50 * time.Millisecond)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 300 {
			if err := preferences.SaveTo(path, preferences.Preferences{Theme: string(rune('a' + i%26))}); err != nil {
				t.Errorf("save %d: %v", i, err)
				return
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("SaveTo blocked behind an observer that stopped draining")
	}
}
