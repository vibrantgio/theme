package tokens

// Zero is the platform's text size, so the zero value is correct until the
// user chooses. Text in the content and a sidebar's rows and section headings
// set their roles through [TextStyle.AtTextSize] or [Typography.AtTextSize].
// The sidebar's search field, every other control, the toolbar and a menu use
// the role as [DefaultTypography] holds it.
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

const (
	PlatformTextSizePt float32 = 13
	TextSizeStepPt     float32 = 1

	TextSizeSmallest TextSize = -3
	TextSizeLargest  TextSize = 3
)

const TextSizeSteps = int(TextSizeLargest-TextSizeSmallest) + 1

// A position outside the range gives the nearest end.
func TextSizeAt(i int) TextSize {
	return (TextSizeSmallest + TextSize(i)).Clamp()
}

func (s TextSize) Position() int {
	return int(s.Clamp() - TextSizeSmallest)
}

func (s TextSize) Clamp() TextSize {
	return min(max(s, TextSizeSmallest), TextSizeLargest)
}

func (s TextSize) Points() float32 {
	return PlatformTextSizePt + float32(s.Clamp())*TextSizeStepPt
}

func (s TextSize) Ratio() float32 {
	return s.Points() / PlatformTextSizePt
}

func (s TextSize) Bigger() TextSize { return (s + 1).Clamp() }

func (s TextSize) Smaller() TextSize { return (s - 1).Clamp() }

func (s TextSize) IsLargest() bool { return s.Clamp() == TextSizeLargest }

func (s TextSize) IsSmallest() bool { return s.Clamp() == TextSizeSmallest }

func (s TextSize) IsPlatform() bool { return s.Clamp() == 0 }

// The line height keeps the ratio exactly and is not rounded: the layout
// rounds it to whole pixels, as it rounds the platform's line height. The 10
// pt roles at the smallest text size are 7.7 pt, under the 8 pt the held
// steps cover: their darker text needs one step over the highest held step
// and draws at that step, 0.04 px under the stem it needs.
func (style TextStyle) AtTextSize(s TextSize) TextStyle {
	if s.IsPlatform() {
		return style
	}
	r := s.Ratio()
	style.Size *= r
	style.LineHeight *= r
	return style
}

// The copy shares t's faces and shapers. Content text sets its roles from
// this value, and every other text uses t.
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
