// The OKLab and OKLCh transforms are the color package's: a second copy of the
// mathematics could drift from the one that palettes are derived with.
package imagecolor

import (
	"image"
	stdcolor "image/color"
	"math"
	"sort"

	"github.com/vibrantgio/theme/color"
)

const (
	// At most a row that a person can compare at a glance, not a catalogue.
	DefaultMax = 6
	// The budget bounds the cost of a large image, and it is well past the point
	// where a dominant colour stops moving.
	DefaultSamples = 20000
	// Below this OKLab distance two greys read as one grey, and a row of
	// near-duplicates offers no choice.
	DefaultSeparation = 0.08
)

const (
	// At or under this chroma a colour has no usable hue. The ranking emphasis
	// is lifted off zero by this value, so a wholly grey image ranks on share
	// alone.
	greyChroma = 0.020
	// About a dozen cells across each axis: fine enough to separate the picture's
	// real colours, coarse enough that the count in a cell means something.
	initCell = 0.08
	// Colour clustering settles in a handful of passes; the bound is a guard, not a
	// schedule.
	maxIterations = 12
	// In degrees, a quarter of the way to a complement: wide enough that a sky
	// sampled from horizon to zenith comes back as one blue, narrow enough that a
	// blue and a teal stay two answers.
	hueSeparation = 25
	// More clusters than candidates give the ranking room to prefer a vivid cluster
	// over a large one, and give the separation filter a fallback when it rejects a
	// near-duplicate.
	clustersPerCandidate = 3
	minClusters          = 8
	// Fully transparent pixels are common in exported artwork and carry no colour
	// that anyone sees.
	minAlpha = 8
)

type Candidate struct {
	// A pixel of the image, not a computed average, so it is in gamut by
	// construction.
	Color stdcolor.NRGBA
	// From 0 to 1. The shares of one answer sum to less than 1 when the picture
	// holds more colours than were asked for.
	Share float64
	// The OKLCh chroma, the highest among the clusters gathered into this colour.
	Chroma float64
	// Comparable within one answer and meaningless between two.
	Weight float64
}

// Every zero field takes its default.
type Options struct {
	// DefaultMax when zero or negative.
	Max int
	// DefaultSamples when zero or negative. A photograph with a small vivid subject
	// wants the default or more.
	Samples int
	// The smallest OKLab distance between two returned candidates that hue cannot
	// tell apart; DefaultSeparation when zero or negative. Candidates that both
	// carry a hue are told apart by hue, and Separation does not reach them.
	Separation float64
}

func (o Options) withDefaults() Options {
	if o.Max <= 0 {
		o.Max = DefaultMax
	}
	if o.Samples <= 0 {
		o.Samples = DefaultSamples
	}
	if o.Separation <= 0 {
		o.Separation = DefaultSeparation
	}
	return o
}

// Most prominent first.
func Extract(img image.Image) []Candidate {
	return ExtractWith(img, Options{})
}

// Most prominent first. It returns nil for a nil image, an empty one, or one
// whose pixels are all transparent.
func ExtractWith(img image.Image, o Options) []Candidate {
	o = o.withDefaults()
	pixels := sample(img, o.Samples)
	if len(pixels) == 0 {
		return nil
	}
	groups := cluster(pixels, clusterCount(o.Max))
	return choose(rank(groups, len(pixels)), o.Max, o.Separation)
}

func clusterCount(n int) int {
	return max(n*clustersPerCandidate, minClusters)
}

// Holding the sRGB value beside the OKLab one lets a candidate be an actual
// pixel of the image instead of a centroid that may sit outside the gamut.
type pixel struct {
	c       stdcolor.NRGBA
	l, a, b float64
}

func sample(img image.Image, budget int) []pixel {
	if img == nil {
		return nil
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	step := stride(w, h, budget)
	out := make([]pixel, 0, min(budget, w*h))
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			c := stdcolor.NRGBAModel.Convert(img.At(x, y)).(stdcolor.NRGBA)
			if c.A < minAlpha {
				continue
			}
			c.A = 0xff
			l, a, b := color.OKLabFromNRGBA(c)
			out = append(out, pixel{c: c, l: l, a: a, b: b})
		}
	}
	return out
}

