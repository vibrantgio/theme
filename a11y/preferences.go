package a11y

import (
	"time"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/theme/internal/poll"
)

// All fields are comparable: DistinctUntilChanged relies on struct equality,
// so do not add slice or map fields.
type A11yPrefs struct {
	ReduceMotion     bool
	HighContrast     bool
	IncreaseTextSize bool
}

type Source interface {
	Read() (A11yPrefs, error)
}

// The first read is immediate, with no initial delay. Each call builds its own
// poll loop: sharing is per returned value, not per Source, so subscribe once
// and share the observable downstream.
func FromSource(src Source, interval time.Duration) rx.Observable[A11yPrefs] {
	return poll.Shared(func() A11yPrefs {
		prefs, _ := src.Read()
		return prefs
	}, interval)
}

// Use an interval of at least 1s: the platform caches these properties and
// typically does not reflect a toggle for several hundred ms.
func Live(interval time.Duration) rx.Observable[A11yPrefs] {
	return FromSource(defaultSource(), interval)
}
