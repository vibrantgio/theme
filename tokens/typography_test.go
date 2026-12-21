package tokens_test

import (
	"reflect"
	"testing"

	"gioui.org/font"
	"gioui.org/text"
	"golang.org/x/image/math/fixed"

	"github.com/vibrantgio/font/notosansmono"
	"github.com/vibrantgio/theme/tokens"
)

func textStyles(typ tokens.Typography) map[string]tokens.TextStyle {
	out := map[string]tokens.TextStyle{}
	v := reflect.ValueOf(typ)
	for i := 0; i < v.NumField(); i++ {
		if !v.Type().Field(i).IsExported() {
			continue
		}
		if s, ok := v.Field(i).Interface().(tokens.TextStyle); ok {
			out[v.Type().Field(i).Name] = s
		}
	}
	return out
}

func TestDefaultTypographyRolesComplete(t *testing.T) {
	roles := textStyles(tokens.DefaultTypography)
	if len(roles) == 0 {
		t.Fatal("Typography has no TextStyle field")
	}
	for name, style := range roles {
		if style.Size <= 0 {
			t.Errorf("%s: zero size", name)
		}
		if style.Weight <= 0 {
			t.Errorf("%s: zero weight", name)
		}
		if style.LineHeight <= 0 {
			t.Errorf("%s: zero line height", name)
		}
	}
}

func TestDefaultTypographyCode(t *testing.T) {
	code, body := tokens.DefaultTypography.Code, tokens.DefaultTypography.Body
	if code.Typeface != "Roboto Mono" {
		t.Errorf("Code.Typeface = %q, want %q", code.Typeface, "Roboto Mono")
	}
	if code.Size != body.Size || code.LineHeight != body.LineHeight || code.Weight != body.Weight {
		t.Errorf("Code metrics = %+v, want Body's %+v on the mono face", code, body)
	}
}

func TestNoRoleHasTracking(t *testing.T) {
	for _, name := range []string{"Tracking", "LetterSpacing"} {
		if _, ok := reflect.TypeOf(tokens.TextStyle{}).FieldByName(name); ok {
			t.Errorf("TextStyle has a %s field; a role adds no tracking", name)
		}
	}
}

// The rows are in the reference's table "The role each style sets"
// (reference/macos/controls.md).
func TestCodeAndDocumentHeadingsTakeTheirReferenceRows(t *testing.T) {
	typ := tokens.DefaultTypography
	rows := []struct {
		name       string
		got        tokens.TextStyle
		typeface   string
		size       float32
		weight     int
		lineHeight float32
	}{
		{"Code", typ.Code, "Roboto Mono", 13, 400, 16},
		{"Document heading 1", typ.DocumentHeadings.Level(1), "Roboto", 20.8, 700, 24},
		{"Document heading 2", typ.DocumentHeadings.Level(2), "Roboto", 18.2, 700, 22},
		{"Document heading 3", typ.DocumentHeadings.Level(3), "Roboto", 16.25, 700, 19},
		{"Document heading 4", typ.DocumentHeadings.Level(4), "Roboto", 14.625, 700, 17},
		{"Document heading 5", typ.DocumentHeadings.Level(5), "Roboto", 13, 700, 16},
		{"Document heading 6", typ.DocumentHeadings.Level(6), "Roboto", 11.375, 700, 13},
	}
	for _, r := range rows {
		g := r.got
		if g.Typeface != r.typeface || g.Size != r.size || g.Weight != r.weight ||
			g.LineHeight != r.lineHeight {
			t.Errorf("%s = %+v, want %s %g/%d/%g",
				r.name, g, r.typeface, r.size, r.weight, r.lineHeight)
		}
	}
}

// The rows are in the reference's table "The role each style sets"
// (reference/macos/controls.md).
func TestSectionHeadingRolesTakeTheirReferenceRows(t *testing.T) {
	typ := tokens.DefaultTypography
	rows := []struct {
		name       string
		style      tokens.TextStyle
		size       float32
		weight     int
		lineHeight float32
	}{
		{"SectionHeading", typ.SectionHeading, 13, 600, typ.SystemFont.LineHeight},
		{"SmallSectionHeading", typ.SmallSectionHeading, 11, 600, typ.SmallSystemFont.LineHeight},
	}
	for _, r := range rows {
		s := r.style
		if s.Size != r.size || s.Weight != r.weight || s.LineHeight != r.lineHeight {
			t.Errorf("%s = size %v, weight %d, line height %v; want %v, %d, %v",
				r.name, s.Size, s.Weight, s.LineHeight, r.size, r.weight, r.lineHeight)
		}
		if s.Typeface != typ.Body.Typeface {
			t.Errorf("%s.Typeface = %q, want the type set's %q", r.name, s.Typeface, typ.Body.Typeface)
		}
	}
}