// Solved rather than estimated, because the estimate is wrong on a long thin
// image: the step that would cover a square of the same area leaves a
// one-pixel-wide strip sampled on every row of its length.
func stride(w, h, budget int) int {
	step := 1
	for {
		count := ((w + step - 1) / step) * ((h + step - 1) / step)
		if count <= budget {
			return step
		}
		next := int(math.Ceil(float64(step) * math.Sqrt(float64(count)/float64(budget))))
		if next <= step {
			next = step + 1
		}
		step = next
	}
}

type group struct {
	count  int
	medoid pixel
}

type centroid struct{ l, a, b float64 }

func (c centroid) distance(p pixel) float64 {
	dl, da, db := c.l-p.l, c.a-p.a, c.b-p.b
	return dl*dl + da*da + db*db // squared: only comparisons are made
}

// k is an upper bound: an image with fewer distinct coarse colours than k
// yields fewer clusters.
func cluster(pixels []pixel, k int) []group {
	centres := startingCentroids(pixels, k)
	if len(centres) == 0 {
		return nil
	}
	assign := make([]int, len(pixels))
	for i := range assign {
		assign[i] = -1
	}
	// Assignment is the last thing every path does, so the clusters collected below
	// are the ones the final centres imply, also when the iteration stops on the
	// bound.
	for iter := 0; ; iter++ {
		moved := assignAll(pixels, centres, assign)
		if !moved || iter == maxIterations-1 {
			break
		}
		recentre(pixels, assign, centres)
	}
	return collect(pixels, assign, centres)
}

// It reports whether any pixel changed hands.
func assignAll(pixels []pixel, centres []centroid, assign []int) bool {
	moved := false
	for i, p := range pixels {
		best, bestDist := 0, math.Inf(1)
		for j, c := range centres {
			if d := c.distance(p); d < bestDist {
				best, bestDist = j, d
			}
		}
		if assign[i] != best {
			assign[i], moved = best, true
		}
	}
	return moved
}

// An emptied centre stays where it is: it costs nothing and may reclaim pixels
// once its neighbours move.
func recentre(pixels []pixel, assign []int, centres []centroid) {
	sums := make([]centroid, len(centres))
	counts := make([]int, len(centres))
	for i, p := range pixels {
		j := assign[i]
		sums[j].l += p.l
		sums[j].a += p.a
		sums[j].b += p.b
		counts[j]++
	}
	for j := range centres {
		if counts[j] == 0 {
			continue
		}
		n := float64(counts[j])
		centres[j] = centroid{sums[j].l / n, sums[j].a / n, sums[j].b / n}
	}
}

func collect(pixels []pixel, assign []int, centres []centroid) []group {
	best := make([]float64, len(centres))
	groups := make([]group, len(centres))
	for i := range best {
		best[i] = math.Inf(1)
	}
	for i, p := range pixels {
		j := assign[i]
		groups[j].count++
		if d := centres[j].distance(p); d < best[j] {
			best[j], groups[j].medoid = d, p
		}
	}
	out := groups[:0]
	for _, g := range groups {
		if g.count > 0 {
			out = append(out, g)
		}
	}
	return out
}

type cell struct {
	key   [3]int
	count int
	sum   centroid
}

