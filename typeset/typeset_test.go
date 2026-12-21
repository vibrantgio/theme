package typeset_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/vibrantgio/font/notosansmono"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

// An ascender, a descender and digits make the text box the widest a Latin
// run gets, so the correction cannot be an artefact of a string that sits
// inside x-height.
const specimen = "Il1 Wm gj 018"

// No Roboto face carries the two arrows, so the line holds a run from a
// second face. Gio takes a line's ascent as the maximum over its runs, so
// this line is taller than the primary face alone.
const arrowed = "Il1 Wm gj 018 →←"

// System fonts are off, so a machine with a different font set cannot change
// a measurement.
func pinned() *text.Shaper { return tokens.DefaultTypography.DeterministicShaper() }

// It stands in for the fallback that applications get from the system, with
// system fonts off, so an arrow resolves to a real face on every machine.
//
// Gio matches a fallback by weight and Noto Sans Mono ships Regular alone, so
// the style asks for Regular: at Medium the arrow shapes to Roboto's
// missing-glyph box and the line stays the primary face's height.
//
// The style's line height is 24 dp, not SystemFont's 16: the mixed line
// stands 18 px tall at 13 dp, so a 16 dp box has no leading to correct.
func fallbackShaper() (*text.Shaper, tokens.TextStyle) {
	typ := tokens.DefaultTypography.WithFaces(notosansmono.FontFace())
	style := typ.SystemFont
	style.Weight = 0
	style.LineHeight = 24
	return typ.DeterministicShaper(), style
}

// 1 px per dp and per sp, so every measured px below is also the dp figure a
// role names.
func gtx(ops *op.Ops, maxX int) layout.Context {
	return layout.Context{
		Ops:         ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(maxX, 1<<20)},
	}
}

func measure(t *testing.T, g layout.Context, sh *text.Shaper, style tokens.TextStyle, txt string) int {
	t.Helper()
	return typeset.Layout(g, sh, typeset.Label(style, 1), typeset.Font(style, font.Normal),
		unit.Sp(style.Size), txt, op.CallOp{}).Size.Y
}

func styleAt(lineHeight float32) tokens.TextStyle {
	s := tokens.DefaultTypography.SystemFont
	s.LineHeight = lineHeight
	return s
}

// Through widget.Label alone the line height cannot move a single-line label
// by one pixel, because gioui.org/text uses it on the gap to the next line:
// 17 px at line height 0, 20, 32 and 64 alike. If typeset.Layout is unwired
// back to widget.Label.Layout, every height below collapses to the same
// number.
func TestLineHeightChangesSingleLineHeight(t *testing.T) {
	var ops op.Ops
	g := gtx(&ops, 1<<20)
	sh := pinned()

	heights := map[float32]int{}
	for _, lh := range []float32{20, 32, 64} {
		style := styleAt(lh)
		dims := typeset.Layout(g, sh, typeset.Label(style, 1), typeset.Font(style, font.Normal),
			unit.Sp(style.Size), specimen, op.CallOp{})
		if got, want := dims.Size.Y, int(lh); got != want {
			t.Errorf("line height %v: single-line box %d px, want %d", lh, got, want)
		}
		heights[lh] = dims.Size.Y
	}
	if heights[20] == heights[32] {
		t.Errorf("line heights 20 and 32 both lay out %d px tall: the role's line height reaches the shaper and changes nothing", heights[20])
	}
}

// A line box is not shrunk below its glyphs: SystemFont at 13 dp measures 17
// px, so 8 and 12 both come back as 17.
func TestLineHeightBelowNaturalLineIsFloored(t *testing.T) {
	var ops op.Ops
	g := gtx(&ops, 1<<20)
	sh := pinned()

	natural := measure(t, g, sh, styleAt(0), specimen)
	for _, lh := range []float32{8, 12} {
		if got := measure(t, g, sh, styleAt(lh), specimen); got != natural {
			t.Errorf("line height %v: box %d px, want the natural line %d px", lh, got, natural)
		}
	}
	if natural >= 20 {
		t.Fatalf("natural SystemFont line is %d px; this test assumed it below 20", natural)
	}
}

