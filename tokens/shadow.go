package tokens

import "image/color"

// The peak coverage is at the edge of the rectangle the ramp is spread from,
// and the rectangle sits below the shape. The three are read off one capture
// together and are used together: a coverage fitted at one reach is not the
// same coverage at another. Reach and Offset are in dp, and the zero value
// draws nothing.
type DropShadow struct {
	// The coverage at the sunk rectangle's own edge. It is a coverage and not
	// a fill: what it lands as is this alpha over whatever the shadow falls
	// on.
	Peak color.NRGBA
	// How far the ramp carries past the rectangle, in dp, falling linearly
	// from Peak to nothing.
	Reach float32
	// How far below the shape that rectangle sits, in dp. Zero centres the
	// shadow on the shape; a positive value makes a shadow heavier under a
	// thing than over it; a negative value raises the rectangle above the
	// shape.
	Offset float32
}

func (s DropShadow) WithPeak(c color.NRGBA) DropShadow {
	s.Peak = c
	return s
}

// The number of pixels of distance a [ShadowCurve] holds.
const ShadowCurveLen = 12

// The platform draws some shadows along a curve that no linear ramp lands,
// and one that differs per scheme. Alpha[d] is black at the coverage the
// shadow has d pixels out from that rectangle's own edge pixel, which is
// index 0; entries past the shadow's end are zero. Offset is how far below
// the shape the rectangle sits, in dp, and the zero value draws nothing.
type ShadowCurve struct {
	Alpha  [ShadowCurveLen]color.NRGBA
	Offset float32
}

func (s ShadowCurve) Reach() int {
	for d := len(s.Alpha) - 1; d >= 0; d-- {
		if s.Alpha[d].A != 0 {
			return d + 1
		}
	}
	return 0
}

// The result is out of 255. dx counts from the rectangle's side edge and dy
// from its top or bottom edge, as Alpha counts.
func (s ShadowCurve) CornerAlpha(dx, dy int) float64 {
	if dx < 0 || dy < 0 || dx >= len(s.Alpha) || dy >= len(s.Alpha) || s.Alpha[0].A == 0 {
		return 0
	}
	return float64(s.Alpha[dx].A) * float64(s.Alpha[dy].A) / (2 * float64(s.Alpha[0].A))
}
