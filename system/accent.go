package system

import "image/color"

// The zero value, AccentDefault, means no accent override: the Multicolour
// setting on macOS, a platform with no live accent source, and a Source whose
// Read failed. So the zero Appearance is light mode with no accent, never a
// spurious red.
type Accent int

const (
	AccentDefault Accent = iota
	AccentRed
	AccentOrange
	AccentYellow
	AccentGreen
	AccentBlue
	AccentPurple
	AccentPink
	AccentGraphite
)

// Apple's published System Colors (HIG "System Colors", macOS light appearance,
// sRGB). Graphite uses systemGray.
var accentColors = map[Accent]color.NRGBA{
	AccentRed:      {R: 0xFF, G: 0x3B, B: 0x30, A: 0xFF}, // systemRed
	AccentOrange:   {R: 0xFF, G: 0x95, B: 0x00, A: 0xFF}, // systemOrange
	AccentYellow:   {R: 0xFF, G: 0xCC, B: 0x00, A: 0xFF}, // systemYellow
	AccentGreen:    {R: 0x28, G: 0xCD, B: 0x41, A: 0xFF}, // systemGreen
	AccentBlue:     {R: 0x00, G: 0x7A, B: 0xFF, A: 0xFF}, // systemBlue
	AccentPurple:   {R: 0xAF, G: 0x52, B: 0xDE, A: 0xFF}, // systemPurple
	AccentPink:     {R: 0xFF, G: 0x2D, B: 0x55, A: 0xFF}, // systemPink
	AccentGraphite: {R: 0x8E, G: 0x8E, B: 0x93, A: 0xFF}, // systemGray
}

// ok is false for AccentDefault and any value outside the enum.
func (a Accent) Color() (c color.NRGBA, ok bool) {
	c, ok = accentColors[a]
	return c, ok
}
