package tokens

import "image/color"

// The edge is one pixel outside the surface's bounds, and the rim is inside
// them. Each value is a coverage and not a fill. The edge's coverage is read
// with the shadow under it taken out, so a caller draws the shadow first and
// the edge over it.
//
// The zero value draws nothing.
type Edge struct {
	Side   color.NRGBA
	Corner color.NRGBA
	// The outermost pixel first. The rim is square at the corners. A zero
	// entry draws nothing.
	Rim [2]color.NRGBA
}