// The rows are what AppKit reports on macOS 26.5.2.
func TestPlatformTextStyleRolesTakeTheirRecordedRows(t *testing.T) {
	typ := tokens.DefaultTypography
	rows := []struct {
		name       string
		style      tokens.TextStyle
		size       float32
		weight     int
		lineHeight float32
	}{
		{"LargeTitle", typ.LargeTitle, 26, 400, 32},
		{"Title1", typ.Title1, 22, 400, 26},
		{"Title2", typ.Title2, 17, 400, 22},
		{"Title3", typ.Title3, 15, 400, 20},
		{"Headline", typ.Headline, 13, 700, 16},
		{"Subheadline", typ.Subheadline, 11, 400, 14},
		{"Body", typ.Body, 13, 400, 16},
		{"Callout", typ.Callout, 12, 400, 15},
		{"Footnote", typ.Footnote, 10, 400, 13},
		{"Caption1", typ.Caption1, 10, 400, 13},
		{"Caption2", typ.Caption2, 10, 510, 13},
		{"SystemFont", typ.SystemFont, 13, 400, 16},
		{"SmallSystemFont", typ.SmallSystemFont, 11, 400, 13},
		{"EmptyStateLine", typ.EmptyStateLine, 28, 400, 33},
	}
	for _, r := range rows {
		s := r.style
		if s.Size != r.size || s.Weight != r.weight || s.LineHeight != r.lineHeight {
			t.Errorf("%s = size %v, weight %d, line height %v; want %v, %d, %v",
				r.name, s.Size, s.Weight, s.LineHeight, r.size, r.weight, r.lineHeight)
		}
		if s.Typeface != typ.Body.Typeface {
			t.Errorf("%s.Typeface = %q, want the type set's %q", r.name, s.Typeface, typ.Body.Typeface)
		}
	}
}

// A zero stop would silently fall back to the shaper's defaults on a prose
// surface.
func TestDocumentHeadingScaleIsComplete(t *testing.T) {
	for level := 1; level <= 6; level++ {
		style := tokens.DefaultTypography.DocumentHeadings.Level(level)
		if style.Typeface == "" {
			t.Errorf("level %d: no typeface", level)
		}
		if style.Size <= 0 {
			t.Errorf("level %d: zero size", level)
		}
		if style.Weight <= 0 {
			t.Errorf("level %d: zero weight", level)
		}
		if style.LineHeight <= 0 {
			t.Errorf("level %d: zero line height", level)
		}
	}
}

func TestDocumentHeadingScaleProportions(t *testing.T) {
	body := tokens.DefaultTypography.Body.Size
	want := []struct {
		level int
		ratio float32
	}{
		{1, 1.6}, {2, 1.4}, {3, 1.25}, {4, 1.125}, {5, 1.0}, {6, 0.875},
	}
	for _, w := range want {
		got := tokens.DefaultTypography.DocumentHeadings.Level(w.level).Size / body
		if diff := got - w.ratio; diff > 0.02 || diff < -0.02 {
			t.Errorf("level %d sets at %.3f times the %g dp body, want %.3f",
				w.level, got, body, w.ratio)
		}
	}
}

// Adjacent levels a reader cannot rank are the complaint the scale exists to
// answer.
func TestDocumentHeadingScaleStepsEvenly(t *testing.T) {
	scale := tokens.DefaultTypography.DocumentHeadings
	var steps []float32
	for level := 2; level <= 6; level++ {
		above, here := scale.Level(level-1).Size, scale.Level(level).Size
		if here >= above {
			t.Fatalf("level %d sets at %g dp against level %d's %g; the scale must fall",
				level, here, level-1, above)
		}
		steps = append(steps, above/here)
	}
	for i, step := range steps {
		if step < 1.10 {
			t.Errorf("levels %d and %d differ by only %.3f; adjacent levels must be tellable apart",
				i+1, i+2, step)
		}
		if step > 1.20 {
			t.Errorf("levels %d and %d differ by %.3f; a step that wide crowds the levels below it",
				i+1, i+2, step)
		}
	}
}

func TestDocumentHeadingScaleIsBoldThroughout(t *testing.T) {
	for level := 1; level <= 6; level++ {
		if got := tokens.DefaultTypography.DocumentHeadings.Level(level).Weight; got != tokens.WeightBold {
			t.Errorf("level %d is weight %d, want the bold %d", level, got, tokens.WeightBold)
		}
	}
}

