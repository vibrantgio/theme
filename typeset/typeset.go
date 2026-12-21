package typeset

import (
	"image"
	"image/color"
	"maps"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// A zero weight, which is what an unset [tokens.TextStyle] carries, falls
// back to fallback. Pass font.Normal as the fallback unless the draw site has
// a weight of its own to keep.
func Font(style tokens.TextStyle, fallback font.Weight) font.Font {
	f := font.Font{Typeface: font.Typeface(style.Typeface), Weight: fallback}
	if style.Weight != 0 {
		f.Weight = tokens.FontWeight(style.Weight)
	}
	return f
}

const fillKey = "github.com/vibrantgio/theme/typeset.fill"

// Against it, the text colour alone picks the stem weight. It must not be
// reached inside a window or a golden render; it stays as the fallback for
// text that no surface told its fill.
var unknownFill = color.NRGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}

// A surface calls it with the fill it paints, before it lays out its content.
func WithFill(gtx layout.Context, fill color.NRGBA) layout.Context {
	if fill.A < 0xff {
		under, ok := Fill(gtx)
		if !ok {
			under = unknownFill
		}
		fill = vgcolor.Flatten(fill, under)
	}
	fill.A = 0xff
	values := maps.Clone(gtx.Values)
	if values == nil {
		values = make(map[string]any, 1)
	}
	values[fillKey] = fill
	gtx.Values = values
	return gtx
}

// It reports false when no surface set one with [WithFill].
func Fill(gtx layout.Context) (color.NRGBA, bool) {
	c, ok := gtx.Values[fillKey].(color.NRGBA)
	return c, ok
}

// Without a fill on gtx, fg is compared against the grey half way between
// black and white. A draw site that records its own paint for [Layout] builds
// its font with FontOn.
func FontOn(gtx layout.Context, style tokens.TextStyle, fallback font.Weight, fg color.NRGBA) font.Font {
	return StemFontOn(gtx, Font(style, fallback), style.Size, fg)
}

// It is [FontOn] for a draw site that builds its font.Font without a
// [tokens.TextStyle], as a paragraph's italic span does.
func StemFontOn(gtx layout.Context, f font.Font, size float32, fg color.NRGBA) font.Font {
	fill, ok := Fill(gtx)
	if !ok {
		fill = unknownFill
	}
	return tokens.StemFont(f, size, fg, fill)
}

// The line height is installed with LineHeightScale 1, so the role's number
// is used verbatim. The test is `> 0` rather than `!= 0`: [widget.Label]
// installs any non-zero LineHeight, and gioui.org/text then baselines every
// line of a negative one above the line before it.
//
// Set any other field — Alignment, WrapPolicy, Truncator — on the result
// before handing it to [Layout].
func Label(style tokens.TextStyle, maxLines int) widget.Label {
	lbl := widget.Label{MaxLines: maxLines}
	if style.LineHeight > 0 {
		lbl.LineHeight = unit.Sp(style.LineHeight)
		lbl.LineHeightScale = 1
	}
	return lbl
}