func TestWrappedLinesGetWholeLineBoxes(t *testing.T) {
	var ops op.Ops
	g := gtx(&ops, 60) // narrow enough to wrap the specimen
	sh := pinned()

	const lh = 20
	style := styleAt(lh)
	for _, maxLines := range []int{2, 3, 4} {
		lbl := typeset.Label(style, maxLines)
		dims := typeset.Layout(g, sh, lbl, typeset.Font(style, font.Normal),
			unit.Sp(style.Size), specimen, op.CallOp{})
		if dims.Size.Y < 2*lh {
			t.Fatalf("MaxLines %d: %d px — the specimen did not wrap, so this proves nothing", maxLines, dims.Size.Y)
		}
		if dims.Size.Y%lh != 0 {
			t.Errorf("MaxLines %d: %d px is not a whole multiple of the %d px line height", maxLines, dims.Size.Y, lh)
		}
	}
}

// If a future gioui.org gives the first line its whole line box, this test is
// the one that fails, and typeset.Layout's deficit becomes zero on its own.
func TestUncorrectedLabelStillReportsForeground(t *testing.T) {
	var ops op.Ops
	g := gtx(&ops, 1<<20)
	sh := pinned()

	var seen []int
	for _, lh := range []float32{0, 20, 32, 64} {
		style := styleAt(lh)
		lbl := typeset.Label(style, 1)
		dims := lbl.Layout(g, sh, typeset.Font(style, font.Normal), unit.Sp(style.Size), specimen, op.CallOp{})
		seen = append(seen, dims.Size.Y)
	}
	for i, got := range seen {
		if got != seen[0] {
			t.Fatalf("gioui.org/widget.Label now honours line height on a single line: %v; typeset.Layout's deficit is stale (case %d)", seen, i)
		}
	}
}

func TestLabelKeepsCallerFields(t *testing.T) {
	style := styleAt(20)
	lbl := typeset.Label(style, 3)
	lbl.Alignment = text.Middle
	if lbl.MaxLines != 3 || lbl.Alignment != text.Middle {
		t.Errorf("Label(…, 3) = %+v, want MaxLines 3 and the caller's alignment", lbl)
	}
	if lbl.LineHeight != unit.Sp(style.LineHeight) || lbl.LineHeightScale != 1 {
		t.Errorf("Label installed line height %v scale %v, want %v scale 1", lbl.LineHeight, lbl.LineHeightScale, style.LineHeight)
	}
	if zero := typeset.Label(styleAt(0), 1); zero.LineHeight != 0 || zero.LineHeightScale != 0 {
		t.Errorf("a zero line height installed %v scale %v, want both unset", zero.LineHeight, zero.LineHeightScale)
	}
}

func TestFontFallbackWeight(t *testing.T) {
	styled := typeset.Font(tokens.DefaultTypography.Headline, font.Normal)
	if want := tokens.FontWeight(tokens.WeightBold); styled.Weight != want {
		t.Errorf("Headline weight = %v, want %v", styled.Weight, want)
	}
	regular := typeset.Font(tokens.DefaultTypography.SystemFont, font.Bold)
	if want := tokens.FontWeight(tokens.WeightRegular); regular.Weight != want {
		t.Errorf("SystemFont weight at a Bold fallback = %v, want %v", regular.Weight, want)
	}
	bare := typeset.Font(tokens.TextStyle{Typeface: "Roboto"}, font.Bold)
	if bare.Weight != font.Bold {
		t.Errorf("unset weight = %v, want the fallback font.Bold", bare.Weight)
	}
	if bare.Typeface != "Roboto" {
		t.Errorf("typeface = %q, want Roboto", bare.Typeface)
	}
}

// Dimensions.Baseline is measured up from the bottom, so it must grow by the
// leading added below the text and not by the whole deficit, or every
// layout.Flex aligned on Baseline would drift by half a line.
func TestBaselineMovesWithTheLowerHalf(t *testing.T) {
	var ops op.Ops
	g := gtx(&ops, 1<<20)
	sh := pinned()

	style := styleAt(0)
	bare := widget.Label{MaxLines: 1}
	plain := bare.Layout(g, sh, typeset.Font(style, font.Normal), unit.Sp(style.Size), specimen, op.CallOp{})

	boxed := styleAt(32)
	dims := typeset.Layout(g, sh, typeset.Label(boxed, 1), typeset.Font(boxed, font.Normal),
		unit.Sp(boxed.Size), specimen, op.CallOp{})

	deficit := dims.Size.Y - plain.Size.Y
	if want := plain.Baseline + deficit - deficit/2; dims.Baseline != want {
		t.Errorf("baseline = %d, want %d (plain %d + %d below the text)",
			dims.Baseline, want, plain.Baseline, deficit-deficit/2)
	}
}

