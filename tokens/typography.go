package tokens

import (
	"fmt"
	"strings"
	"sync"

	"gioui.org/font"
	"gioui.org/text"
	"github.com/vibrantgio/font/jetbrainsmono"
	"github.com/vibrantgio/font/notocoloremoji"
	"github.com/vibrantgio/font/roboto"
	"github.com/vibrantgio/font/robotomono"
)

// The values follow the OpenType/CSS convention where regular is 400, so a
// zero weight always means "unset".
const (
	WeightRegular  = 400
	WeightMedium   = 500
	WeightSemibold = 600
	WeightBold     = 700
)

// gioui.org's font.Weight counts in steps of 100 from regular at 0.
func FontWeight(weight int) font.Weight {
	return font.Weight(weight - WeightRegular)
}

// Size and LineHeight are in dp; Weight is a CSS-style numeric weight where
// regular is 400. A role adds no tracking: the typeface's own spacing sets
// the text.
type TextStyle struct {
	Typeface string
	Weight   int
	Size     float32

	// The whole line box in dp, as CSS line-height means it, not the gap
	// between lines and not a multiplier. widget.Label does not give that, so
	// lay text out through theme/typeset. Zero or a negative value leaves the
	// shaper's own default in place.
	LineHeight float32
}

// Index i holds level i+1. The scale is apart from the title roles, so a
// reading scale can be tuned for reading without a screen's chrome following
// it. Level 1 at about 1.6 × Body is the largest a heading can be while a
// page of prose still reads as one text, and it is where a measurement of
// typeset reading surfaces puts the top of the scale. Below the reading size
// a heading reads as fine print, so level 5 is Body's size. Every stop is
// bold, because by level 5 no size difference is left to separate a heading
// from the paragraph under it. Measured on typeset reading surfaces, headings
// hold a stroke about 1.5 times their body text's, which is the bold face's
// ratio against regular rather than the medium face's.
type DocumentHeadingScale [6]TextStyle

// Any n outside 1–6 is a programming error and panics.
func (s DocumentHeadingScale) Level(n int) TextStyle {
	if n < 1 || n > len(s) {
		panic(fmt.Sprintf("tokens: DocumentHeadingScale.Level(%d): level must be 1–%d", n, len(s)))
	}
	return s[n-1]
}

type Typography struct {
	// In the reference's table "The role each style sets", the grouped box's
	// title row gives 13 pt semibold and the sidebar's section heading row
	// gives 11 pt semibold. Their line heights are the System font row's and
	// the Small system font row's, at the same sizes. Roboto has no semibold
	// face: the shaper draws weight 600 in Roboto's bold face.
	SectionHeading      TextStyle
	SmallSectionHeading TextStyle

	// Each size, weight and line height is read on macOS 26.5.2 from
	// NSFont.preferredFont(forTextStyle:) and NSFont.systemFontSize, with the
	// line height from NSLayoutManager.defaultLineHeight(for:).
	// EmptyStateLine is the system font at 28 pt, the size the platform sets
	// the line of an empty state in.
	LargeTitle      TextStyle
	Title1          TextStyle
	Title2          TextStyle
	Title3          TextStyle
	Headline        TextStyle
	Subheadline     TextStyle
	Body            TextStyle
	Callout         TextStyle
	Footnote        TextStyle
	Caption1        TextStyle
	Caption2        TextStyle
	SystemFont      TextStyle
	SmallSystemFont TextStyle
	EmptyStateLine  TextStyle

	// The platform has no monospaced text style, so Code is a role of the
	// library's own.
	Code TextStyle

	// A screen's own title keeps the title roles.
	DocumentHeadings DocumentHeadingScale

	// Every Typeface a role names must appear in it, or text in that role
	// falls back to whatever face the shaper picks. The first faces are the
	// default family for text that names no typeface. Assigning here has no
	// effect on a shaper that is already built, also one built through
	// another copy: use WithFaces.
	Faces []font.FontFace

	// A pointer because a Typography travels by value through rx emissions: a
	// cache in the struct would die with each copy, and each emission would
	// parse the faces and list the platform's fonts again. WithFaces gives a
	// new cache, because other faces need another shaper.
	shapers *shaperCache
}

// Two fields, because handing back the wrong shaper would make a test's
// pinned faces silently machine-dependent, or an application's text silently
// unresolvable.
type shaperCache struct {
	shaper       *text.Shaper
	pinnedShaper *text.Shaper
}

// The rx goroutines of one window make its cache. The mutex does not make a
// shaper safe on two goroutines.
var shaperMu sync.Mutex

// Callers must hold shaperMu.
func (t *Typography) cache() *shaperCache {
	if t.shapers == nil {
		t.shapers = &shaperCache{}
	}
	return t.shapers
}

