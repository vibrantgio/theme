package tokens

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"sync"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"github.com/vibrantgio/font/roboto"
	"github.com/vibrantgio/font/roboto/regular/bold"
	"github.com/vibrantgio/font/roboto/regular/normal"
	"github.com/vibrantgio/font/robotomono"
	mononormal "github.com/vibrantgio/font/robotomono/regular/normal"

	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/internal/widen"
)

// In em, in total over the two sides of each stem of Roboto Regular upright;
// zero is the face as shipped, and a negative value makes the stems narrower.
// No advance changes, so a text's width does not follow its stem weight.
// Roboto Bold upright and Roboto Mono Regular upright have stem weights of
// their own, under [StemFont]. The other Roboto and Roboto Mono faces draw as
// shipped at every stem weight.
type StemWeight float32

// In px at 1x, as stored, for text darker than its fill and for text lighter
// than it. The rows at 10 to 13 pt are MEASURED in the reference's section
// "What the platform's small text measures at 1x", from Finder's file names.
// The 28 pt row is MEASURED in the reference's section "What the stem
// measures at the title sizes and at mid contrast", from Mail's empty-state
// line in the tertiary label colour. The contrast between the text and its
// fill does not move the platform's stem, so one row holds for every colour
// at its size.
var platformStems = []struct {
	size            float64
	darker, lighter float64
}{
	{10, 0.97, 1.16},
	{11, 1.06, 1.29},
	{12, 1.17, 1.40},
	{13, 1.26, 1.52},
	{28, 2.15, 2.44},
}

// Above 13 pt the line through the 13 pt and 28 pt rows is DERIVED: no stored
// capture checks a size between the two, and the line gives about 1.08 px at
// 10 pt where 0.97 px is measured, so it holds above 13 pt only.
func platformStem(size float64, lighter bool) float64 {
	at := func(i int) float64 {
		if lighter {
			return platformStems[i].lighter
		}
		return platformStems[i].darker
	}
	if size <= platformStems[0].size {
		return at(0) * size / platformStems[0].size
	}
	i := 1
	for i < len(platformStems)-1 && size > platformStems[i].size {
		i++
	}
	s0, s1 := platformStems[i-1].size, platformStems[i].size
	return at(i-1) + (size-s0)*(at(i)-at(i-1))/(s1-s0)
}

// In em: the reference reads the library's dark lines linearised at 0.0907 em
// at every size, in its section "What the stem measures at the title sizes
// and at mid contrast".
const shippedStem = 0.0907

// Text whose stem weight falls outside the held steps draws at the nearest
// end. The ends hold the platform's stem from 8 pt to about 40 pt for every
// colour on its fill.
const (
	stemStep    = 0.005
	stemStepMin = -3
	stemStepMax = 8
)

// The bar amount is in em, in total over the two sides of each horizontal
// stroke of Roboto Regular upright. Only text darker than its fill draws with
// it: text lighter than its fill at 8 pt and above has a step of 5 or less,
// because its blend correction is not negative, and the faces at those steps
// also draw lighter text. The amount is MEASURED from the crossbar of an e in
// the label colour on controlBackground, read as stored over four vertical
// offsets: at 13 pt and step 6 it reads the platform's 1.02 px at 0.027 em,
// and at 10 pt and step 7 the 13 pt row's em at 0.0275 em. Each side of the
// stroke grows 0.18 px at 13 pt and 0.14 px at 10 pt, so the cap height and
// the x-height move up by less than a quarter of a pixel row.
const (
	barStepMin = 6
	barAmount  = 0.027
)

func barAmountAt(k int) float64 {
	if k >= barStepMin {
		return barAmount
	}
	return 0
}

// In px at 1x. A stem drawn narrower than 1 px covers at most its own width
// of any pixel, so its darkest pixel stays under the text colour at every
// offset, and the platform's lighter text at 10 pt reaches the text colour.
// Measured as stored, Roboto in the dark scheme's label colour on its control
// background at 10 pt reaches 95 % of the way to the text colour drawn at
// 0.907 px, and 94 % drawn at 0.882 px.
const minDrawnStem = 0.9

