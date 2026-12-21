// APCA-W3 version 0.0.98G-4g, the formula of the reference implementation
// github.com/Myndex/apca-w3, with its standard constants, verbatim.
package color

import (
	stdcolor "image/color"
	"math"
)

// The constants as published in apca-w3. Names follow the reference
// implementation, so the two compare line for line.
const (
	// A plain 2.4-exponent power curve per channel, with no piecewise toe:
	// APCA models flare separately.
	apcaTRC = 2.4
	apcaRco = 0.2126729
	apcaGco = 0.7151522
	apcaBco = 0.0721750

	// Luminances below blkThrs are raised toward it, modelling screen flare
	// and the eye's response near black.
	apcaBlkThrs = 0.022
	apcaBlkClmp = 1.414

	apcaNormBG  = 0.56
	apcaNormTXT = 0.57
	apcaRevTXT  = 0.62
	apcaRevBG   = 0.65

	apcaScale    = 1.14
	apcaOffset   = 0.027
	apcaLoClip   = 0.1
	apcaDeltaMin = 0.0005
)

// Deliberately not [RelativeLuminance]: APCA specifies its own transfer curve
// and coefficients.
func apcaLuminance(c stdcolor.NRGBA) float64 {
	ch := func(v uint8) float64 {
		return math.Pow(float64(v)/255.0, apcaTRC)
	}
	return apcaRco*ch(c.R) + apcaGco*ch(c.G) + apcaBco*ch(c.B)
}

func apcaClamp(y float64) float64 {
	if y < apcaBlkThrs {
		return y + math.Pow(apcaBlkThrs-y, apcaBlkClmp)
	}
	return y
}

// Positive for dark text on a light background, negative for light text on a
// dark background. Alpha is ignored: NRGBA channels are non-premultiplied.
// Pairs too close to distinguish return 0.
//
// The sign is polarity and not strength, so compare a floor with [Magnitude].
// APCA's own published levels are Lc 75 for body text and Lc 45 for a mark
// that carries meaning without being text, each with a higher
// increased-contrast step.
func APCA(text, background stdcolor.NRGBA) float64 {
	ytxt := apcaClamp(apcaLuminance(text))
	ybg := apcaClamp(apcaLuminance(background))
	if math.Abs(ybg-ytxt) < apcaDeltaMin {
		return 0
	}
	var sapc float64
	if ybg > ytxt {
		sapc = (math.Pow(ybg, apcaNormBG) - math.Pow(ytxt, apcaNormTXT)) * apcaScale
		if sapc < apcaLoClip {
			return 0
		}
		return (sapc - apcaOffset) * 100
	}
	sapc = (math.Pow(ybg, apcaRevBG) - math.Pow(ytxt, apcaRevTXT)) * apcaScale
	if sapc > -apcaLoClip {
		return 0
	}
	return (sapc + apcaOffset) * 100
}

// A floor is compared against the magnitude: a pairing is legible by how far
// apart it reads, not by which of the two is the lighter.
func Magnitude(text, background stdcolor.NRGBA) float64 {
	return math.Abs(APCA(text, background))
}

// Candidates come in preference order, so the first of equals wins.
//
// Measuring both ends and keeping the better one, rather than taking one end
// while it clears a floor, puts white on a saturated mid-lightness blue, where
// a luminance-only measure ranks black above it.
//
// No candidates yields the zero NRGBA.
func BestOn(fill stdcolor.NRGBA, candidates ...stdcolor.NRGBA) stdcolor.NRGBA {
	var best stdcolor.NRGBA
	bestLc := -1.0
	for _, c := range candidates {
		if lc := Magnitude(c, fill); lc > bestLc {
			best, bestLc = c, lc
		}
	}
	return best
}