// What the platform serves varies by machine, so tests must not use this
// shaper: see DeterministicShaper. The draw site picks the stem family by the
// text against its fill; theme/typeset does it for every text it lays out.
//
// Gio's shaper is not safe on two goroutines: it panics on its internal map.
// Each window lays out on its own goroutine, so a shaper must stay in one
// window. Every copy of a Typography gives the shaper of its source, so a
// second window draws from the Typography that [Shapers.Of] gives, with a
// [Shapers] that only that window uses.
func (t *Typography) Shaper() *text.Shaper {
	shaperMu.Lock()
	defer shaperMu.Unlock()
	c := t.cache()
	if c.shaper == nil {
		c.shaper = text.NewShaper(text.WithCollection(stemFaces(t.Faces)))
	}
	return c.shaper
}

// The zero value is ready. The window makes one Shapers, and only that window
// draws from it.
type Shapers struct {
	from, own *shaperCache
}

// While the faces stay the same, every Typography that s gives shares one
// cache, so the window does not build a shaper at each theme value. Of keys
// the cache on the cache of t: a Typography built as a bare literal has none,
// so derive t from DefaultTypography or WithFaces. The subscribers of one
// window's typography call Of on their own rx goroutines.
func (s *Shapers) Of(t Typography) Typography {
	shaperMu.Lock()
	defer shaperMu.Unlock()
	// A source with another cache has other faces, which need another
	// shaper.
	if src := t.cache(); src != s.from || s.own == nil {
		s.from, s.own = src, &shaperCache{}
	}
	t.shapers = s.own
	return t
}

// Only one window uses it, as with Shaper. A golden never asserts a symbol as
// pixels: the face serving a symbol depends on the machine, so symbol
// coverage is asserted at the glyph level.
func (t *Typography) DeterministicShaper() *text.Shaper {
	shaperMu.Lock()
	defer shaperMu.Unlock()
	c := t.cache()
	if c.pinnedShaper == nil {
		c.pinnedShaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(stemFaces(t.Faces)))
	}
	return c.pinnedShaper
}

// The extra faces go last, so text naming no typeface still resolves to
// Faces[0]'s family. Copying a Typography does not detach its cache, so this
// is the only way to get a second shaper. Call it while wiring, before
// shaping starts, on the goroutine that will do the shaping.
func (t Typography) WithFaces(extra ...font.FontFace) Typography {
	faces := make([]font.FontFace, 0, len(t.Faces)+len(extra))
	faces = append(faces, t.Faces...)
	faces = append(faces, extra...)
	t.Faces = faces
	t.shapers = &shaperCache{}
	return t
}

// Anything else — empty, absent, or a name this package does not ship — is
// Roboto Mono, the default.
const (
	CodeFaceRoboto    = "Roboto Mono"
	CodeFaceJetBrains = "JetBrains Mono"
)

// Empty is not a name: it is the file saying nothing, and the default stands.
func IsCodeFace(name string) bool {
	switch strings.TrimSpace(name) {
	case CodeFaceRoboto, CodeFaceJetBrains:
		return true
	default:
		return false
	}
}

// A brand and a first-frame snapshot share it, so the stream and the opening
// frame cannot disagree. Empty, "Roboto Mono", and any unknown name return
// DefaultTypography itself — the shared cache, not a copy.
func CodeFace(name string) Typography {
	switch strings.TrimSpace(name) {
	case CodeFaceJetBrains:
		return jetbrainsMonoTypography()
	default:
		return DefaultTypography
	}
}

// Empty, "Roboto Mono", and any unknown name leave Code on Roboto Mono and
// add no faces. Applying the code face t already has returns t, so
// DefaultTypography.WithCodeFace("") keeps the process-wide shaper cache.
func (t Typography) WithCodeFace(name string) Typography {
	switch strings.TrimSpace(name) {
	case CodeFaceJetBrains:
		if t.Code.Typeface == CodeFaceJetBrains {
			return t
		}
		t.Code.Typeface = CodeFaceJetBrains
		return t.WithFaces(jetbrainsmono.FontFaces()...)
	default:
		if t.Code.Typeface == CodeFaceRoboto {
			return t
		}
		t.Code.Typeface = CodeFaceRoboto
		t.shapers = &shaperCache{}
		return t
	}
}

var (
	jetbrainsOnce sync.Once
	jetbrainsTyp  Typography
)

// Built once so every brand and every first-frame snapshot share one shaper.
func jetbrainsMonoTypography() Typography {
	jetbrainsOnce.Do(func() {
		t := DefaultTypography.WithFaces(jetbrainsmono.FontFaces()...)
		t.Code.Typeface = CodeFaceJetBrains
		jetbrainsTyp = t
	})
	return jetbrainsTyp
}

