package system_test

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/theme/system"
)

// The test changes the user's real NSGlobalDomain: `defaults write -g
// AppleInterfaceStyle Dark` cannot be aimed at a sandboxed domain. t.Cleanup
// restores the prior setting, also on failure.
func TestDarkModeFlipEmitsWithinOneSecond(t *testing.T) {
	if _, err := exec.LookPath("defaults"); err != nil {
		t.Skipf("defaults binary unavailable: %v", err)
	}

	restore := captureAppleInterfaceStyle(t)
	t.Cleanup(restore)

	if err := setAppleInterfaceStyleLight(); err != nil {
		t.Fatalf("setup: clear AppleInterfaceStyle: %v", err)
	}

	// Emissions land within about 100–200 ms of cfprefsd updating, well under the
	// 1 s budget.
	const pollInterval = 100 * time.Millisecond
	obs := system.Live(pollInterval)

	emissions := make(chan system.Appearance, 16)
	sub := obs.Subscribe(rx.GoroutineContext(), func(a system.Appearance, _ error, done bool) {
		if !done {
			select {
			case emissions <- a:
			default:
				// The channel buffer is large; dropping here would mask a runaway emitter.
				panic("emissions buffer overflow — Live emitting faster than test consumes")
			}
		}
	})
	t.Cleanup(sub.Unsubscribe)

	select {
	case got := <-emissions:
		if got.Dark {
			t.Fatalf("initial emission unexpectedly Dark: %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("never received initial Light emission from Live()")
	}

	flipStart := time.Now()
	if err := setAppleInterfaceStyleDark(); err != nil {
		t.Fatalf("defaults write Dark: %v", err)
	}
	deadline := flipStart.Add(time.Second)

	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			t.Fatalf("no Dark emission within 1 s of `defaults write`")
		}
		select {
		case got := <-emissions:
			if got.Dark {
				t.Logf("Dark emission %v after defaults write", time.Since(flipStart))
				return
			}
			// A residual Light emission can arrive if the poll fired before cfprefsd
			// settled.
		case <-time.After(remaining):
			t.Fatalf("no Dark emission within 1 s of `defaults write`")
		}
	}
}

func captureAppleInterfaceStyle(t *testing.T) func() {
	t.Helper()
	out, err := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return func() { _ = setAppleInterfaceStyleLight() }
		}
		t.Fatalf("capture state: %v", err)
		return func() {}
	}
	prev := strings.TrimSpace(string(out))
	return func() {
		// If the restore fails, the user can toggle the setting again in System
		// Settings; the test still logs, so the report stays honest.
		if err := exec.Command("defaults", "write", "-g", "AppleInterfaceStyle", prev).Run(); err != nil {
			t.Logf("warning: failed to restore AppleInterfaceStyle=%s: %v", prev, err)
		}
	}
}

func setAppleInterfaceStyleLight() error {
	// `defaults delete` returns nonzero if the key is already absent, which is the
	// post-condition the test wants.
	cmd := exec.Command("defaults", "delete", "-g", "AppleInterfaceStyle")
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil
		}
		return err
	}
	return nil
}

func setAppleInterfaceStyleDark() error {
	return exec.Command("defaults", "write", "-g", "AppleInterfaceStyle", "Dark").Run()
}
