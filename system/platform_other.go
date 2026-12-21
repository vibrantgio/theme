//go:build !darwin

package system

import "github.com/vibrantgio/theme/tokens"

// Where the platform reports no colour to derive from, the recorded rows stand,
// which is the platform's own blue. This set is the platform's answer, not the
// application's brand, so WithThemeColor does not reach it; the bridge applies a
// pinned theme colour to the set this returns.
func platformColors(a Appearance) tokens.PlatformColors {
	p := tokens.PlatformLight
	if a.Dark {
		p = tokens.PlatformDark
	}
	if accent, ok := PlatformColor(a); ok {
		p = p.WithAccent(accent)
	}
	return p
}

// Off macOS, platformColors already rebuilds every accent row for the colour the
// desktop reports.
func followLiveAccent(p tokens.PlatformColors, _ bool) tokens.PlatformColors { return p }