// The result is the amount, in px, by which a straight stem in fg on fill
// reads wider as stored than its drawn width. Gio blends the text onto its
// fill in linear light, and the platform blends in encoded sRGB. It is
// negative for text darker than its fill and positive for text lighter than
// it, and it grows with the contrast between them. The model gives the stored
// stems of the library's goldens to 0.03 px, read the way the reference reads
// them, for the label colour and the secondary label colour in both schemes
// and for white on the accent.
func blendCorrection(fg, fill color.NRGBA) float64 {
	key := [2]color.NRGBA{fg, fill}
	if v, ok := blendCorrections.Load(key); ok {
		return v.(float64)
	}
	f := [3]uint8{fill.R, fill.G, fill.B}
	t := [3]uint8{fg.R, fg.G, fg.B}
	const samples = 64
	sum, channels := 0.0, 0
	for c := range 3 {
		if f[c] == t[c] {
			continue
		}
		channels++
		ef, et := float64(f[c])/255, float64(t[c])/255
		lf, lt := vgcolor.LinearFromSRGB(ef), vgcolor.LinearFromSRGB(et)
		for k := range samples {
			a := (float64(k) + 0.5) / samples
			stored := (ef - vgcolor.SRGBFromLinear(lf+(lt-lf)*a)) / (ef - et)
			sum += stored - a
		}
	}
	v := 0.0
	if channels > 0 {
		v = 2 * sum / float64(channels*samples)
	}
	blendCorrections.Store(key, v)
	return v
}

var blendCorrections sync.Map

// fg is flattened onto fill first, so a translucent label colour compares as
// it is drawn, and fill is taken as opaque. The platform's stem follows the
// size and whether the text is darker or lighter than its fill, and not the
// contrast between them; the library's stem as stored also moves with the
// contrast, because Gio blends in linear light.
func TextStemWeight(size float32, fg, fill color.NRGBA) StemWeight {
	return StemWeight(stemStepOf(size, fg, fill)) * stemStep
}

func stemStepOf(size float32, fg, fill color.NRGBA) int {
	return min(max(neededStemStep(size, fg, fill), stemStepMin), stemStepMax)
}

func neededStemStep(size float32, fg, fill color.NRGBA) int {
	if size <= 0 {
		return 0
	}
	fill.A = 0xff
	fg = vgcolor.Flatten(fg, fill)
	lighter := vgcolor.RelativeLuminance(fg) >= vgcolor.RelativeLuminance(fill)
	s := float64(size)
	w := (platformStem(s, lighter)-blendCorrection(fg, fill))/s - shippedStem
	return max(int(math.Round(w/stemStep)), int(math.Ceil((minDrawnStem/s-shippedStem)/stemStep)))
}

// In px at 1x, as stored. Roboto ships no semibold face, and go-text takes
// the next heavier face for a weight over 500, so weight 600 and weight 700
// both draw Roboto Bold. The platform draws the two weights apart, so the
// font's weight, and not the face it draws, selects the rows. The reference's
// section "What the stem measures for the semibold, bold and monospaced
// faces" holds them:
//
//   - Weight 600 at 13 pt is System Settings' group title, MEASURED.
//   - Weight 600 at 11 pt is Mail's sidebar section heading, MEASURED. It is
//     the same in both schemes.
//   - Weight 700 at 13 pt is TextEdit's light window title, MEASURED. No
//     stored capture holds bold text lighter than its fill whose weight is
//     read, so lighter text at weight 700 has no row.
var boldStems = map[font.Weight][]boldStemRow{
	font.SemiBold: {{size: 11, darker: 1.52, lighter: 1.52, hasLighter: true}, {size: 13, darker: 1.73, lighter: 1.99, hasLighter: true}},
	font.Bold:     {{size: 13, darker: 2.02}},
}

type boldStemRow struct {
	size            float64
	darker, lighter float64
	hasLighter      bool
}

// The result is in px at 1x. It reports false for a weight or a side of the
// fill with no row.
func boldPlatformStem(w font.Weight, size float64, lighter bool) (float64, bool) {
	rows := boldStems[w]
	if len(rows) == 0 || lighter && !rows[0].hasLighter {
		return 0, false
	}
	at := func(i int) float64 {
		if lighter {
			return rows[i].lighter
		}
		return rows[i].darker
	}
	last := len(rows) - 1
	switch {
	case size <= rows[0].size:
		return at(0) * size / rows[0].size, true
	case size >= rows[last].size:
		return at(last) * size / rows[last].size, true
	}
	i := 1
	for size > rows[i].size {
		i++
	}
	s0, s1 := rows[i-1].size, rows[i].size
	return at(i-1) + (size-s0)*(at(i)-at(i-1))/(s1-s0), true
}

// In em, MEASURED from its l, n and i rendered at 1000 px by FreeType.
const shippedBoldStem = 0.141

