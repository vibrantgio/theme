package imagecolor

import (
	stdcolor "image/color"

	"github.com/vibrantgio/theme/color"
)

// Most prominent first.
func ExtractPalette(palette []stdcolor.NRGBA) []Candidate {
	return ExtractPaletteWith(palette, Options{})
}

// A palette's entries are already the decisions that clustering exists to
// recover, so they are not clustered. A caller weights the answer by repeats: an
// entry listed twice weighs twice as much as one listed once. It returns nil
// for an empty palette or one whose entries are all transparent.
// Options.Samples is ignored: a palette has no pixels to sample.
func ExtractPaletteWith(palette []stdcolor.NRGBA, o Options) []Candidate {
	o = o.withDefaults()
	groups, entries := tally(palette)
	if entries == 0 {
		return nil
	}
	return choose(rank(groups, entries), o.Max, o.Separation)
}

// The groups come out in first-seen order, not in a map's order, so two runs
// over one palette cannot disagree.
func tally(palette []stdcolor.NRGBA) (groups []group, entries int) {
	at := make(map[uint32]int, len(palette))
	groups = make([]group, 0, len(palette))
	for _, c := range palette {
		if c.A < minAlpha {
			continue
		}
		c.A = 0xff
		entries++
		if i, seen := at[packRGB(c)]; seen {
			groups[i].count++
			continue
		}
		l, a, b := color.OKLabFromNRGBA(c)
		at[packRGB(c)] = len(groups)
		groups = append(groups, group{count: 1, medoid: pixel{c: c, l: l, a: a, b: b}})
	}
	return groups, entries
}