func TestMixedFaceLineLandsOnItsLineHeight(t *testing.T) {
	var ops op.Ops
	g := gtx(&ops, 1<<20)
	sh, style := fallbackShaper()

	// The premise first: without this, the test could pass because the arrow
	// never reached the second face and every line was the primary's height.
	f := typeset.Font(style, font.Normal)
	bare := widget.Label{MaxLines: 1}
	latin := bare.Layout(g, sh, f, unit.Sp(style.Size), specimen, op.CallOp{}).Size.Y
	mixed := bare.Layout(g, sh, f, unit.Sp(style.Size), arrowed, op.CallOp{}).Size.Y
	if mixed <= latin {
		t.Fatalf("uncorrected: Latin %d px, mixed %d px — the arrows did not pull in a taller face, so this test measures nothing", latin, mixed)
	}

	for _, txt := range []string{specimen, arrowed} {
		if got, want := measure(t, g, sh, style, txt), int(style.LineHeight); got != want {
			t.Errorf("%q: box %d px, want the role's %d px line height", txt, got, want)
		}
	}
}

func TestMixedFaceWrappedLinesGetWholeLineBoxes(t *testing.T) {
	var ops op.Ops
	g := gtx(&ops, 60) // narrow enough to wrap
	sh, style := fallbackShaper()
	lh := int(style.LineHeight)

	for _, maxLines := range []int{2, 3, 4} {
		lbl := typeset.Label(style, maxLines)
		dims := typeset.Layout(g, sh, lbl, typeset.Font(style, font.Normal),
			unit.Sp(style.Size), arrowed, op.CallOp{})
		if dims.Size.Y < 2*lh {
			t.Fatalf("MaxLines %d: %d px — the text did not wrap, so this proves nothing", maxLines, dims.Size.Y)
		}
		if dims.Size.Y%lh != 0 {
			t.Errorf("MaxLines %d: %d px is not a whole multiple of the %d px line height", maxLines, dims.Size.Y, lh)
		}
	}
}

func TestResultFitsTheCallersConstraints(t *testing.T) {
	var ops op.Ops
	sh := pinned()
	style := styleAt(20)

	for _, slot := range []int{12, 20, 40} {
		g := gtx(&ops, 1<<20)
		g.Constraints.Min.Y, g.Constraints.Max.Y = slot, slot
		dims := typeset.Layout(g, sh, typeset.Label(style, 1), typeset.Font(style, font.Normal),
			unit.Sp(style.Size), specimen, op.CallOp{})
		if dims.Size.Y != slot {
			t.Errorf("Min.Y == Max.Y == %d: reported %d px", slot, dims.Size.Y)
		}
	}
}

// Dimensions.Baseline is measured up from the bottom, so with the glyphs
// fixed it names the text's vertical position exactly.
func TestFloorCentresTheForeground(t *testing.T) {
	var ops op.Ops
	sh := pinned()
	style := styleAt(20)
	f := typeset.Font(style, font.Normal)

	free := gtx(&ops, 1<<20)
	base := typeset.Layout(free, sh, typeset.Label(style, 1), f, unit.Sp(style.Size), specimen, op.CallOp{})
	if base.Size.Y != 20 {
		t.Fatalf("no floor: box %d px, want the 20 px line box", base.Size.Y)
	}

	low := gtx(&ops, 1<<20)
	low.Constraints.Min.Y = 12
	if dims := typeset.Layout(low, sh, typeset.Label(style, 1), f, unit.Sp(style.Size), specimen, op.CallOp{}); dims != base {
		t.Errorf("floor 12 below the 20 px line box: %+v, want the unfloored %+v", dims, base)
	}

	high := gtx(&ops, 1<<20)
	high.Constraints.Min.Y = 41 // odd, so the rounding direction is visible
	dims := typeset.Layout(high, sh, typeset.Label(style, 1), f, unit.Sp(style.Size), specimen, op.CallOp{})
	if dims.Size.Y != 41 {
		t.Fatalf("floor 41: reported %d px, want the floor", dims.Size.Y)
	}
	surplus := 41 - base.Size.Y // 21: 10 above (rounded down), 11 below
	if want := base.Baseline + surplus - surplus/2; dims.Baseline != want {
		t.Errorf("floor 41: baseline %d, want %d (unfloored %d + %d below the text)",
			dims.Baseline, want, base.Baseline, surplus-surplus/2)
	}
}