// Each target is in the text colour and on the fill its platform row is
// measured on.
func boldTargets() []boldTarget {
	t := DefaultTypography
	var out []boldTarget
	for _, p := range []PlatformColors{PlatformLight, PlatformDark} {
		out = append(out,
			boldTarget{t.SectionHeading, p.Label, p.WindowBackground},
			boldTarget{t.Headline, p.Label, p.WindowBackground},
			boldTarget{t.SmallSectionHeading, p.SecondaryLabel, p.SidebarMaterial},
		)
	}
	return out
}

type boldTarget struct {
	role     TextStyle
	fg, fill color.NRGBA
}

// Each held face takes about 3.1 MB in both shapers, so the shaper holds no
// other step.
var boldSteps = func() []int {
	held := []int{0}
	for _, tg := range boldTargets() {
		k := boldStepFor(FontWeight(tg.role.Weight), tg.role.Size, tg.fg, tg.fill)
		if !slices.Contains(held, k) {
			held = append(held, k)
		}
	}
	slices.Sort(held)
	return held
}()

// Text with no platform row has the step zero.
func boldStepFor(w font.Weight, size float32, fg, fill color.NRGBA) int {
	if size <= 0 {
		return 0
	}
	fill.A = 0xff
	fg = vgcolor.Flatten(fg, fill)
	lighter := vgcolor.RelativeLuminance(fg) >= vgcolor.RelativeLuminance(fill)
	s := float64(size)
	stem, ok := boldPlatformStem(w, s, lighter)
	if !ok {
		return 0
	}
	return int(math.Round(((stem-blendCorrection(fg, fill))/s - shippedBoldStem) / stemStep))
}

// Bold text in a role with no target, as bold text in reading text and the
// document headings, draws at the held step nearest its own.
func boldStepOf(w font.Weight, size float32, fg, fill color.NRGBA) int {
	return nearestHeld(boldSteps, boldStepFor(w, size, fg, fill))
}

func abs(k int) int {
	if k < 0 {
		return -k
	}
	return k
}

// In em. The reference's section "What the stem measures for the semibold,
// bold and monospaced faces" holds the rows, MEASURED from TextEdit's 11 pt
// plain-text body: 1.11 px in black on white and 1.34 px in white on the dark
// window. No stored capture holds monospaced text at another size. The
// platform's regular face keeps one stem em from 10 to 13 pt, so the library
// keeps the monospaced em at every size. At the Code role's 13 pt the stem is
// DERIVED: 1.31 px and 1.59 px.
const (
	monoStemDarker  = 0.101
	monoStemLighter = 0.122
)

// In em, MEASURED from its l, n and i rendered at 1000 px by FreeType.
const shippedMonoStem = 0.090

// The label colour on the window, and the text colour on the fill of a fenced
// code block and of an inline code span. That fill is the alternating content
// background over the text background.
func monoTargets() []monoTarget {
	var out []monoTarget
	for _, p := range []PlatformColors{PlatformLight, PlatformDark} {
		fence := vgcolor.Flatten(p.AlternatingContentBackground, p.TextBackground)
		out = append(out,
			monoTarget{p.Label, p.WindowBackground},
			monoTarget{p.Text, fence},
		)
	}
	return out
}

type monoTarget struct {
	fg, fill color.NRGBA
}

// Each held face takes heap in both shapers, so the shaper holds no other
// step.
var monoSteps = func() []int {
	held := []int{0}
	for _, tg := range monoTargets() {
		k := monoStepFor(DefaultTypography.Code.Size, tg.fg, tg.fill)
		if !slices.Contains(held, k) {
			held = append(held, k)
		}
	}
	slices.Sort(held)
	return held
}()

func monoStepFor(size float32, fg, fill color.NRGBA) int {
	if size <= 0 {
		return 0
	}
	fill.A = 0xff
	fg = vgcolor.Flatten(fg, fill)
	em := monoStemDarker
	if vgcolor.RelativeLuminance(fg) >= vgcolor.RelativeLuminance(fill) {
		em = monoStemLighter
	}
	s := float64(size)
	return int(math.Round(((em*s-blendCorrection(fg, fill))/s - shippedMonoStem) / stemStep))
}

// Code in a colour or on a fill with no target, as highlighted code, draws at
// the held step nearest its own.
func monoStepOf(size float32, fg, fill color.NRGBA) int {
	return nearestHeld(monoSteps, monoStepFor(size, fg, fill))
}

func nearestHeld(held []int, k int) int {
	best := 0
	for _, h := range held {
		if d, bd := abs(h-k), abs(best-k); d < bd || d == bd && abs(h) < abs(best) {
			best = h
		}
	}
	return best
}

// Roboto Mono ships Regular and Bold, and go-text takes Bold for a weight
// over 500 only.
func drawsMonoRegular(f font.Font) bool {
	return f.Typeface == robotomono.RegularNormal.Typeface && f.Style == font.Regular && f.Weight < font.SemiBold
}

