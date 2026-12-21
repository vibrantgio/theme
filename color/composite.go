package color

import (
	stdcolor "image/color"
	"math"
	"sync"
)

// Encoded sRGB is where the platform composites an alpha colour, MEASURED off
// the Save panel captures of the macOS reference: labelColor, black at 0.85,
// lands on #242424 over a push button's #ececec fill, its white lands on
// #e0e1e2 over the dark button's #333a3f, and secondaryLabelColor's white
// lands on #9c9fa1 over the dark sheet's #232a2f. Every channel of every one
// is reproduced by this blend and by no other.
//
// Gio's rasterizer mixes a translucent fill in linear light instead, which
// puts that same label on #6c6c6c over white where the platform puts #272727.
// So a caller flattens the platform's alpha here and hands the rasterizer an
// opaque fill.
//
// dst's alpha is ignored and the result is opaque, so [APCA] can take it.
// Coverage 0 returns dst and coverage 255 returns src, both exactly.
func Flatten(src, dst stdcolor.NRGBA) stdcolor.NRGBA {
	a := float64(src.A) / 255
	mix := func(s, d uint8) uint8 {
		return uint8(math.Round(a*float64(s) + (1-a)*float64(d)))
	}
	return stdcolor.NRGBA{
		R: mix(src.R, dst.R),
		G: mix(src.G, dst.G),
		B: mix(src.B, dst.B),
		A: 0xff,
	}
}

// Gio renders into an sRGB render target, so the hardware decodes the surface
// byte, mixes in linear light, and encodes the result again; the platform
// mixes the byte itself. No single coverage maps one blend onto the other for
// every surface, so this is the coverage whose worst miss across all 256
// surface bytes is least, smallest sum of squares among those that tie.
//
// The miss, measured against [Flatten] on every surface byte: one 255th at and
// below 0x13, the floating shadow's peak, two to 0x26, three at the scrim's
// 0x33, and seven at 0xcc. An overlay that can read the pixels beneath it
// flattens them per pixel instead.
//
// Coverage 0 and coverage 255 return themselves.
func LinearCoverage(a uint8) uint8 {
	linearCoverage.once.Do(func() {
		for d := range linearCoverage.surface {
			linearCoverage.surface[d] = linearFromSRGB(float64(d) / 255)
		}
	})
	linearCoverage.mu.Lock()
	defer linearCoverage.mu.Unlock()
	if c, ok := linearCoverage.fitted[a]; ok {
		return c
	}
	c := fitCoverage(a)
	linearCoverage.fitted[a] = c
	return c
}

var linearCoverage = struct {
	once    sync.Once
	surface [256]float64
	mu      sync.Mutex
	fitted  map[uint8]uint8
}{fitted: map[uint8]uint8{}}

// Only coverages at or above a: a linear blend always needs at least as much
// coverage as an encoded one to reach the same place.
func fitCoverage(a uint8) uint8 {
	if a == 0 || a == 0xff {
		return a
	}
	want := [256]uint8{}
	for d := range want {
		want[d] = uint8(math.Round((1 - float64(a)/255) * float64(d)))
	}
	best, bestWorst, bestSquares := a, math.MaxInt, math.MaxInt
	for c := int(a); c <= 0xff; c++ {
		keep := 1 - float64(c)/255
		worst, squares := 0, 0
		for d := range want {
			got := int(math.Round(sRGBFromLinear(keep*linearCoverage.surface[d]) * 255))
			e := got - int(want[d])
			if e < 0 {
				e = -e
			}
			if e > worst {
				worst = e
			}
			squares += e * e
		}
		if worst < bestWorst || (worst == bestWorst && squares < bestSquares) {
			best, bestWorst, bestSquares = uint8(c), worst, squares
		}
	}
	return best
}

// The curve the hardware applies either side of a blend in linear light,
// written out because the fit has to predict what that blend lands.
func linearFromSRGB(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func sRGBFromLinear(c float64) float64 {
	if c <= 0.0031308 {
		return c * 12.92
	}
	return 1.055*math.Pow(c, 1/2.4) - 0.055
}

// coverage is a fraction of 255: 255 returns c unchanged and 0 returns it at
// no coverage. A colour that already carries a coverage comes back at that
// coverage scaled down. The rounding is the half-up rounding of [Flatten], so
// the two compose without a second rounding rule; [Flatten] then lands the
// result on the surface the control stands on.
func Fade(c stdcolor.NRGBA, coverage uint8) stdcolor.NRGBA {
	c.A = uint8(math.Round(float64(c.A) * float64(coverage) / 255))
	return c
}