// Gio's widget.Label baselines the first line at its own ascent and uses the
// line height only on the gap to the next line, so a MaxLines 1 label reports
// the same size at any line height. Layout adds that deficit once, so n lines
// are exactly n × lineHeight tall. A LineHeightScale that is not 1 asks for a
// height relative to the face's metrics, which the shaper already applies to
// every line, so nothing is added.
//
// The natural line is measured from txt itself, because Gio takes a line's
// ascent as the maximum over that line's runs: a line with a fallback run is
// taller than the primary face alone.
//
// widget.Label constrains its own result, so Layout lays out under a relaxed
// Min.Y and constrains the corrected size once with the caller's constraints.
// When the caller's Min.Y exceeds the line box, as layout.Flex gives every
// child of an exact-height row, the surplus is split half above, rounded
// down, and half below; this applies on every path. Left to widget.Label,
// that surplus would all land below the glyphs and the text would pin to the
// top of its cell; a parent aligning on Middle sees a child that claims the
// whole cell and has nothing left to centre. The half above is rounded
// down in both splits, which keeps a layout that needs no correction
// pixel-identical to the uncorrected one.
func Layout(gtx layout.Context, sh *text.Shaper, lbl widget.Label, f font.Font, size unit.Sp, txt string, material op.CallOp) layout.Dimensions {
	if gtx.Sp(lbl.LineHeight) < 0 {
		// widget.Label installs any non-zero LineHeight; this function's
		// correction stops at <= 0. Without this the two disagree and a
		// negative reaches the shaper with scale 1, which baselines each line
		// above the last.
		lbl.LineHeight = 0
	}
	box := gtx.Sp(lbl.LineHeight)

	deficit := 0
	if box > 0 && lbl.LineHeightScale == 1 {
		if d := box - naturalLine(gtx, sh, lbl, f, size, txt, material, box); d > 0 {
			deficit = d
		}
	}

	// Min.Y is dropped for the inner layout so widget.Label reports the text it
	// actually drew rather than the caller's floor; the floor is re-applied to
	// the corrected size below.
	inner := gtx
	inner.Constraints.Min.Y = 0

	rec := op.Record(gtx.Ops)
	dims := lbl.Layout(inner, sh, f, size, txt, material)
	call := rec.Stop()

	above := deficit / 2
	dims.Size.Y += deficit
	// Baseline is measured up from the bottom of the dimensions, so it grows
	// by the half added below the text, not by the whole deficit.
	dims.Baseline += deficit - above

	corrected := dims.Size.Y
	dims.Size = gtx.Constraints.Constrain(dims.Size)
	if surplus := dims.Size.Y - corrected; surplus > 0 {
		above += surplus / 2
		dims.Baseline += surplus - surplus/2
	} else {
		// The caller's Max shrank the box: the text stays anchored to the top,
		// so the baseline moves with the bottom edge.
		dims.Baseline += surplus
	}

	if above > 0 {
		off := op.Offset(image.Pt(0, above)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
	} else {
		call.Add(gtx.Ops)
	}
	return dims
}

// The caller's constraints reach it untouched, so a Min.Y above the line box
// still centres the line box, and a caller wanting the text's own size
// relaxes Min itself.
func Text(gtx layout.Context, sh *text.Shaper, txt string, style tokens.TextStyle, col color.NRGBA, maxLines int) layout.Dimensions {
	return TextWeight(gtx, sh, txt, style, col, maxLines, font.Normal)
}

// It exists because a draw site cannot always take Normal for a style without
// a weight: a title set against a body keeps its emphasis at SemiBold and a
// table's header row at Bold, and both are drawn from styles a caller may
// hand over with the size alone.
func TextWeight(gtx layout.Context, sh *text.Shaper, txt string, style tokens.TextStyle, col color.NRGBA, maxLines int, fallback font.Weight) layout.Dimensions {
	return TextAligned(gtx, sh, txt, style, col, maxLines, fallback, text.Start)
}

// The alignment applies to the width the call is given and never to the
// text's own, so a centred line needs a Max.X the caller means. It takes the
// weight as well as the alignment because the draw sites that centre a line
// differ in weight too.
func TextAligned(gtx layout.Context, sh *text.Shaper, txt string, style tokens.TextStyle, col color.NRGBA, maxLines int, fallback font.Weight, align text.Alignment) layout.Dimensions {
	rec := op.Record(gtx.Ops)
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	material := rec.Stop()
	lbl := Label(style, maxLines)
	lbl.Alignment = align
	return Layout(gtx, sh, lbl, FontOn(gtx, style, fallback, col), unit.Sp(style.Size), txt, material)
}

// The weight is [Font]'s fallback, used only on a style that has none of its
// own, so the measurement shapes in the face the matching draw will.
//
// The constraints are replaced rather than relaxed, Min included: a width the
// caller's Max capped would be the cell's answer and not the text's, and the
// caller's Min.Y would centre the line box rather than widen it. The metric
// and the locale reach the shaper from gtx untouched, since both move the
// answer.
func LineWidth(gtx layout.Context, sh *text.Shaper, txt string, style tokens.TextStyle, fallback font.Weight) int {
	m := gtx
	m.Constraints = layout.Constraints{Max: image.Pt(1<<20, 1<<20)}
	rec := op.Record(gtx.Ops)
	dims := Layout(m, sh, Label(style, 1), Font(style, fallback), unit.Sp(style.Size), txt, op.CallOp{})
	rec.Stop()
	return dims.Size.X
}

// Gio uses an absolute line height only on the gaps between lines: n lines at
// L measure naturalLine + (n−1)×L. Wrapping and truncation do not depend on
// the line height, so a second measurement at a larger L′ divides the gap
// count out. The first measurement shapes the same text.Parameters as the
// caller's layout, so it is a hit in the shaper's cache. Both run with Min.Y
// dropped and Max.Y opened, because the caller's viewport clips the glyphs
// widget.Label measures; Max.X is left alone, because it decides where the
// text wraps.
func naturalLine(gtx layout.Context, sh *text.Shaper, lbl widget.Label, f font.Font, size unit.Sp, txt string, material op.CallOp, box int) int {
	m := gtx
	m.Constraints.Min.Y = 0
	m.Constraints.Max.Y = 1 << 20

	h := measureHeight(m, sh, lbl, f, size, txt, material)
	if lbl.MaxLines == 1 || h <= box {
		// One line, so there are no gaps to subtract: h is the natural line.
		// A height within a single box cannot hold two, since a second line
		// would add a whole box to it.
		return h
	}

	wide := lbl
	wide.LineHeight = lbl.LineHeight * 2
	wideBox := gtx.Sp(wide.LineHeight)
	if wideBox <= box {
		return h
	}
	gaps := (measureHeight(m, sh, wide, f, size, txt, material) - h) / (wideBox - box)
	if gaps <= 0 {
		return h
	}
	if natural := h - gaps*box; natural > 0 {
		return natural
	}
	return h
}

func measureHeight(gtx layout.Context, sh *text.Shaper, lbl widget.Label, f font.Font, size unit.Sp, txt string, material op.CallOp) int {
	rec := op.Record(gtx.Ops)
	dims := lbl.Layout(gtx, sh, f, size, txt, material)
	rec.Stop()
	return dims.Size.Y
}
