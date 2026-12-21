package system

import (
	"sync"
	"time"

	"github.com/vibrantgio/theme/tokens"
)

// This set is the platform's answer, not the application's brand, so
// WithThemeColor does not reach it; the bridge applies a pinned theme colour to
// the set this returns. Only Dark selects a side, so a stubbed Source still
// chooses which appearance is emitted.
func platformColors(a Appearance) tokens.PlatformColors {
	light, dark := livePlatform.sets()
	if a.Dark {
		return dark
	}
	return light
}

// The bridge calls it only when no theme colour is pinned.
func followLiveAccent(live tokens.PlatformColors, dark bool) tokens.PlatformColors {
	recorded := tokens.PlatformLight
	if dark {
		recorded = tokens.PlatformDark
	}
	rebuilt := recorded.WithAccent(live.ControlAccent)
	live.SidebarSelection = rebuilt.SidebarSelection
	live.SidebarSelectionUnemphasizedLabel = rebuilt.SidebarSelectionUnemphasizedLabel
	live.DefaultButtonFill = rebuilt.DefaultButtonFill
	live.AccentFill = rebuilt.AccentFill
	live.TextInsertionPoint = rebuilt.TextInsertionPoint
	return live
}

var livePlatform = &platformCache{
	interval: slowReadInterval,
	now:      time.Now,
	read:     liveSet,
}

// The two sets are re-read at most once per interval, the accent key's cadence:
// a change that a user makes by hand must arrive within a poll or two, and
// asking AppKit for eighty-odd colours on every emission would pay for a reading
// nothing changed.
type platformCache struct {
	interval time.Duration
	now      func() time.Time                      // injectable clock for tests
	read     func(dark bool) tokens.PlatformColors // injectable reader for tests

	mu          sync.Mutex
	light, dark tokens.PlatformColors
	readAt      time.Time
	haveRead    bool
}

// The first call always reads, so the first emission is accurate.
func (c *platformCache) sets() (light, dark tokens.PlatformColors) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if !c.haveRead || now.Sub(c.readAt) >= c.interval {
		c.light, c.dark = c.read(false), c.read(true)
		c.haveRead = true
		c.readAt = now
	}
	return c.light, c.dark
}