func TestFloorCentresOnTheUncorrectedPathsToo(t *testing.T) {
	var ops op.Ops
	sh := pinned()
	style := styleAt(0)
	f := typeset.Font(style, font.Normal)

	for name, lbl := range map[string]widget.Label{
		"no line height": {MaxLines: 1},
		"scaled":         {MaxLines: 1, LineHeight: unit.Sp(20), LineHeightScale: 1.2},
	} {
		free := gtx(&ops, 1<<20)
		base := typeset.Layout(free, sh, lbl, f, unit.Sp(style.Size), specimen, op.CallOp{})

		floored := gtx(&ops, 1<<20)
		floored.Constraints.Min.Y = base.Size.Y + 21
		dims := typeset.Layout(floored, sh, lbl, f, unit.Sp(style.Size), specimen, op.CallOp{})
		if dims.Size.Y != base.Size.Y+21 {
			t.Fatalf("%s: reported %d px under a %d px floor", name, dims.Size.Y, base.Size.Y+21)
		}
		if want := base.Baseline + 21 - 21/2; dims.Baseline != want {
			t.Errorf("%s: baseline %d, want %d (unfloored %d + 11 below the text)",
				name, dims.Baseline, want, base.Baseline)
		}
	}
}

func TestNegativeLineHeightNeverReachesTheShaper(t *testing.T) {
	if lbl := typeset.Label(styleAt(-20), 1); lbl.LineHeight != 0 || lbl.LineHeightScale != 0 {
		t.Errorf("Label at line height -20 installed %v scale %v, want both unset", lbl.LineHeight, lbl.LineHeightScale)
	}

	var ops op.Ops
	g := gtx(&ops, 60) // narrow enough to wrap
	sh := pinned()
	style := styleAt(0)
	f := typeset.Font(style, font.Normal)

	one := widget.Label{MaxLines: 1}.Layout(g, sh, f, unit.Sp(style.Size), specimen, op.CallOp{}).Size.Y
	hand := widget.Label{LineHeight: -20, LineHeightScale: 1}
	if got := typeset.Layout(g, sh, hand, f, unit.Sp(style.Size), specimen, op.CallOp{}).Size.Y; got <= one {
		t.Errorf("a hand-built negative line height laid %d px out where one line alone is %d: the wrapped lines collapsed onto each other", got, one)
	}
}

func TestTextIsTheRecipeInOneCall(t *testing.T) {
	sh := pinned()
	style := styleAt(20)
	fg := color.NRGBA{R: 0x20, G: 0x40, B: 0x60, A: 0xff}

	cases := []struct {
		name     string
		txt      string
		maxLines int
		maxX     int
		minY     int
	}{
		{"one line", specimen, 1, 1 << 20, 0},
		{"one line truncated", strings.Repeat(specimen+" ", 4), 1, 60, 0},
		{"three lines wrapped", strings.Repeat(specimen+" ", 4), 3, 60, 0},
		{"one line in an exact cell", specimen, 1, 1 << 20, 41},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var recipe op.Ops
			g := gtx(&recipe, c.maxX)
			g.Constraints.Min.Y = c.minY
			rec := op.Record(g.Ops)
			paint.ColorOp{Color: fg}.Add(g.Ops)
			material := rec.Stop()
			want := typeset.Layout(g, sh, typeset.Label(style, c.maxLines),
				typeset.FontOn(g, style, font.Normal, fg), unit.Sp(style.Size), c.txt, material)

			var own op.Ops
			h := gtx(&own, c.maxX)
			h.Constraints.Min.Y = c.minY
			if got := typeset.Text(h, sh, c.txt, style, fg, c.maxLines); got != want {
				t.Errorf("Text = %+v, want the recipe's %+v", got, want)
			}
		})
	}
}