// No randomness enters, so two runs over one image cannot disagree, and a
// fixture test can assert on rank rather than on membership.
func startingCentroids(pixels []pixel, k int) []centroid {
	byCell := make(map[[3]int]*cell, k*4)
	order := make([][3]int, 0, k*4)
	for _, p := range pixels {
		key := [3]int{
			int(math.Floor(p.l / initCell)),
			int(math.Floor(p.a / initCell)),
			int(math.Floor(p.b / initCell)),
		}
		c, ok := byCell[key]
		if !ok {
			c = &cell{key: key}
			byCell[key] = c
			order = append(order, key)
		}
		c.count++
		c.sum.l += p.l
		c.sum.a += p.a
		c.sum.b += p.b
	}
	cells := make([]*cell, len(order))
	for i, key := range order {
		cells[i] = byCell[key]
	}
	sort.Slice(cells, func(i, j int) bool {
		if cells[i].count != cells[j].count {
			return cells[i].count > cells[j].count
		}
		return lessKey(cells[i].key, cells[j].key)
	})
	if k > len(cells) {
		k = len(cells)
	}
	centres := make([]centroid, k)
	for i, c := range cells[:k] {
		n := float64(c.count)
		centres[i] = centroid{c.sum.l / n, c.sum.a / n, c.sum.b / n}
	}
	return centres
}

// Any total order serves.
func lessKey(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// The square of the chroma lets a vivid tenth of an image outrank a drab half
// of it: a colour ten times more common leads a rival only while that rival is
// less than about three times more colourful.
func rank(groups []group, samples int) []Candidate {
	out := make([]Candidate, 0, len(groups))
	for _, g := range groups {
		share := float64(g.count) / float64(samples)
		chroma := math.Hypot(g.medoid.a, g.medoid.b)
		emphasis := greyChroma + chroma
		out = append(out, Candidate{
			Color:  g.medoid.c,
			Share:  share,
			Chroma: chroma,
			Weight: share * emphasis * emphasis,
		})
	}
	sortByWeight(out)
	return out
}

// The order is total, so no two runs can order one answer differently.
func sortByWeight(cs []Candidate) {
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].Weight != cs[j].Weight {
			return cs[i].Weight > cs[j].Weight
		}
		if cs[i].Share != cs[j].Share {
			return cs[i].Share > cs[j].Share
		}
		return packRGB(cs[i].Color) < packRGB(cs[j].Color)
	})
}

// A sky is light at the horizon and deep overhead and clusters into several,
// but it is one colour: a row that spent four of its six places on it would
// offer a choice it does not have. A family's colour is its most chromatic
// member, not its largest, because that member carries the hue most clearly.
func choose(ranked []Candidate, max int, separation float64) []Candidate {
	limit := separation * separation
	families := make([]Candidate, 0, max)
	for _, c := range ranked {
		at := -1
		for i, f := range families {
			if sameColour(f, c, limit) {
				at = i
				break
			}
		}
		if at < 0 {
			families = append(families, c)
			continue
		}
		families[at].Share += c.Share
		if c.Chroma > families[at].Chroma {
			families[at].Color, families[at].Chroma = c.Color, c.Chroma
		}
	}
	for i := range families {
		emphasis := greyChroma + families[i].Chroma
		families[i].Weight = families[i].Share * emphasis * emphasis
	}
	sortByWeight(families)
	if len(families) > max {
		families = families[:max]
	}
	return families
}

func sameColour(a, b Candidate, limit float64) bool {
	if a.Chroma > greyChroma && b.Chroma > greyChroma {
		return hueGap(a.Color, b.Color) < hueSeparation
	}
	return oklabDistance(a.Color, b.Color) < limit
}

// In degrees, the short way round the circle.
func hueGap(a, b stdcolor.NRGBA) float64 {
	_, _, ah := color.OKLChFromNRGBA(a)
	_, _, bh := color.OKLChFromNRGBA(b)
	gap := math.Abs(ah - bh)
	if gap > 180 {
		gap = 360 - gap
	}
	return gap
}

// Squared, because only comparisons against a squared threshold are made.
func oklabDistance(a, b stdcolor.NRGBA) float64 {
	al, aa, ab := color.OKLabFromNRGBA(a)
	bl, ba, bb := color.OKLabFromNRGBA(b)
	dl, da, db := al-bl, aa-ba, ab-bb
	return dl*dl + da*da + db*db
}

// Any total order serves for the final tie-break.
func packRGB(c stdcolor.NRGBA) uint32 {
	return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
}
