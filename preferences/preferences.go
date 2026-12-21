package preferences

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/mvu/stream"
	"github.com/vibrantgio/theme/a11y"
)

// All fields are comparable so that the value can be used with
// rx.DistinctUntilChanged. The empty Theme means unset, the first-launch state.
// The application interprets the Theme name and the A11y overrides; this module
// applies neither.
type Preferences struct {
	Theme string         `json:"theme"`
	A11y  a11y.A11yPrefs `json:"a11y"`
}

var Default = Preferences{}

// It does not create the file or any parent directory. The path is under
// os.UserConfigDir, not Gio's app.DataDir: preferences are config rather than
// data, and the module stays free of a Gio dependency.
func Path(appName string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, appName, "preferences.json"), nil
}

// A missing file is not an error: it returns Default and nil, so first launch
// takes the same code path as every later one. An unreadable file and a fresh
// install differ only in the error, never in the value.
func LoadFrom(path string) (Preferences, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Default, nil
	}
	if err != nil {
		return Default, err
	}
	var p Preferences
	if err := json.Unmarshal(data, &p); err != nil {
		return Default, err
	}
	return p, nil
}

// It creates intermediate directories and notifies every live Observe
// subscription on the same path in this process. Nothing is notified when the
// write fails.
func SaveTo(path string, p Preferences) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	notify(path, p)
	return nil
}

func Load(appName string) (Preferences, error) {
	path, err := Path(appName)
	if err != nil {
		return Default, err
	}
	return LoadFrom(path)
}

func Save(appName string, p Preferences) error {
	path, err := Path(appName)
	if err != nil {
		return err
	}
	return SaveTo(path, p)
}

// The stream never completes: unsubscribe, or Take, when done. It does not
// watch the file: a write from another process or by hand is not observed. A
// subscriber that falls behind converges on the newest value rather than
// replaying every save, so it is not the mechanism for anything whose every
// emission matters.
func Observe(appName string) rx.Observable[Preferences] {
	return rx.Defer(func() rx.Observable[Preferences] {
		path, err := Path(appName)
		if err != nil {
			return rx.Throw[Preferences](err)
		}
		return observePath(path)
	})
}

// It keeps Observe's contract.
func ObserveFrom(path string) rx.Observable[Preferences] {
	return rx.Defer(func() rx.Observable[Preferences] {
		return observePath(path)
	})
}

// It is never pruned, so the stream underneath has to be one that costs nothing
// while nobody is watching.
var streams struct {
	sync.Mutex
	byPath map[string]pathStream
}

type pathStream struct {
	send rx.Observer[Preferences]
	obs  rx.Observable[Preferences]
}

// The key is the cleaned path, so the Save and Observe spellings of one file
// meet the same stream.
func streamFor(path string) (pathStream, error) {
	key := filepath.Clean(path)
	streams.Lock()
	defer streams.Unlock()
	if s, ok := streams.byPath[key]; ok {
		return s, nil
	}
	p, err := LoadFrom(path)
	if err != nil {
		return pathStream{}, err
	}
	// Never a bare rx.Subject: this registry is process-global and never pruned, so
	// each window that opened and closed would permanently spend one of a Subject's
	// 32 subscription slots and leave a frozen cursor that eventually pins the
	// saver.
	send, obs := stream.Value(p)
	s := pathStream{send: send, obs: obs}
	if streams.byPath == nil {
		streams.byPath = make(map[string]pathStream)
	}
	streams.byPath[key] = s
	return s, nil
}

// With no observers there is nothing to do: the next streamFor reads the file
// fresh.
func notify(path string, p Preferences) {
	key := filepath.Clean(path)
	streams.Lock()
	s, ok := streams.byPath[key]
	streams.Unlock()
	if ok {
		s.send(p, nil, false)
	}
}

func observePath(path string) rx.Observable[Preferences] {
	s, err := streamFor(path)
	if err != nil {
		return rx.Throw[Preferences](err)
	}
	return s.obs.DistinctUntilChanged(rx.Equal[Preferences]())
}