// The key is for the stem weight k × stemStep. It is the shaper's key and not
// a typeface, as for [stemTypeface].
func monoTypeface(k int) font.Typeface {
	return font.Typeface(fmt.Sprintf("Roboto Mono Stem %+d", k))
}

func drawsBold(f font.Font) bool {
	return f.Style == font.Regular && (f.Weight == font.SemiBold || f.Weight == font.Bold)
}

// The key is for the stem weight k × stemStep. It is the shaper's key and not
// a typeface. No caller chooses it, [Typography.Faces] does not hold it, and
// no text on screen names it: only [StemFont] sets it. The family "Roboto"
// holds the faces as shipped, which is the stem weight zero.
func stemTypeface(k int) font.Typeface {
	return font.Typeface(fmt.Sprintf("Roboto Stem %+d", k))
}

// The shapers of [Typography] hold every family.
//
// The empty typeface is the collection's default family, its first faces. A
// collection that starts with another family must name Roboto in its roles,
// or its text draws in Roboto.
func StemFont(f font.Font, size float32, fg, fill color.NRGBA) font.Font {
	if drawsMonoRegular(f) {
		if k := monoStepOf(size, fg, fill); k != 0 {
			f.Typeface = monoTypeface(k)
		}
		return f
	}
	if f.Typeface != roboto.RegularNormal.Typeface && f.Typeface != "" {
		return f
	}
	k := 0
	if drawsBold(f) {
		k = boldStepOf(f.Weight, size, fg, fill)
	} else {
		k = stemStepOf(size, fg, fill)
	}
	if k != 0 {
		f.Typeface = stemTypeface(k)
	}
	return f
}

func (p PlatformColors) Dark() bool {
	return int(p.Label.R)+int(p.Label.G)+int(p.Label.B) > 3*127
}

// Gio's text.NewShaper reads every face of its collection when it builds the
// shaper, so the first shaper of a process builds every widened face.
func stemFaces(faces []font.FontFace) []font.FontFace {
	steps := heldSteps()
	out := make([]font.FontFace, 0, len(faces)*(len(steps)+1))
	out = append(out, faces...)
	for _, k := range steps {
		for _, f := range faces {
			if f.Font.Typeface != roboto.RegularNormal.Typeface {
				continue
			}
			switch {
			case f.Font == roboto.RegularNormal && k >= stemStepMin && k <= stemStepMax:
				f.Face = stemFace(normal.TTF, k, barAmountAt(k))
			case f.Font == roboto.RegularBold && slices.Contains(boldSteps, k):
				f.Face = stemFace(bold.TTF, k, 0)
			}
			f.Font.Typeface = stemTypeface(k)
			out = append(out, f)
		}
	}
	for _, k := range monoSteps {
		if k == 0 {
			continue
		}
		for _, f := range faces {
			if f.Font.Typeface != robotomono.RegularNormal.Typeface {
				continue
			}
			if f.Font == robotomono.RegularNormal {
				f.Face = stemFace(mononormal.TTF, k, 0)
			}
			f.Font.Typeface = monoTypeface(k)
			out = append(out, f)
		}
	}
	return out
}

func heldSteps() []int {
	var steps []int
	for k := stemStepMin; k <= stemStepMax; k++ {
		if k != 0 {
			steps = append(steps, k)
		}
	}
	for _, k := range boldSteps {
		if k != 0 && !slices.Contains(steps, k) {
			steps = append(steps, k)
		}
	}
	slices.Sort(steps)
	return steps
}

type stemFaceKey struct {
	ttf *byte
	k   int
	bar float64
}

var (
	stemFaceMu sync.Mutex
	stemFaceAt = map[stemFaceKey]font.Face{}
)

// The face is at the stem weight k × stemStep, and bar is in em. Each face is
// parsed once per process for each k and each bar.
func stemFace(ttf []byte, k int, bar float64) font.Face {
	stemFaceMu.Lock()
	defer stemFaceMu.Unlock()
	key := stemFaceKey{&ttf[0], k, bar}
	if f, ok := stemFaceAt[key]; ok {
		return f
	}
	w := float64(k) * stemStep
	wide, err := widen.Outward(ttf, w, bar)
	if err != nil {
		panic(fmt.Sprintf("tokens: face at stem weight %v: %v", w, err))
	}
	f, err := opentype.Parse(wide)
	if err != nil {
		panic(fmt.Sprintf("tokens: face at stem weight %v: %v", w, err))
	}
	stemFaceAt[key] = f
	return f
}