func TestDocumentHeadingScaleLevelAddressesTheIndex(t *testing.T) {
	scale := tokens.DefaultTypography.DocumentHeadings
	for level := 1; level <= 6; level++ {
		if got, want := scale.Level(level), scale[level-1]; got != want {
			t.Errorf("Level(%d) = %+v, want index %d's %+v", level, got, level-1, want)
		}
	}
	for _, level := range []int{-1, 0, 7} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Level(%d) returned instead of panicking", level)
				}
			}()
			scale.Level(level)
		}()
	}
}

// With system fonts off, only the Roboto collection can answer, so glyphs
// coming back prove Roboto resolved. Roboto has no semibold face, so the
// section headings' 600 shapes to the bold face's advance.
func TestDefaultShaperResolvesRobotoEveryWeight(t *testing.T) {
	typ := tokens.DefaultTypography
	weights := map[int]bool{tokens.WeightMedium: true}
	// Only the CSS weight steps: Caption2's recorded 510 shapes to the
	// medium face and would make two weights share one advance.
	for _, style := range textStyles(typ) {
		switch style.Weight {
		case tokens.WeightRegular, tokens.WeightMedium, tokens.WeightSemibold, tokens.WeightBold:
			weights[style.Weight] = true
		}
	}
	for _, style := range typ.DocumentHeadings {
		weights[style.Weight] = true
	}
	for _, w := range []int{tokens.WeightRegular, tokens.WeightSemibold, tokens.WeightBold} {
		if !weights[w] {
			t.Fatalf("default typography names weights %v, want %d among them", weights, w)
		}
	}

	shaper := typ.DeterministicShaper()

	advances := map[int]fixed.Int26_6{}
	for weight := range weights {
		shaper.LayoutString(text.Parameters{
			Font:     font.Font{Typeface: "Roboto", Weight: tokens.FontWeight(weight)},
			PxPerEm:  fixed.I(16),
			MaxWidth: 10000,
		}, "Weights of the world, unite")
		var advance fixed.Int26_6
		glyphs := 0
		for g, ok := shaper.NextGlyph(); ok; g, ok = shaper.NextGlyph() {
			advance += g.Advance
			glyphs++
		}
		if glyphs == 0 {
			t.Errorf("weight %d: no glyphs shaped; Roboto did not resolve", weight)
		}
		advances[weight] = advance
	}
	pairs := []struct{ a, b int }{
		{tokens.WeightRegular, tokens.WeightMedium},
		{tokens.WeightMedium, tokens.WeightBold},
		{tokens.WeightRegular, tokens.WeightBold},
	}
	for _, p := range pairs {
		if advances[p.a] == advances[p.b] {
			t.Errorf("weights %d and %d shaped to identical advances (%v); "+
				"one likely fell back to the other's face", p.a, p.b, advances[p.a])
		}
	}
	if advances[tokens.WeightSemibold] != advances[tokens.WeightBold] {
		t.Errorf("weight %d shaped to %v and bold to %v; Roboto has no semibold face, so 600 shapes to the bold face",
			tokens.WeightSemibold, advances[tokens.WeightSemibold], advances[tokens.WeightBold])
	}
}

// A Gio GlyphID packs the face index the glyph resolved to, so identical
// strings shaped by different faces yield different ID sequences.
func shapeRun(t *testing.T, f font.Font) (fixed.Int26_6, []text.GlyphID) {
	t.Helper()
	shaper := tokens.DefaultTypography.DeterministicShaper()
	shaper.LayoutString(text.Parameters{
		Font:     f,
		PxPerEm:  fixed.I(16),
		MaxWidth: 100000,
	}, "wiiim... {mono[0] != prose}")
	var advance fixed.Int26_6
	var ids []text.GlyphID
	for g, ok := shaper.NextGlyph(); ok; g, ok = shaper.NextGlyph() {
		advance += g.Advance
		ids = append(ids, g.ID)
	}
	if len(ids) == 0 {
		t.Fatalf("font %+v: no glyphs shaped; the face did not resolve", f)
	}
	return advance, ids
}

