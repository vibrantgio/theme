package color

import (
	stdcolor "image/color"
	"math"
)

// In [0,1]. Alpha is ignored: NRGBA is non-premultiplied. A luminance and not
// a contrast measure: whether a reader can resolve one colour laid on another
// is [APCA]'s question alone.
//
// The threshold V ≤ 0.03928 differs from the 0.04045 of the standard sRGB EOTF
// ([LinearFromSRGB]); for 8-bit channels the two never straddle a
// representable value, so the results are identical. The coefficients are the
// four-significant-digit row.
func RelativeLuminance(c stdcolor.NRGBA) float64 {
	lin := func(V8 uint8) float64 {
		V := float64(V8) / 255.0
		if V <= 0.03928 {
			return V / 12.92
		}
		return math.Pow((V+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}
