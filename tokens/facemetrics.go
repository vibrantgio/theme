package tokens

import (
	"strings"

	"gioui.org/font"
	fontapi "github.com/go-text/typesetting/font"
)

// Both are in the dp that [TextStyle.Size] is in. A mark beside text reads as
// part of that text's line, so it is sized to the cap band and stroked at the
// stem's width. Both come from the face and not from a ratio, because a
// collection with a different typeface answers differently for the same role.
type FaceMetrics struct {
	CapHeight float32

	Stem float32
}

// The shipped face's own cap height and Medium-weight stem as fractions of the
// type size, for a role whose typeface this collection cannot answer for.
const (
	fallbackCapHeightEm = 0.711
	fallbackStemEm      = 0.123
)

// Resolution picks the same face the shaper picks for the role. A role whose
// family this collection does not carry gets the shipped face's ratios, which
// is a guess.
func (t Typography) FaceMetrics(style TextStyle) FaceMetrics {
	fallback := FaceMetrics{
		CapHeight: style.Size * fallbackCapHeightEm,
		Stem:      style.Size * fallbackStemEm,
	}

	family := style.Typeface
	if i := strings.IndexByte(family, ','); i >= 0 {
		family = family[:i]
	}
	family = strings.Trim(strings.TrimSpace(family), `"'`)
	if family == "" {
		return fallback
	}

	want := font.Normal
	if style.Weight != 0 {
		want = FontWeight(style.Weight)
	}
	var chosen font.Face
	best := 1 << 30
	for _, ff := range t.Faces {
		if ff.Face == nil || ff.Font.Style != font.Regular {
			continue
		}
		if !strings.EqualFold(string(ff.Font.Typeface), family) {
			continue
		}
		delta := int(ff.Font.Weight) - int(want)
		if delta < 0 {
			delta = -delta
		}
		if chosen == nil || delta < best {
			chosen, best = ff.Face, delta
		}
	}
	if chosen == nil {
		return fallback
	}

	face := chosen.Face()
	upem := float32(face.Upem())
	if upem == 0 {
		return fallback
	}
	m := fallback
	if cap := face.LineMetric(fontapi.CapHeight); cap > 0 {
		m.CapHeight = style.Size * cap / upem
	}
	if gid, ok := face.NominalGlyph('I'); ok {
		if ext, ok := face.GlyphExtents(gid); ok && ext.Width > 0 {
			m.Stem = style.Size * ext.Width / upem
		}
	}
	return m
}

// A theme with faces of its own asks its own [Typography] instead.
func (s TextStyle) FaceMetrics() FaceMetrics { return DefaultTypography.FaceMetrics(s) }