// Nothing names that typeface as a role: the shaper reaches it only for runes
// the faces ahead of it cannot serve. If t already holds the face, t is
// returned unchanged so the shared cache is kept, and a first-frame snapshot
// and the stream share one shaper.
func (t Typography) WithEmoji() Typography {
	if hasEmojiFace(t.Faces) {
		return t
	}
	if t.shapers == DefaultTypography.shapers {
		return EmojiTypography()
	}
	if jb := jetbrainsMonoTypography(); t.shapers == jb.shapers {
		return jetbrainsEmojiTypography()
	}
	return t.WithFaces(notocoloremoji.FontFace())
}

func hasEmojiFace(faces []font.FontFace) bool {
	for _, f := range faces {
		if f.Font.Typeface == notocoloremoji.Font.Typeface {
			return true
		}
	}
	return false
}

var (
	emojiOnce          sync.Once
	emojiTyp           Typography
	jetbrainsEmojiOnce sync.Once
	jetbrainsEmojiTyp  Typography
)

// DefaultTypography itself stays Roboto and Roboto Mono so goldens and
// DeterministicShaper do not parse 9.9 MB of color emoji on every pinned
// render.
func EmojiTypography() Typography {
	emojiOnce.Do(func() {
		emojiTyp = DefaultTypography.WithFaces(notocoloremoji.FontFace())
	})
	return emojiTyp
}

// Built once so Brand.Typography and Brand.Options share a cache.
func jetbrainsEmojiTypography() Typography {
	jetbrainsEmojiOnce.Do(func() {
		jetbrainsEmojiTyp = jetbrainsMonoTypography().WithFaces(notocoloremoji.FontFace())
	})
	return jetbrainsEmojiTyp
}

// No color-emoji face: Noto Color Emoji is 9.9 MB and no golden contains
// emoji.
//
// Treat it as read-only: a change to a package-level value changes it for
// every consumer in the process. Copy and edit a value instead.
var DefaultTypography = Typography{
	SectionHeading:      TextStyle{Typeface: "Roboto", Weight: WeightSemibold, Size: 13, LineHeight: 16},
	SmallSectionHeading: TextStyle{Typeface: "Roboto", Weight: WeightSemibold, Size: 11, LineHeight: 13},

	LargeTitle:  TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 26, LineHeight: 32},
	Title1:      TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 22, LineHeight: 26},
	Title2:      TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 17, LineHeight: 22},
	Title3:      TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 15, LineHeight: 20},
	Headline:    TextStyle{Typeface: "Roboto", Weight: WeightBold, Size: 13, LineHeight: 16},
	Subheadline: TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 11, LineHeight: 14},
	Body:        TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 13, LineHeight: 16},
	Callout:     TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 12, LineHeight: 15},
	Footnote:    TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 10, LineHeight: 13},
	Caption1:    TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 10, LineHeight: 13},
	// The platform's caption2 face is SF Pro at a wght axis value of 510.
	// 510 is not a CSS weight step; the field holds the recorded value.
	Caption2:        TextStyle{Typeface: "Roboto", Weight: 510, Size: 10, LineHeight: 13},
	SystemFont:      TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 13, LineHeight: 16},
	SmallSystemFont: TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 11, LineHeight: 13},
	EmptyStateLine:  TextStyle{Typeface: "Roboto", Weight: WeightRegular, Size: 28, LineHeight: 33},

	// Code and the document headings take their rows in the reference's table
	// "The role each style sets". The line heights are the recorded ones.
	Code: TextStyle{Typeface: "Roboto Mono", Weight: WeightRegular, Size: 13, LineHeight: 16},

	DocumentHeadings: DocumentHeadingScale{
		{Typeface: "Roboto", Weight: WeightBold, Size: 20.8, LineHeight: 24},
		{Typeface: "Roboto", Weight: WeightBold, Size: 18.2, LineHeight: 22},
		{Typeface: "Roboto", Weight: WeightBold, Size: 16.25, LineHeight: 19},
		{Typeface: "Roboto", Weight: WeightBold, Size: 14.625, LineHeight: 17},
		{Typeface: "Roboto", Weight: WeightBold, Size: 13, LineHeight: 16},
		{Typeface: "Roboto", Weight: WeightBold, Size: 11.375, LineHeight: 13},
	},

	Faces: append(roboto.FontFaces(), robotomono.FontFaces()...),

	// Allocated here, not lazily: every consumer reaches this value through
	// rx.Of(DefaultTypography), which snapshots it before any shaper call, so
	// a cache allocated on first use would go into the snapshot's dying copy.
	shapers: &shaperCache{},
}
