package system

import (
	"image/color"
	"time"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/theme/a11y"
	"github.com/vibrantgio/theme/internal/poll"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

// All fields are comparable so that the value can be used with
// rx.DistinctUntilChanged.
type Appearance struct {
	Dark bool

	// The zero value, AccentDefault, means no accent override, so the zero
	// Appearance keeps the platform's own accent. A platform without an enum-shaped
	// accent reports the zero value.
	Accent Accent

	// For a platform whose accent is an arbitrary colour rather than a named choice.
	// It is meaningful only when AccentColorSet is true; then it takes precedence
	// over Accent, and an explicit WithThemeColor still beats both.
	AccentColor color.NRGBA

	// A separate flag rather than a sentinel colour keeps every colour, black
	// included, representable, and keeps Appearance comparable.
	AccentColorSet bool
}

type Source interface {
	Read() (Appearance, error)
}

// Each FromSource call builds its own poll loop: sharing is per returned value,
// not per Source. Read errors fold into the zero Appearance; the stream never
// errors.
func FromSource(src Source, interval time.Duration) rx.Observable[Appearance] {
	return poll.Shared(func() Appearance {
		a, _ := src.Read()
		return a
	}, interval)
}

// Recommended interval: 100–250 ms. One second between an external `defaults
// write` and the emission is the outer budget. Build the stream once and hand
// the same value around: each call runs its own poll loop.
func Live(interval time.Duration) rx.Observable[Appearance] {
	return FromSource(defaultSource(), interval)
}

// An option changes only which values are emitted, never when, so OS dark-mode
// tracking keeps working with a chosen theme colour.
type Option func(*config)

type config struct {
	// With nothing pinned, the platform's own accent stands.
	themeColor color.NRGBA
	pinned     bool

	typ tokens.Typography

	// nil means the default of the constructor: the live OS source for LiveTheme, a
	// constant all-off source for FromSourceTheme.
	a11ySrc a11y.Source
}

// When several theme-colour options or several WithTypography options are
// given, the last one of each wins.
func newConfig(opts []Option) *config {
	c := &config{typ: tokens.EmojiTypography()}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *config) a11yStream(interval time.Duration, fallback rx.Observable[a11y.A11yPrefs]) rx.Observable[a11y.A11yPrefs] {
	if c.a11ySrc != nil {
		return a11y.FromSource(c.a11ySrc, interval)
	}
	return fallback
}

// It beats the accent the OS reports: the application chose its colour. Nothing
// else in the set moves: the accent is the one thing the platform derives from a
// colour of the user's choosing.
func WithThemeColor(c color.NRGBA) Option {
	return func(cfg *config) {
		cfg.themeColor, cfg.pinned = c, true
	}
}

// LiveTheme defaults to the OS, a11y.Live. FromSourceTheme defaults to a
// constant all-off source, so a test that stubs the appearance is hermetic.
func WithA11ySource(src a11y.Source) Option {
	return func(c *config) {
		c.a11ySrc = src
	}
}

// The default is tokens.EmojiTypography(). The value replaces the default, emoji
// fallback included: a caller that names a code face still applies WithEmoji.
// Goldens and DeterministicShaper stay on DefaultTypography.
func WithTypography(t tokens.Typography) Option {
	return func(c *config) {
		c.typ = t
	}
}

// An explicit WithThemeColor beats the OS accent: the application chose its
// colour. Build the stream once and hand the same value around: each call runs
// its own poll loops.
func LiveTheme(interval time.Duration, opts ...Option) rx.Observable[theme.Theme] {
	c := newConfig(opts)
	prefs := c.a11yStream(interval, a11y.Live(interval))
	return rx.Map(rx.CombineLatest2(Live(interval), prefs), c.theme)
}

// Unlike LiveTheme it does not read the OS accessibility preferences by default,
// so a test's emissions cannot depend on the machine it runs on; pass
// WithA11ySource to drive them.
func FromSourceTheme(src Source, interval time.Duration, opts ...Option) rx.Observable[theme.Theme] {
	c := newConfig(opts)
	prefs := c.a11yStream(interval, rx.Of(a11y.A11yPrefs{}))
	return rx.Map(rx.CombineLatest2(FromSource(src, interval), prefs), c.theme)
}

// There is no high-contrast branch: on macOS the live reader asks AppKit for
// every name while "Increase Contrast" is on and gets the values the platform
// paints under it.
func (c *config) theme(v rx.Tuple2[Appearance, a11y.A11yPrefs]) theme.Theme {
	a, prefs := v.First, v.Second
	platform := platformColors(a)
	if c.pinned {
		platform = platform.WithAccent(c.themeColor)
	} else {
		platform = followLiveAccent(platform, a.Dark)
	}
	motion := tokens.Motion
	if prefs.ReduceMotion {
		motion = motion.Reduced()
	}
	return theme.Theme{
		Platform:   rx.Of(platform),
		Typography: rx.Of(c.typ),
		Density:    rx.Of(tokens.Comfortable),
		Motion:     rx.Of(motion),
		Spacing:    rx.Of(tokens.Spacing),
		Radius:     rx.Of(tokens.Radius),
	}
}

// The result is false where there is nothing to derive from. It is exported so
// that an application can offer that colour as a choice: Appearance.Accent alone
// answers wrongly on Multicolour, the setting most Macs are on.
func PlatformColor(a Appearance) (c color.NRGBA, ok bool) {
	if a.AccentColorSet {
		return a.AccentColor, true
	}
	if c, ok := a.Accent.Color(); ok {
		return c, true
	}
	return platformColor()
}