func TestTextCapsTheLineCount(t *testing.T) {
	sh := pinned()
	const lh = 20
	style := styleAt(lh)
	long := strings.Repeat(specimen+" ", 8)

	var ops op.Ops
	for _, n := range []int{1, 2, 3} {
		g := gtx(&ops, 60) // narrow enough that the specimen alone wraps
		if got := typeset.Text(g, sh, long, style, color.NRGBA{A: 0xff}, n); got.Size.Y != n*lh {
			t.Errorf("Text at maxLines %d: %d px, want %d — %d line boxes of %d", n, got.Size.Y, n*lh, n, lh)
		}
	}
}

func TestTextWeightSpendsTheFallbackOnAWeightlessRole(t *testing.T) {
	sh := pinned()
	fg := color.NRGBA{R: 0x20, G: 0x40, B: 0x60, A: 0xff}

	weightless := styleAt(20)
	weightless.Weight = 0

	var recipe op.Ops
	g := gtx(&recipe, 1<<20)
	rec := op.Record(g.Ops)
	paint.ColorOp{Color: fg}.Add(g.Ops)
	material := rec.Stop()
	want := typeset.Layout(g, sh, typeset.Label(weightless, 1),
		typeset.FontOn(g, weightless, font.SemiBold, fg), unit.Sp(weightless.Size), specimen, material)

	var own op.Ops
	h := gtx(&own, 1<<20)
	if got := typeset.TextWeight(h, sh, specimen, weightless, fg, 1, font.SemiBold); got != want {
		t.Errorf("TextWeight = %+v, want the recipe's %+v", got, want)
	}

	var normal op.Ops
	n := gtx(&normal, 1<<20)
	wantNormal := typeset.Layout(n, sh, typeset.Label(weightless, 1),
		typeset.FontOn(n, weightless, font.Normal, fg), unit.Sp(weightless.Size), specimen, material)
	if wantNormal == want {
		t.Fatalf("the specimen measures %+v at Normal and at SemiBold alike", want)
	}
	var plain op.Ops
	p := gtx(&plain, 1<<20)
	if got := typeset.Text(p, sh, specimen, weightless, fg, 1); got != wantNormal {
		t.Errorf("Text = %+v, want the recipe's at Normal %+v: the fallback did not reach the font", got, wantNormal)
	}
}

func TestTextWeightLeavesAStatedWeightAlone(t *testing.T) {
	sh := pinned()
	fg := color.NRGBA{A: 0xff}
	style := styleAt(20) // SystemFont states Regular

	var ops op.Ops
	g := gtx(&ops, 1<<20)
	want := typeset.Text(g, sh, specimen, style, fg, 1)

	var own op.Ops
	h := gtx(&own, 1<<20)
	if got := typeset.TextWeight(h, sh, specimen, style, fg, 1, font.Bold); got != want {
		t.Errorf("TextWeight at a Bold fallback = %+v, want the role's own weight %+v", got, want)
	}
}

func TestTextAlignedCentresWithinTheWidth(t *testing.T) {
	sh := pinned()
	fg := color.NRGBA{R: 0x20, G: 0x40, B: 0x60, A: 0xff}

	weightless := styleAt(20)
	weightless.Weight = 0

	cases := []struct {
		name     string
		style    tokens.TextStyle
		fallback font.Weight
		align    text.Alignment
	}{
		{"centred at a stated weight", styleAt(20), font.Normal, text.Middle},
		{"centred at a fallback weight", weightless, font.SemiBold, text.Middle},
		{"ended at a stated weight", styleAt(20), font.Normal, text.End},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var recipe op.Ops
			g := gtx(&recipe, 200)
			g.Constraints.Min.X = 200
			rec := op.Record(g.Ops)
			paint.ColorOp{Color: fg}.Add(g.Ops)
			material := rec.Stop()
			wl := typeset.Label(c.style, 1)
			wl.Alignment = c.align
			want := typeset.Layout(g, sh, wl, typeset.Font(c.style, c.fallback),
				unit.Sp(c.style.Size), specimen, material)

			var own op.Ops
			h := gtx(&own, 200)
			h.Constraints.Min.X = 200
			got := typeset.TextAligned(h, sh, specimen, c.style, fg, 1, c.fallback, c.align)
			if got != want {
				t.Errorf("TextAligned = %+v, want the recipe's %+v", got, want)
			}
		})
	}
}