func idsEqual(a, b []text.GlyphID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// System fonts are off, so glyphs coming back prove the collection resolved
// the request. A mono italic keeps the upright's fixed pitch, so the glyph
// IDs and not the advances tell the four faces apart.
func TestDefaultShaperResolvesRobotoMono(t *testing.T) {
	combos := []struct {
		name string
		font font.Font
	}{
		{"regular-normal", font.Font{Typeface: "Roboto Mono", Style: font.Regular, Weight: font.Normal}},
		{"regular-bold", font.Font{Typeface: "Roboto Mono", Style: font.Regular, Weight: font.Bold}},
		{"italic-normal", font.Font{Typeface: "Roboto Mono", Style: font.Italic, Weight: font.Normal}},
		{"italic-bold", font.Font{Typeface: "Roboto Mono", Style: font.Italic, Weight: font.Bold}},
	}
	ids := map[string][]text.GlyphID{}
	for _, c := range combos {
		monoAdvance, monoIDs := shapeRun(t, c.font)
		ids[c.name] = monoIDs

		// The same string in proportional Roboto at the same weight and style
		// must measure differently: 'w', 'i', 'm', '.' collapse to one width
		// only under the mono face.
		robotoAdvance, _ := shapeRun(t, font.Font{Typeface: "Roboto", Style: c.font.Style, Weight: c.font.Weight})
		if monoAdvance == robotoAdvance {
			t.Errorf("%s: mono advance %v equals proportional Roboto's; %q likely fell back to Roboto",
				c.name, monoAdvance, c.font.Typeface)
		}
	}
	for i, a := range combos {
		for _, b := range combos[i+1:] {
			if idsEqual(ids[a.name], ids[b.name]) {
				t.Errorf("%s and %s shaped to identical glyph IDs; the two requests collapsed onto one face",
					a.name, b.name)
			}
		}
	}
}

// Roboto and Roboto Mono do not hold these characters. No golden draws them:
// the face that serves them is machine-dependent under the default shaper.
var symbolProbes = []struct {
	name string
	r    rune
}{
	{"down arrow", '↓'},
	{"right arrow", '→'},
	{"left-right arrow", '↔'},
	{"double right arrow", '⇒'},
	{"box drawing light horizontal", '─'},
	{"box drawing light vertical", '│'},
	{"box drawing light down and right", '┌'},
	{"full block", '█'},
	{"black circle", '●'},
	{"element of", '∈'},
	{"circled plus", '⊕'},
}

// Roboto itself carries ≠ ≤ ≈ ∞ − × · … ° ± — measured, not assumed — so
// those are not probes: they resolve with the collection pinned and prove
// nothing about fallback.

// Glyph ID 0 is .notdef, the missing-glyph box: a shaper that found no face
// for a rune still returns a glyph. A Gio GlyphID holds the glyph ID in its
// low 32 bits, see newGlyphID in gioui.org/text.
func resolvedGlyph(t *testing.T, shaper *text.Shaper, r rune) (gid uint32, faceIdx int) {
	t.Helper()
	shaper.LayoutString(text.Parameters{
		Font:     font.Font{Typeface: "Roboto"},
		PxPerEm:  fixed.I(16),
		MaxWidth: 1000,
	}, string(r))
	g, ok := shaper.NextGlyph()
	if !ok {
		t.Fatalf("U+%04X %q: shaper produced no glyph at all", r, r)
	}
	return uint32(g.ID), int(uint64(g.ID) >> 48)
}

// A second configuration that aliased the first would give a golden test the
// system fallback it exists to avoid, and it would pass until the machine
// changed.
func TestShapersAreCachedApart(t *testing.T) {
	// WithFaces() with nothing to add is the copy whose caches are known
	// empty; a plain copy of the package variable may already carry shapers
	// another test in this package built through it.
	typ := tokens.DefaultTypography.WithFaces()

	fallback, pinned := typ.Shaper(), typ.DeterministicShaper()
	if fallback == pinned {
		t.Fatal("Shaper() and DeterministicShaper() returned the same shaper")
	}
	if again := typ.Shaper(); again != fallback {
		t.Error("Shaper() built a second shaper instead of caching the first")
	}
	if again := typ.DeterministicShaper(); again != pinned {
		t.Error("DeterministicShaper() built a second shaper instead of caching the first")
	}

	// Built in the other order, they must still differ: the caches are two
	// fields, not one field plus a flag.
	reversed := tokens.DefaultTypography.WithFaces()
	if reversed.DeterministicShaper() == reversed.Shaper() {
		t.Error("built pinned-first, the two configurations aliased")
	}

	fresh := typ.WithFaces()
	if fresh.Shaper() == fallback || fresh.DeterministicShaper() == pinned {
		t.Error("a copy with cleared caches inherited the original's shapers")
	}

	// The two configurations must also disagree about what they resolve, or
	// they are separate objects doing the same thing. U+2193 is the case.
	if gid, _ := resolvedGlyph(t, pinned, '↓'); gid != 0 {
		t.Error("the pinned shaper resolved U+2193; it is not pinned to the collection")
	}
}

// A cache held in the struct would be written into a local that dies at the
// end of the map function. The copies are made from one source, the way a
// broadcast hands the same value to every subscriber.
func TestShaperCacheSurvivesCopying(t *testing.T) {
	source := tokens.DefaultTypography.WithFaces()

	// Copies taken before the first shaper call: nothing is built yet, which
	// is the emission ordering that would otherwise produce N shapers for N
	// subscribers.
	copies := make([]tokens.Typography, 4)
	for i := range copies {
		copies[i] = source
	}

	want := copies[0].Shaper()
	if want == nil {
		t.Fatal("Shaper() returned nil")
	}
	for i, c := range copies[1:] {
		if got := c.Shaper(); got != want {
			t.Errorf("copy %d built its own fallback shaper; the cache did not survive the copy", i+1)
		}
	}

	// The source itself must see the shaper its copy built — the cache belongs
	// to the value they all came from, not to whichever copy got there first.
	if got := source.Shaper(); got != want {
		t.Error("the source did not see the shaper its copy built")
	}

	if late := source; late.Shaper() != want {
		t.Error("a copy taken after the first call built a second fallback shaper")
	}

	// The same for the pinned configuration, built here in the other order:
	// a copy first, then the source, so neither ordering is special.
	wantPinned := copies[1].DeterministicShaper()
	if wantPinned == nil {
		t.Fatal("DeterministicShaper() returned nil")
	}
	for i, c := range copies {
		if got := c.DeterministicShaper(); got != wantPinned {
			t.Errorf("copy %d built its own pinned shaper; the cache did not survive the copy", i)
		}
	}
	if got := source.DeterministicShaper(); got != wantPinned {
		t.Error("the source did not see the pinned shaper its copy built")
	}

	// The two configurations must stay separate under the shared cache: one
	// holder, still two distinct shapers. Collapsing them would make every
	// golden inherit the system fallback it exists to avoid.
	if want == wantPinned {
		t.Fatal("Shaper() and DeterministicShaper() collapsed to one shaper across copies")
	}
	if gid, _ := resolvedGlyph(t, wantPinned, '↓'); gid != 0 {
		t.Error("the shared pinned shaper resolved U+2193; it is not pinned to the collection")
	}

	// And WithFaces still detaches: a different collection is a different
	// shaper, so its copy must share nothing with the value it came from.
	wide := source.WithFaces(notosansmono.FontFace())
	if wide.Shaper() == want || wide.DeterministicShaper() == wantPinned {
		t.Error("WithFaces handed back the receiver's shapers instead of allocating a fresh cache")
	}
	if source.Shaper() != want || source.DeterministicShaper() != wantPinned {
		t.Error("WithFaces disturbed the receiver's shared cache")
	}
}

func TestDefaultTypographySharesOneShaper(t *testing.T) {
	// Two independent snapshots of the package value, as two components'
	// theme wiring would take them.
	first := tokens.DefaultTypography
	second := tokens.DefaultTypography
	if first.Shaper() != second.Shaper() {
		t.Error("two snapshots of DefaultTypography built two fallback shapers")
	}
	if first.DeterministicShaper() != second.DeterministicShaper() {
		t.Error("two snapshots of DefaultTypography built two pinned shapers")
	}
	if tokens.DefaultTypography.Shaper() != first.Shaper() {
		t.Error("the package value does not share the shaper its snapshots use")
	}
}

// If this test starts passing glyphs back, the deterministic configuration
// has stopped being deterministic and every golden is machine-dependent.
func TestDeterministicShaperPinsTheCollection(t *testing.T) {
	typ := tokens.DefaultTypography
	shaper := typ.DeterministicShaper()
	for _, p := range symbolProbes {
		if gid, faceIdx := resolvedGlyph(t, shaper, p.r); gid != 0 {
			t.Errorf("%s U+%04X: pinned shaper resolved glyph %d on face %d; "+
				"the default collection should not carry it and system fonts should be off",
				p.name, p.r, gid, faceIdx)
		}
	}
	// The control: Latin text the collection does carry must still resolve,
	// or the assertion above would pass on a broken shaper.
	if gid, _ := resolvedGlyph(t, shaper, 'A'); gid == 0 {
		t.Error("pinned shaper failed to resolve 'A' from Roboto")
	}
}

// The import is test-only on purpose: theme must not link 596 KB of symbol
// face into every application that imports tokens.
func TestSymbolFaceResolvesSymbols(t *testing.T) {
	typ := tokens.DefaultTypography.WithFaces(notosansmono.FontFace())
	shaper := typ.DeterministicShaper()

	symbolFace := len(typ.Faces) - 1
	for _, p := range symbolProbes {
		gid, faceIdx := resolvedGlyph(t, shaper, p.r)
		if gid == 0 {
			t.Errorf("%s U+%04X: resolved to .notdef; the symbol face did not serve it", p.name, p.r)
			continue
		}
		if faceIdx != symbolFace {
			t.Errorf("%s U+%04X: resolved on face %d, want the appended symbol face %d",
				p.name, p.r, faceIdx, symbolFace)
		}
	}

	// Appending must not displace the default family: Latin text still comes
	// from Roboto, which is face 0, not from the mono face at the end.
	if _, faceIdx := resolvedGlyph(t, shaper, 'A'); faceIdx != 0 {
		t.Errorf("'A' resolved on face %d, want Roboto at 0; the appended face displaced the default family", faceIdx)
	}
}

// This is the one test here that depends on the host. It separates "system
// fallback is disabled", the defect, from "this host has no fonts to fall
// back to", which is what a scratch container looks like.
func TestDefaultShaperFallsBackToSystemFonts(t *testing.T) {
	// The probe for the host itself: a shaper with no collection at all can
	// only draw what the system provides.
	if gid, _ := resolvedGlyph(t, text.NewShaper(), 'A'); gid == 0 {
		t.Skip("host has no system fonts at all; nothing to fall back to")
	}

	typ := tokens.DefaultTypography
	shaper := typ.Shaper()
	resolved := 0
	for _, p := range symbolProbes {
		if gid, _ := resolvedGlyph(t, shaper, p.r); gid != 0 {
			resolved++
		} else {
			t.Logf("%s U+%04X: not covered by this host's fonts", p.name, p.r)
		}
	}
	if resolved == 0 {
		t.Errorf("the default shaper resolved none of the %d symbol probes on a host that has fonts; "+
			"system fallback is off and every application draws tofu", len(symbolProbes))
	}
	// A host with fonts at all carries a down arrow.
	if gid, faceIdx := resolvedGlyph(t, shaper, '↓'); gid == 0 {
		t.Error("U+2193 ↓ still shapes to the missing-glyph glyph through the default shaper")
	} else if faceIdx < len(typ.Faces) {
		t.Errorf("U+2193 ↓ resolved on face %d, inside the %d-face collection; expected a system face beyond it",
			faceIdx, len(typ.Faces))
	}
}

// A copy that inherited the narrower shaper would append a face and change
// nothing, silently.
func TestWithFacesCopies(t *testing.T) {
	base := tokens.DefaultTypography
	basePinned := base.DeterministicShaper()
	baseFaces := len(base.Faces)

	wide := base.WithFaces(notosansmono.FontFace())
	if len(base.Faces) != baseFaces {
		t.Errorf("receiver's Faces grew to %d from %d; WithFaces mutated it", len(base.Faces), baseFaces)
	}
	if len(wide.Faces) != baseFaces+1 {
		t.Fatalf("copy has %d faces, want %d", len(wide.Faces), baseFaces+1)
	}
	if wide.DeterministicShaper() == basePinned {
		t.Error("the copy handed back the receiver's shaper, built from the narrower collection")
	}
	if base.DeterministicShaper() != basePinned {
		t.Error("WithFaces disturbed the receiver's cached shaper")
	}

	if &base.Faces[0] == &wide.Faces[0] && cap(base.Faces) > baseFaces {
		t.Error("the copy shares the receiver's backing array")
	}

	if plain := base.WithFaces(); len(plain.Faces) != baseFaces {
		t.Errorf("WithFaces() with no faces gave %d faces, want %d", len(plain.Faces), baseFaces)
	}
}

func TestCodeFaceAppliesJetBrainsMono(t *testing.T) {
	def := tokens.DefaultTypography
	got := tokens.CodeFace("JetBrains Mono")
	if got.Code.Typeface != "JetBrains Mono" {
		t.Errorf("Code.Typeface = %q, want %q", got.Code.Typeface, "JetBrains Mono")
	}
	code, body := got.Code, def.Body
	if code.Size != body.Size || code.LineHeight != body.LineHeight || code.Weight != body.Weight {
		t.Errorf("Code metrics = %+v, want Body's %+v on the new face", code, body)
	}
	if len(got.Faces) != len(def.Faces)+4 {
		t.Fatalf("Faces grew to %d, want %d (default plus four JetBrains)", len(got.Faces), len(def.Faces)+4)
	}
	for i, face := range def.Faces {
		if got.Faces[i].Font != face.Font {
			t.Errorf("Faces[%d] = %+v, want the default %+v; Roboto or Roboto Mono was displaced",
				i, got.Faces[i].Font, face.Font)
		}
	}
	for i, face := range got.Faces[len(def.Faces):] {
		if face.Font.Typeface != "JetBrains Mono" {
			t.Errorf("appended Faces[%d] typeface = %q, want %q", i, face.Font.Typeface, "JetBrains Mono")
		}
	}
	if def.Code.Typeface != "Roboto Mono" {
		t.Error("CodeFace mutated DefaultTypography.Code")
	}
	if len(def.Faces) != len(tokens.DefaultTypography.Faces) {
		t.Error("CodeFace mutated DefaultTypography.Faces")
	}
}

// The answer is DefaultTypography itself, so the shared cache is the one
// goldens already pin.
func TestCodeFaceFallsBackToRobotoMono(t *testing.T) {
	def := tokens.DefaultTypography
	for _, name := range []string{"", "Roboto Mono", "Comic Sans", "jetbrains mono"} {
		got := tokens.CodeFace(name)
		if got.Code.Typeface != "Roboto Mono" {
			t.Errorf("CodeFace(%q).Code.Typeface = %q, want Roboto Mono", name, got.Code.Typeface)
		}
		if got.Shaper() != def.Shaper() {
			t.Errorf("CodeFace(%q) built its own shaper; the fallback must be DefaultTypography", name)
		}
		if len(got.Faces) != len(def.Faces) {
			t.Errorf("CodeFace(%q) has %d faces, want the default %d", name, len(got.Faces), len(def.Faces))
		}
	}
}

func TestCodeFaceSharesOneJetBrainsShaper(t *testing.T) {
	first := tokens.CodeFace("JetBrains Mono")
	second := tokens.CodeFace("JetBrains Mono")
	if first.Shaper() != second.Shaper() {
		t.Error("two CodeFace(\"JetBrains Mono\") snapshots built two shapers")
	}
	if first.DeterministicShaper() != second.DeterministicShaper() {
		t.Error("two CodeFace(\"JetBrains Mono\") snapshots built two pinned shapers")
	}
	if first.Shaper() == tokens.DefaultTypography.Shaper() {
		t.Error("JetBrains typography reused DefaultTypography's shaper")
	}
}

func TestWithCodeFaceAppendsJetBrainsToTheReceiver(t *testing.T) {
	base := tokens.DefaultTypography.WithFaces()
	got := base.WithCodeFace("JetBrains Mono")
	if got.Code.Typeface != "JetBrains Mono" {
		t.Errorf("Code.Typeface = %q, want %q", got.Code.Typeface, "JetBrains Mono")
	}
	if len(got.Faces) != len(base.Faces)+4 {
		t.Fatalf("Faces grew to %d, want %d", len(got.Faces), len(base.Faces)+4)
	}
	if base.Code.Typeface != "Roboto Mono" {
		t.Error("WithCodeFace mutated the receiver's Code")
	}
	if len(base.Faces) != len(tokens.DefaultTypography.Faces) {
		t.Error("WithCodeFace mutated the receiver's Faces")
	}
}

func TestIsCodeFaceNamesTheTwoFaces(t *testing.T) {
	for _, name := range []string{"Roboto Mono", "JetBrains Mono"} {
		if !tokens.IsCodeFace(name) {
			t.Errorf("IsCodeFace(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"", "Comic Sans", "jetbrains mono", "Roboto"} {
		if tokens.IsCodeFace(name) {
			t.Errorf("IsCodeFace(%q) = true, want false", name)
		}
	}
}

func TestDefaultShaperResolvesJetBrainsMono(t *testing.T) {
	typ := tokens.CodeFace("JetBrains Mono")
	combos := []struct {
		name string
		font font.Font
	}{
		{"regular-normal", font.Font{Typeface: "JetBrains Mono", Style: font.Regular, Weight: font.Normal}},
		{"regular-bold", font.Font{Typeface: "JetBrains Mono", Style: font.Regular, Weight: font.Bold}},
		{"italic-normal", font.Font{Typeface: "JetBrains Mono", Style: font.Italic, Weight: font.Normal}},
		{"italic-bold", font.Font{Typeface: "JetBrains Mono", Style: font.Italic, Weight: font.Bold}},
	}
	ids := map[string][]text.GlyphID{}
	for _, c := range combos {
		advance, glyphIDs := shapeRunThrough(t, typ, c.font)
		ids[c.name] = glyphIDs
		monoAdvance, _ := shapeRunThrough(t, typ, font.Font{Typeface: "Roboto Mono", Style: c.font.Style, Weight: c.font.Weight})
		if advance == monoAdvance {
			t.Errorf("%s: JetBrains advance %v equals Roboto Mono's; %q likely fell back",
				c.name, advance, c.font.Typeface)
		}
	}
	for i, a := range combos {
		for _, b := range combos[i+1:] {
			if idsEqual(ids[a.name], ids[b.name]) {
				t.Errorf("%s and %s shaped to identical glyph IDs; the two requests collapsed onto one face",
					a.name, b.name)
			}
		}
	}
}

func TestEmojiTypographyResolvesGrin(t *testing.T) {
	typ := tokens.EmojiTypography()
	shaper := typ.DeterministicShaper()
	appended := len(typ.Faces) - 1

	gid, faceIdx := resolvedGlyph(t, shaper, '😀')
	if gid == 0 {
		t.Fatal("😀 resolved to glyph ID 0 (.notdef) on EmojiTypography")
	}
	if faceIdx != appended {
		t.Errorf("😀 resolved on face %d, want the appended emoji face %d", faceIdx, appended)
	}
	if _, faceIdx := resolvedGlyph(t, shaper, 'A'); faceIdx != 0 {
		t.Errorf("'A' resolved on face %d, want Roboto at 0", faceIdx)
	}

	if tofu, _ := resolvedGlyph(t, tokens.DefaultTypography.DeterministicShaper(), '😀'); tofu != 0 {
		t.Errorf("😀 on DefaultTypography.DeterministicShaper resolved to glyph %d, want 0 (tofu control)", tofu)
	}
}

func TestCodeFaceWithEmojiKeepsJetBrainsAndResolvesGrin(t *testing.T) {
	typ := tokens.CodeFace("JetBrains Mono").WithEmoji()
	if typ.Code.Typeface != "JetBrains Mono" {
		t.Errorf("Code.Typeface = %q, want JetBrains Mono", typ.Code.Typeface)
	}
	gid, faceIdx := resolvedGlyph(t, typ.DeterministicShaper(), '😀')
	if gid == 0 {
		t.Fatal("😀 resolved to .notdef after CodeFace.WithEmoji")
	}
	if faceIdx != len(typ.Faces)-1 {
		t.Errorf("😀 resolved on face %d, want the appended emoji face %d", faceIdx, len(typ.Faces)-1)
	}
	if _, faceIdx := resolvedGlyph(t, typ.DeterministicShaper(), 'A'); faceIdx != 0 {
		t.Errorf("'A' resolved on face %d, want Roboto at 0", faceIdx)
	}
}

func TestWithEmojiKeepsTheSharedCache(t *testing.T) {
	live := tokens.EmojiTypography()
	if again := live.WithEmoji(); again.Shaper() != live.Shaper() {
		t.Error("WithEmoji on EmojiTypography allocated a new cache")
	}
	if got := tokens.DefaultTypography.WithEmoji(); got.Shaper() != live.Shaper() {
		t.Error("DefaultTypography.WithEmoji() did not return the EmojiTypography singleton")
	}
	if live.Shaper() == tokens.DefaultTypography.Shaper() {
		t.Error("EmojiTypography reused DefaultTypography's shaper")
	}

	jb := tokens.CodeFace("JetBrains Mono").WithEmoji()
	if again := jb.WithEmoji(); again.Shaper() != jb.Shaper() {
		t.Error("WithEmoji on the JetBrains live value allocated a new cache")
	}
	if second := tokens.CodeFace("JetBrains Mono").WithEmoji(); second.Shaper() != jb.Shaper() {
		t.Error("two CodeFace(\"JetBrains Mono\").WithEmoji() snapshots built two shapers")
	}
}

func shapeRunThrough(t *testing.T, typ tokens.Typography, f font.Font) (fixed.Int26_6, []text.GlyphID) {
	t.Helper()
	shaper := typ.DeterministicShaper()
	shaper.LayoutString(text.Parameters{
		Font:     f,
		PxPerEm:  fixed.I(16),
		MaxWidth: 100000,
	}, "wiiim... {mono[0] != prose}")
	var advance fixed.Int26_6
	var ids []text.GlyphID
	for g, ok := shaper.NextGlyph(); ok; g, ok = shaper.NextGlyph() {
		advance += g.Advance
		ids = append(ids, g.ID)
	}
	if len(ids) == 0 {
		t.Fatalf("font %+v: no glyphs shaped; the face did not resolve", f)
	}
	return advance, ids
}

func TestShapersGiveAWindowAShaperOfItsOwn(t *testing.T) {
	var main, settings tokens.Shapers
	first := settings.Of(tokens.DefaultTypography)
	larger := tokens.DefaultTypography
	larger.Body.Size++
	next := settings.Of(larger)
	if first.DeterministicShaper() != next.DeterministicShaper() {
		t.Error("two theme values of one window give two shapers")
	}
	if src := tokens.DefaultTypography; first.DeterministicShaper() == src.DeterministicShaper() {
		t.Error("the window draws with the shaper of the source")
	}
	if other := main.Of(tokens.DefaultTypography); other.DeterministicShaper() == first.DeterministicShaper() {
		t.Error("two windows draw with one shaper")
	}
	if wider := settings.Of(tokens.DefaultTypography.WithFaces(notosansmono.FontFace())); wider.DeterministicShaper() == first.DeterministicShaper() {
		t.Error("other faces keep the shaper of the earlier faces")
	}
	if next.Body.Size != larger.Body.Size {
		t.Errorf("Of changed the body size to %v, want %v", next.Body.Size, larger.Body.Size)
	}
}
