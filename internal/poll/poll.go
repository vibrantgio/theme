package poll

import (
	"time"

	"github.com/reactivego/rx"
)

// The seed, the state before the first read completes, must be distinguishable
// from every real value, T's zero value included.
type slot[T any] struct {
	ok bool
	v  T
}

// A plain Ticker and Map observable starts a ticker per subscription, so n
// subscribers would poll the OS n times per interval, and on macOS every poll is
// a fork and exec of defaults. A late subscriber first observes the latest value,
// and subscribers see nothing until the first read lands.
func Shared[T comparable](read func() T, interval time.Duration) rx.Observable[T] {
	ticks := rx.Map(rx.Ticker(0, interval), func(time.Time) slot[T] {
		return slot[T]{ok: true, v: read()}
	})
	shared := ticks.Behavior(slot[T]{}).RefCount()
	return rx.Map(
		shared.Filter(func(s slot[T]) bool { return s.ok }),
		func(s slot[T]) T { return s.v },
	).DistinctUntilChanged(rx.Equal[T]())
}
