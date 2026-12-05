package tokens

// TextSize is how large the text of an application's content is, as a
// number of steps from the platform's text size. Zero is the platform's
// text size, so the zero value is correct until the user chooses. An
// application has one text size, and the themer does not keep it.
//
// Text that follows the text size keeps its typography role, and every
// role changes in the same proportion: [TextSize.Ratio], the text size
// over the platform's. The caller chooses per draw site. Text in the
// content and a sidebar's rows and section headings set their roles
// through [TextStyle.AtTextSize] or [Typography.AtTextSize]. The sidebar's
// search field, every other control, the toolbar and a menu use the role
// as [DefaultTypography] holds it.
//
// Provenance, per number. The readings are in
// `organisation/reference/macos/controls.md`, under "What the text size
// takes":
//
//	number                 value   provenance
//	------                 -----   ----------
//	platform's text size   13 pt   RECORDED: the Body role's size, NSFont.preferredFont(forTextStyle: .body) on macOS 26.5.2
//	step                    1 pt   MEASURED: Finder's View Options text size pop-up, set to 10, 11, 12 and 13 in turn in finder-icon-text-{10,11,12,13}-{light,dark}.png
//	smallest text size     10 pt   DERIVED: the smallest setting a stored capture holds, and the smallest size of a platform text style; no stored capture holds the pop-up's list
//	largest text size      16 pt   DERIVED: as many steps above the platform's text size as the smallest is below it
type TextSize int

// The text size's range and steps. [TextSizeSmallest] and
// [TextSizeLargest] are the ends, in steps from the platform's text size.
const (
	PlatformTextSizePt float32 = 13
	TextSizeStepPt     float32 = 1

	TextSizeSmallest TextSize = -3
	TextSizeLargest  TextSize = 3
)

// TextSizeSteps is the number of text sizes from the smallest to the
// largest, both ends included. A slider over the text size has this many
// positions.
const TextSizeSteps = int(TextSizeLargest-TextSizeSmallest) + 1

// TextSizeAt returns the text size at position i of [TextSizeSteps], where
// position 0 is the smallest. A position outside the range gives the
// nearest end.
func TextSizeAt(i int) TextSize {
	return (TextSizeSmallest + TextSize(i)).Clamp()
}

// Position returns the text size's position from 0 at the smallest to
// [TextSizeSteps] − 1 at the largest. It is the inverse of [TextSizeAt].
func (s TextSize) Position() int {
	return int(s.Clamp() - TextSizeSmallest)
}

// Clamp returns s inside the range: a stored value outside it gives the
// nearest end.
func (s TextSize) Clamp() TextSize {
	return min(max(s, TextSizeSmallest), TextSizeLargest)
}

// Points returns the text size in points: the Body role's size at s.
func (s TextSize) Points() float32 {
	return PlatformTextSizePt + float32(s.Clamp())*TextSizeStepPt
}

// Ratio returns the proportion every role changes in at s: the text size
// over the platform's. It is exactly 1 at the platform's text size.
func (s TextSize) Ratio() float32 {
	return s.Points() / PlatformTextSizePt
}

// Bigger returns the text size one step bigger. At the largest text size
// it returns s.
func (s TextSize) Bigger() TextSize { return (s + 1).Clamp() }

// Smaller returns the text size one step smaller. At the smallest text
// size it returns s.
func (s TextSize) Smaller() TextSize { return (s - 1).Clamp() }

// IsLargest reports whether s is at the largest text size, where no step
// makes the text bigger.
func (s TextSize) IsLargest() bool { return s.Clamp() == TextSizeLargest }

// IsSmallest reports whether s is at the smallest text size, where no step
// makes the text smaller.
func (s TextSize) IsSmallest() bool { return s.Clamp() == TextSizeSmallest }

// IsPlatform reports whether s is the platform's text size.
func (s TextSize) IsPlatform() bool { return s.Clamp() == 0 }

// AtTextSize returns the style at the text size s: its size and its line
// height times [TextSize.Ratio], its typeface and weight unchanged. At the
// platform's text size it returns the style as it is. The line height
// keeps the ratio exactly and is not rounded: the layout rounds it to
// whole pixels, as it rounds the platform's line height. The stem follows
// the new size through [TextStemWeight]: Roboto Regular text takes the
// platform's stem at that size, and bold and monospaced text the held step
// nearest it. The 10 pt roles at the smallest text size are 7.7 pt, under
// the 8 pt the held steps cover. Their darker text needs one step over the
// highest held step and draws at that step, 0.04 px under the stem it
// needs.
func (style TextStyle) AtTextSize(s TextSize) TextStyle {
	if s.IsPlatform() {
		return style
	}
	r := s.Ratio()
	style.Size *= r
	style.LineHeight *= r
	return style
}

// AtTextSize returns t with every role at the text size s, as
// [TextStyle.AtTextSize] gives it. The copy shares t's faces and shapers.
// Content text sets its roles from this value, and every other text uses t.
func (t Typography) AtTextSize(s TextSize) Typography {
	if s.IsPlatform() {
		return t
	}
	for _, p := range []*TextStyle{
		&t.SectionHeading, &t.SmallSectionHeading,
		&t.LargeTitle, &t.Title1, &t.Title2, &t.Title3,
		&t.Headline, &t.Subheadline, &t.Body, &t.Callout, &t.Footnote,
		&t.Caption1, &t.Caption2, &t.SystemFont, &t.SmallSystemFont,
		&t.EmptyStateLine, &t.Code,
	} {
		*p = p.AtTextSize(s)
	}
	for i := range t.DocumentHeadings {
		t.DocumentHeadings[i] = t.DocumentHeadings[i].AtTextSize(s)
	}
	return t
}
