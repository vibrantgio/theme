package theme

import (
	"github.com/reactivego/rx"
	"github.com/vibrantgio/theme/tokens"
)

// A Theme assembled field by field must have every field set: a missing one
// is a nil observable, not a default.
type Theme struct {
	Platform rx.Observable[tokens.PlatformColors]

	Typography rx.Observable[tokens.Typography]
	Density    rx.Observable[tokens.Density]
	Motion     rx.Observable[tokens.MotionScale]
	Spacing    rx.Observable[tokens.SpacingScale]
	Radius     rx.Observable[tokens.RadiusScale]
}

func Default() Theme {
	return Theme{
		Platform:   rx.Of(tokens.PlatformLight),
		Typography: rx.Of(tokens.DefaultTypography),
		Density:    rx.Of(tokens.Comfortable),
		Motion:     rx.Of(tokens.Motion),
		Spacing:    rx.Of(tokens.Spacing),
		Radius:     rx.Of(tokens.Radius),
	}
}