func TestTextAlignedAtStartIsTextWeight(t *testing.T) {
	sh := pinned()
	fg := color.NRGBA{A: 0xff}
	style := styleAt(20)

	var ops op.Ops
	g := gtx(&ops, 200)
	g.Constraints.Min.X = 200
	want := typeset.TextWeight(g, sh, specimen, style, fg, 1, font.Bold)

	var own op.Ops
	h := gtx(&own, 200)
	h.Constraints.Min.X = 200
	if got := typeset.TextAligned(h, sh, specimen, style, fg, 1, font.Bold, text.Start); got != want {
		t.Errorf("TextAligned at text.Start = %+v, want TextWeight's %+v", got, want)
	}
}

func TestLineWidthIsTheTextsOwnWidth(t *testing.T) {
	sh := pinned()
	style := styleAt(20)
	long := strings.Repeat(specimen+" ", 4)

	for _, txt := range []string{specimen, long} {
		var recipe op.Ops
		g := gtx(&recipe, 1<<20)
		want := typeset.Layout(g, sh, typeset.Label(style, 1), typeset.Font(style, font.Normal),
			unit.Sp(style.Size), txt, op.CallOp{}).Size.X

		for _, maxX := range []int{1 << 20, 60} {
			var own op.Ops
			h := gtx(&own, maxX)
			h.Constraints.Min = image.Pt(maxX, 400)
			if got := typeset.LineWidth(h, sh, txt, style, font.Normal); got != want {
				t.Errorf("LineWidth at Max.X %d = %d px, want the explicit measurement's %d", maxX, got, want)
			}
		}
	}
}

func TestLineWidthSpendsTheFallbackWeight(t *testing.T) {
	sh := pinned()
	var ops op.Ops
	g := gtx(&ops, 1<<20)

	weightless := styleAt(20)
	weightless.Weight = 0
	normal := typeset.LineWidth(g, sh, specimen, weightless, font.Normal)
	if semi := typeset.LineWidth(g, sh, specimen, weightless, font.SemiBold); semi <= normal {
		t.Errorf("LineWidth at a SemiBold fallback = %d px, want wider than Normal's %d", semi, normal)
	}

	stated := styleAt(20) // SystemFont states Regular
	if got, want := typeset.LineWidth(g, sh, specimen, stated, font.Bold), typeset.LineWidth(g, sh, specimen, stated, font.Normal); got != want {
		t.Errorf("LineWidth at a Bold fallback = %d px, want the role's own weight %d", got, want)
	}
}

// The line box is the role's line height, or the face's drawn height where
// Roboto draws the line taller.
func TestSectionHeadingRolesAreDrawnAtTheirRows(t *testing.T) {
	typ := tokens.DefaultTypography
	sh := pinned()
	for _, r := range []struct {
		name  string
		style tokens.TextStyle
	}{
		{"SectionHeading", typ.SectionHeading},
		{"SmallSectionHeading", typ.SmallSectionHeading},
	} {
		var ops op.Ops
		g := gtx(&ops, 1<<20)
		floor := r.style
		floor.LineHeight = 1
		want := max(int(r.style.LineHeight), measure(t, g, sh, floor, specimen))
		if got := measure(t, g, sh, r.style, specimen); got != want {
			t.Errorf("%s: drawn line box %d px, want %d: the role's line height %v or the face's drawn height", r.name, got, want, r.style.LineHeight)
		}
		if got := typeset.Font(r.style, font.Normal).Weight; got != tokens.FontWeight(r.style.Weight) {
			t.Errorf("%s: drawn at font weight %v, want the role's %v", r.name, got, tokens.FontWeight(r.style.Weight))
		}
		drawn := typeset.LineWidth(g, sh, specimen, r.style, font.Normal)
		regular := r.style
		regular.Weight = tokens.WeightRegular
		if w := typeset.LineWidth(g, sh, specimen, regular, font.Normal); drawn <= w {
			t.Errorf("%s: drawn %d px wide, want wider than the regular face's %d", r.name, drawn, w)
		}
		larger := r.style
		larger.Size++
		if w := typeset.LineWidth(g, sh, specimen, larger, font.Normal); drawn >= w {
			t.Errorf("%s: drawn %d px wide at %v dp, want narrower than %d px at %v dp", r.name, drawn, r.style.Size, w, larger.Size)
		}
	}
}
