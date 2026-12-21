package tokens

import (
	"image/color"
	"math"
)

// A control fades toward the surface it stands on, because no overlay of a
// fixed colour reproduces both appearances. MEASURED,
// save-panel-untinted-{light,dark}.png: 170 puts the push button's fill on the
// switched-off checkbox's fill on every channel. Text does not use it: a
// switched-off control's text is DisabledControlText.
//
// It fades the fill, the edge and the marks of every control except the
// switched-off checkbox, which draws DisabledControlFill.
const DisabledCoverage uint8 = 170

// MEASURED, control-center-bands-{light,dark}.png: Control Center's modules
// over four flat bands fit 103 of 255 in both appearances.
//
// Gio blends a translucent fill in linear light, so a caller passes this
// coverage through [github.com/vibrantgio/theme/color.LinearCoverage] before
// the rasterizer. [github.com/vibrantgio/theme/color.Flatten] gives the
// platform's own blend.
//
// It is the fraction of 255 of the window background colour that a material
// keeps over a painted backdrop. Every other material is painted flat.
const BackdropMaterialCoverage uint8 = 103

// Nothing here is pre-composited: a caller that paints a value over something
// else composites it there. The live reader does not ask AppKit for a field
// tagged `appkit:"-"`: the platform gives the colour no NSColor name, or the
// name's answer is not the pixel that the platform draws.
//
// A caller flattens an alpha name over the surface it stands on in encoded
// sRGB, where the platform composites.
type PlatformColors struct {
	WindowBackground    color.NRGBA
	UnderPageBackground color.NRGBA
	ControlBackground   color.NRGBA
	TextBackground      color.NRGBA

	// UnemphasizedSelectedText is opaque black and white, as AppKit
	// answers it, and not the label's 216 of 255.
	SelectedContentBackground             color.NRGBA
	UnemphasizedSelectedContentBackground color.NRGBA
	SelectedTextBackground                color.NRGBA
	UnemphasizedSelectedTextBackground    color.NRGBA
	UnemphasizedSelectedText              color.NRGBA

	// MEASURED, Mail's find bar. AppKit's findHighlightColor reports a
	// saturated yellow the platform's own applications do not paint.
	//
	// The text the highlight covers keeps its colour.
	HighlightFill color.NRGBA `appkit:"-"`

	Separator color.NRGBA
	Grid      color.NRGBA

	// MEASURED, mail-three-column-{light,dark}.png at x=779, read in
	// reference/macos/controls.md. A value and not a coverage: dark, no
	// coverage of Separator over the column reaches the pixel.
	Seam color.NRGBA `appkit:"-"`

	// MEASURED, finder-status-bar-fits-{light,dark}.png, read in "What the
	// status bar measures" in reference/macos/controls.md.
	//
	// A seam's colour is measured per place, and in light this place has a
	// value apart from the column seam's.
	StatusFooterSeam color.NRGBA `appkit:"-"`

	Label           color.NRGBA
	SecondaryLabel  color.NRGBA
	TertiaryLabel   color.NRGBA
	QuaternaryLabel color.NRGBA

	Text            color.NRGBA
	PlaceholderText color.NRGBA
	SelectedText    color.NRGBA
	Link            color.NRGBA
	HeaderText      color.NRGBA

	Control                      color.NRGBA
	ControlText                  color.NRGBA
	DisabledControlText          color.NRGBA
	SelectedControl              color.NRGBA
	SelectedControlText          color.NRGBA
	AlternateSelectedControlText color.NRGBA

	ControlAccent          color.NRGBA
	KeyboardFocusIndicator color.NRGBA

	SystemRed    color.NRGBA
	SystemOrange color.NRGBA
	SystemYellow color.NRGBA
	SystemGreen  color.NRGBA
	SystemMint   color.NRGBA
	SystemTeal   color.NRGBA
	SystemCyan   color.NRGBA
	SystemBlue   color.NRGBA
	SystemIndigo color.NRGBA
	SystemPurple color.NRGBA
	SystemPink   color.NRGBA
	SystemBrown  color.NRGBA
	SystemGray   color.NRGBA

	Shadow    color.NRGBA
	Highlight color.NRGBA

	// MEASURED, finder-window-untinted-{light,dark}.png with wallpaper
	// tinting off. The platform paints the dark band #1b1b1b through
	// #1d1d1d down its height, and this set paints the flat middle's
	// #1c1c1c.
	SidebarMaterial color.NRGBA `appkit:"-"`

	// MEASURED, voicememos-sidebar-{light,dark}.png. It is neither
	// ControlAccent nor SelectedContentBackground: the platform lifts the
	// pill above the accent, so the pixel is recorded.
	SidebarSelection color.NRGBA `appkit:"-"`

	// MEASURED, finder-sidebar-unfocused-{light,dark}.png, read in "What
	// the unfocused sidebar pill measures" in reference/macos/controls.md.
	// A coverage and not a value: the pill carries the rail's own dither
	// through it.
	SidebarSelectionUnemphasized color.NRGBA `appkit:"-"`

	// MEASURED, finder-sidebar-unfocused-{light,dark}.png. No name in the
	// set lands it in both appearances.
	SidebarSelectionUnemphasizedLabel color.NRGBA `appkit:"-"`

	// MEASURED, voicememos-multi-folder-2026-09-18.png and
	// voicememos-sidebar-dark.png, read in "What a sidebar row measures"
	// in reference/macos/controls.md. It is not SecondaryLabel: the count
	// is darker than that label in light and lighter in dark.
	SidebarCount color.NRGBA `appkit:"-"`

	// MEASURED, voicememos-multi-folder-2026-09-18.png and
	// voicememos-sidebar-{light,dark}.png. On the pill the symbol is drawn
	// in the pill's own foreground instead.
	SidebarSymbol color.NRGBA `appkit:"-"`

	// MEASURED, system-settings-grouped-box-{light,dark}.png, the dark
	// value with wallpaper tinting off. The box carries no hairline and no
	// shadow.
	CardFill color.NRGBA `appkit:"-"`

	// MEASURED, the Cancel button in save-panel-untinted-{light,dark}.png.
	// It is not Control: controlColor reports the bezel's backing and not
	// the fill the platform draws. The find bar's buttons are filled with
	// it too.
	PushButtonFill color.NRGBA `appkit:"-"`

	// MEASURED, the "Options:" boxes in
	// save-panel-untinted-{light,dark}.png. No capture holds a
	// switched-off radio button, so it uses the box's fill.
	DisabledControlFill color.NRGBA `appkit:"-"`

	// MEASURED, the Save button in save-dialog-{light,dark}.png. It is not
	// ControlAccent: the platform's bezel lifts the drawn pixel off
	// #007aff. A consumer paints it flat; the bezel's gradient is not
	// recorded.
	//
	// Its label is AlternateSelectedControlText.
	DefaultButtonFill color.NRGBA `appkit:"-"`

	// MEASURED, keyboard-shortcuts-sheet-{light,dark}.png,
	// system-settings-radios-{light,dark}.png and
	// script-editor-segmented-rest-{light,dark}.png. It is neither
	// ControlAccent nor DefaultButtonFill: the platform draws these
	// controls at a value of its own per appearance.
	AccentFill color.NRGBA `appkit:"-"`

	// MEASURED light, voicememos-multi-folder-search-2026-09-18.png.
	// DERIVED dark: no dark capture holds an insertion point, so it is
	// SidebarSelection's dark value. AppKit's textInsertionPointColor
	// answers #007aff, which is not the drawn pixel.
	TextInsertionPoint color.NRGBA `appkit:"-"`

	// MEASURED, control-hover-{light,dark}.png, control-pressed-light.png
	// and save-panel-cancel-pressed-untinted-dark.png. A caller lays the
	// overlay on whatever fill the control carries. The two states do not
	// stack: a held push button is PressOverlay over PushButtonFill, with
	// no hover under it.
	HoverOverlay color.NRGBA `appkit:"-"`
	PressOverlay color.NRGBA `appkit:"-"`

	// MEASURED, finder-sidebar-shadow.png and
	// reminders-sidebar-shadow.png. Its rectangle is the surface's own,
	// because no capture shows it lit from above. The platform draws one
	// shadow for every floating surface.
	FloatingShadow DropShadow `appkit:"-"`

	// MEASURED, systemsettings-add-input-source-search-{light,dark}.png
	// with wallpaper tinting off. The dark value is not Separator over the
	// sheet, which gives twice the step the platform draws.
	FieldEdge color.NRGBA `appkit:"-"`

	// MEASURED, finder-list-scrollbar-always-light.png and
	// textedit-scrollbar.png. Flatten it in encoded sRGB, the space the
	// platform composites in.
	ScrollbarThumb color.NRGBA `appkit:"-"`

	// Read from AppKit's alternatingContentBackgroundColors, an array with
	// no NSColor name. finder-window-light.png confirms the light value;
	// no capture holds a dark list view.
	AlternatingContentBackground color.NRGBA `appkit:"-"`

	// MEASURED, reminders-row-selected-{light,dark}.png, read in "What a
	// control inside a row measures" in reference/macos/controls.md.
	ContentListSelection color.NRGBA `appkit:"-"`

	// MEASURED, save-dialog-{light,dark}.png. A caller may hand this alpha
	// to the rasterizer as it stands: a scrim covers whatever the window
	// shows, so there is no one surface to flatten it onto.
	Scrim color.NRGBA `appkit:"-"`

	// MEASURED, system-settings-grouped-box-{light,dark}.png. A fill and
	// not a coverage: the direction of its step off the sidebar's fill changes
	// with the scheme. The dark value was read with wallpaper tinting on;
	// no stored capture holds it untinted.
	SidebarSearchFill color.NRGBA `appkit:"-"`

	// MEASURED, finder-window-untinted-dark.png and
	// finder-window-light.png, both frontmost.
	// finder-window-untinted-light.png is an inactive window, so its faded
	// controls do not give a control's own fill.
	ToolbarControlFill color.NRGBA `appkit:"-"`

	// MEASURED, finder-window-untinted-dark.png; finder-window-light.png
	// and finder-window-untinted-light.png show no rim in light. Separator
	// over the fill falls five of 255 short, so the pixel is carried. A
	// caller draws nothing where it answers zero coverage.
	ToolbarControlRim color.NRGBA `appkit:"-"`

	// MEASURED, voicememos-sidebar-light.png and voicememos-window.png,
	// both untinted. Finder and Mail draw their toolbar search field at
	// their bordered control's fill, so the value follows Voice Memos.
	ToolbarSearchFill color.NRGBA `appkit:"-"`

	// MEASURED, voicememos-window.png; voicememos-sidebar-light.png and
	// finder-window-light.png show no rim in light. Separator over the
	// fill falls three of 255 short, so the pixel is carried. A caller
	// draws nothing where it answers zero coverage.
	ToolbarSearchRim color.NRGBA `appkit:"-"`

	// MEASURED at 1x, finder-window-light.png and
	// finder-window-untinted-dark.png. No name in the catalogue flattens
	// to it. A form control uses ControlText instead: the Save panel's
	// pop-up draws its mark and label at ControlText.
	ToolbarLabel color.NRGBA `appkit:"-"`

	// MEASURED at 1x, finder-window-light.png and
	// finder-window-untinted-dark.png. The seam stops eight rows clear of
	// the control's top and foot. Separator over the fill lands neither
	// appearance.
	ToolbarControlSeam color.NRGBA `appkit:"-"`

	// MEASURED, finder-window-light.png, finder-window-untinted-dark.png
	// and notes-toolbar.png. The reach and the offset are per appearance,
	// because a coverage fitted at one reach is not the same coverage at
	// another.
	ToolbarControlShadow DropShadow `appkit:"-"`

	// MEASURED, finder-window-untinted-{light,dark}.png. The light window
	// is not frontmost, so the field holds the coverage and not the pixel;
	// no stored capture holds a chosen segment in a frontmost light
	// window. A coverage, because a checked control still tints under the
	// pointer. The patch is inset from the control's box, as
	// components/internal/controlface draws it.
	ToolbarCheckedOverlay color.NRGBA `appkit:"-"`

	// MEASURED light, voicememos-collection-search-light.png at 1x. The
	// reference holds no dark reading, so the dark values are the toolbar
	// control's. FindButtonForeground is not Text, because Text's dark
	// #ffffff is not the toolbar control's label.
	//
	// The rim is 2 px on every side, and the button casts the toolbar
	// control's drop shadow.
	FindButtonFill       color.NRGBA `appkit:"-"`
	FindButtonRim        color.NRGBA `appkit:"-"`
	FindButtonForeground color.NRGBA `appkit:"-"`

	// MEASURED, voicememos-multi-folder-2026-09-18.png and
	// finder-window-untinted-dark.png. Opaque and not a coverage, and
	// Separator over the fill lands neither appearance. A pane with this
	// rim needs no seam.
	//
	// The rim is 1 px on every side.
	PaneRim color.NRGBA `appkit:"-"`

	// MEASURED, voicememos-multi-folder-2026-09-18.png and
	// finder-window-untinted-dark.png. Below the pane one sunk rectangle
	// with one peak falls 8 to 11 of 255 short, because the platform's
	// shadow is blurred and lit from above.
	PaneShadow DropShadow `appkit:"-"`

	// MEASURED, finder-help-tag-group-window-{light,dark}.png, with the
	// shadow under it taken out; the reference's help tag rows hold the
	// arithmetic. The edge is one pixel outside the tag's bounds, and the
	// rim is on the bounds' first pixels.
	HelpTagEdge Edge `appkit:"-"`

	// MEASURED, finder-help-tag-group-window-{light,dark}.png, cast from
	// the tag's rectangle moved 2 dp down.
	HelpTagShadow ShadowCurve `appkit:"-"`

	// MEASURED offscreen, slider-probe.swift. The same program draws the
	// checked box apart from the window captures, so a window capture can
	// move this value.
	SliderKnob color.NRGBA `appkit:"-"`

	// MEASURED offscreen, slider-probe.swift. A window capture can move
	// this value.
	//
	// Light, the knob hides the tick mark. Dark, a 2 dp dot shows at the
	// bottom centre of the knob.
	SliderKnobTickMark color.NRGBA `appkit:"-"`

	// MEASURED offscreen, slider-probe.swift at 2x. A window capture can
	// move both readings.
	SliderKnobShadow DropShadow `appkit:"-"`

	// A coverage over the surface the slider stands on. MEASURED
	// offscreen, slider-probe.swift.
	SliderFilledPartDisabled color.NRGBA `appkit:"-"`
}

// Treat them as read-only: a change to a package-level value changes it for
// every consumer in the process. Take a copy, or [PlatformColors.WithAccent].
// On macOS theme/system asks AppKit for every named row; these recorded sets
// serve the other platforms and every test.
var (
	PlatformLight = PlatformColors{
		WindowBackground:    color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		UnderPageBackground: color.NRGBA{R: 0x96, G: 0x96, B: 0x96, A: 0xe5},
		ControlBackground:   color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		TextBackground:      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		SelectedContentBackground:             color.NRGBA{R: 0x00, G: 0x64, B: 0xe1, A: 0xff},
		UnemphasizedSelectedContentBackground: color.NRGBA{R: 0xdc, G: 0xdc, B: 0xdc, A: 0xff},
		SelectedTextBackground:                color.NRGBA{R: 0xb3, G: 0xd7, B: 0xff, A: 0xff},
		UnemphasizedSelectedTextBackground:    color.NRGBA{R: 0xdc, G: 0xdc, B: 0xdc, A: 0xff},
		UnemphasizedSelectedText:              color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},

		HighlightFill: color.NRGBA{R: 0xfa, G: 0xef, B: 0xbd, A: 0xff},

		Separator: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x19},
		Grid:      color.NRGBA{R: 0xe6, G: 0xe6, B: 0xe6, A: 0xff},
		Seam:      color.NRGBA{R: 0xe6, G: 0xe6, B: 0xe6, A: 0xff},

		StatusFooterSeam: color.NRGBA{R: 0xd9, G: 0xd9, B: 0xd9, A: 0xff},

		Label:           color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xd8},
		SecondaryLabel:  color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x7f},
		TertiaryLabel:   color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x42},
		QuaternaryLabel: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x19},

		Text:            color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		PlaceholderText: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x7f},
		SelectedText:    color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		Link:            color.NRGBA{R: 0x00, G: 0x68, B: 0xda, A: 0xff},
		HeaderText:      color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xd8},

		Control:                      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		ControlText:                  color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xd8},
		DisabledControlText:          color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x3f},
		SelectedControl:              color.NRGBA{R: 0xb3, G: 0xd7, B: 0xff, A: 0xff},
		SelectedControlText:          color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xd8},
		AlternateSelectedControlText: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		ControlAccent:          color.NRGBA{R: 0x00, G: 0x7a, B: 0xff, A: 0xff},
		KeyboardFocusIndicator: color.NRGBA{R: 0x00, G: 0x67, B: 0xf4, A: 0x7f},

		SystemRed:    color.NRGBA{R: 0xff, G: 0x38, B: 0x3c, A: 0xff},
		SystemOrange: color.NRGBA{R: 0xff, G: 0x8d, B: 0x28, A: 0xff},
		SystemYellow: color.NRGBA{R: 0xff, G: 0xcc, B: 0x00, A: 0xff},
		SystemGreen:  color.NRGBA{R: 0x34, G: 0xc7, B: 0x59, A: 0xff},
		SystemMint:   color.NRGBA{R: 0x00, G: 0xc8, B: 0xb3, A: 0xff},
		SystemTeal:   color.NRGBA{R: 0x00, G: 0xc3, B: 0xd0, A: 0xff},
		SystemCyan:   color.NRGBA{R: 0x00, G: 0xc0, B: 0xe8, A: 0xff},
		SystemBlue:   color.NRGBA{R: 0x00, G: 0x88, B: 0xff, A: 0xff},
		SystemIndigo: color.NRGBA{R: 0x61, G: 0x55, B: 0xf5, A: 0xff},
		SystemPurple: color.NRGBA{R: 0xcb, G: 0x30, B: 0xe0, A: 0xff},
		SystemPink:   color.NRGBA{R: 0xff, G: 0x2d, B: 0x55, A: 0xff},
		SystemBrown:  color.NRGBA{R: 0xac, G: 0x7f, B: 0x5e, A: 0xff},
		SystemGray:   color.NRGBA{R: 0x8e, G: 0x8e, B: 0x93, A: 0xff},

		Shadow:    color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		Highlight: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		SidebarMaterial:                   color.NRGBA{R: 0xf7, G: 0xf7, B: 0xf7, A: 0xff},
		SidebarSelection:                  color.NRGBA{R: 0x17, G: 0x8b, B: 0xfb, A: 0xff},
		SidebarSelectionUnemphasized:      color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x0b},
		SidebarSelectionUnemphasizedLabel: color.NRGBA{R: 0x00, G: 0x72, B: 0xf7, A: 0xff},
		SidebarCount:                      color.NRGBA{R: 0x6d, G: 0x6d, B: 0x6d, A: 0xff},
		SidebarSymbol:                     color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		CardFill:                          color.NRGBA{R: 0xf7, G: 0xf7, B: 0xf7, A: 0xff},
		PushButtonFill:                    color.NRGBA{R: 0xec, G: 0xec, B: 0xec, A: 0xff},
		DisabledControlFill:               color.NRGBA{R: 0xf2, G: 0xf2, B: 0xf2, A: 0xff},
		DefaultButtonFill:                 color.NRGBA{R: 0x15, G: 0x7e, B: 0xfb, A: 0xff},
		AccentFill:                        color.NRGBA{R: 0x15, G: 0x7b, B: 0xf5, A: 0xff},
		TextInsertionPoint:                color.NRGBA{R: 0x17, G: 0x8b, B: 0xfb, A: 0xff},
		HoverOverlay:                      color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x0d},
		PressOverlay:                      color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x19},
		FloatingShadow:                    DropShadow{Peak: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x13}, Reach: 24},
		FieldEdge:                         color.NRGBA{R: 0xf3, G: 0xf3, B: 0xf3, A: 0xff},
		ScrollbarThumb:                    color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x85},

		AlternatingContentBackground: color.NRGBA{R: 0xf4, G: 0xf5, B: 0xf5, A: 0xff},
		ContentListSelection:         color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x14},
		Scrim:                        color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x33},
		SidebarSearchFill:            color.NRGBA{R: 0xe8, G: 0xe8, B: 0xe8, A: 0xff},
		ToolbarControlFill:           color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		ToolbarControlRim:            color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x00},
		ToolbarSearchFill:            color.NRGBA{R: 0xe8, G: 0xe8, B: 0xe8, A: 0xff},
		ToolbarSearchRim:             color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x00},
		ToolbarLabel:                 color.NRGBA{R: 0x4d, G: 0x4d, B: 0x4d, A: 0xff},
		ToolbarControlSeam:           color.NRGBA{R: 0xf2, G: 0xf2, B: 0xf2, A: 0xff},
		ToolbarControlShadow:         DropShadow{Peak: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x09}, Reach: 23, Offset: 9},
		ToolbarCheckedOverlay:        color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x1a},
		FindButtonFill:               color.NRGBA{R: 0xfd, G: 0xfd, B: 0xfd, A: 0xff},
		FindButtonRim:                color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		FindButtonForeground:         color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		PaneRim:                      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		PaneShadow:                   DropShadow{Peak: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x0d}, Reach: 24, Offset: 9},
		HelpTagEdge: Edge{
			Side:   color.NRGBA{A: 45},
			Corner: color.NRGBA{A: 30},
			Rim:    [2]color.NRGBA{{R: 0xff, G: 0xff, B: 0xff, A: 23}},
		},
		HelpTagShadow:            ShadowCurve{Alpha: [ShadowCurveLen]color.NRGBA{{A: 28}, {A: 23}, {A: 18}, {A: 14}, {A: 10}, {A: 7}, {A: 5}, {A: 3}, {A: 2}, {A: 1}}, Offset: 2},
		SliderKnob:               color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SliderKnobTickMark:       color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SliderKnobShadow:         DropShadow{Peak: color.NRGBA{A: 11}, Reach: 2.5, Offset: -1},
		SliderFilledPartDisabled: color.NRGBA{A: 30},
	}

	PlatformDark = PlatformColors{
		WindowBackground:    color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff},
		UnderPageBackground: color.NRGBA{R: 0x28, G: 0x28, B: 0x28, A: 0xff},
		ControlBackground:   color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff},
		TextBackground:      color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff},

		SelectedContentBackground:             color.NRGBA{R: 0x00, G: 0x59, B: 0xd1, A: 0xff},
		UnemphasizedSelectedContentBackground: color.NRGBA{R: 0x46, G: 0x46, B: 0x46, A: 0xff},
		SelectedTextBackground:                color.NRGBA{R: 0x3f, G: 0x63, B: 0x8b, A: 0xff},
		UnemphasizedSelectedTextBackground:    color.NRGBA{R: 0x46, G: 0x46, B: 0x46, A: 0xff},
		UnemphasizedSelectedText:              color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		HighlightFill: color.NRGBA{R: 0x6e, G: 0x6e, B: 0x4d, A: 0xff},

		Separator: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x19},
		Grid:      color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff},
		Seam:      color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},

		StatusFooterSeam: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},

		Label:           color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xd8},
		SecondaryLabel:  color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x8c},
		TertiaryLabel:   color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x3f},
		QuaternaryLabel: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x19},

		Text:            color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		PlaceholderText: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x8c},
		SelectedText:    color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Link:            color.NRGBA{R: 0x41, G: 0x9c, B: 0xff, A: 0xff},
		HeaderText:      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		Control:                      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x3f},
		ControlText:                  color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xd8},
		DisabledControlText:          color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x3f},
		SelectedControl:              color.NRGBA{R: 0x3f, G: 0x63, B: 0x8b, A: 0xff},
		SelectedControlText:          color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xd8},
		AlternateSelectedControlText: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		ControlAccent:          color.NRGBA{R: 0x00, G: 0x7a, B: 0xff, A: 0xff},
		KeyboardFocusIndicator: color.NRGBA{R: 0x1a, G: 0xa9, B: 0xff, A: 0x7f},

		SystemRed:    color.NRGBA{R: 0xff, G: 0x42, B: 0x45, A: 0xff},
		SystemOrange: color.NRGBA{R: 0xff, G: 0x92, B: 0x30, A: 0xff},
		SystemYellow: color.NRGBA{R: 0xff, G: 0xd6, B: 0x00, A: 0xff},
		SystemGreen:  color.NRGBA{R: 0x30, G: 0xd1, B: 0x58, A: 0xff},
		SystemMint:   color.NRGBA{R: 0x00, G: 0xda, B: 0xc3, A: 0xff},
		SystemTeal:   color.NRGBA{R: 0x00, G: 0xd2, B: 0xe0, A: 0xff},
		SystemCyan:   color.NRGBA{R: 0x3c, G: 0xd3, B: 0xfe, A: 0xff},
		SystemBlue:   color.NRGBA{R: 0x00, G: 0x91, B: 0xff, A: 0xff},
		SystemIndigo: color.NRGBA{R: 0x6d, G: 0x7c, B: 0xff, A: 0xff},
		SystemPurple: color.NRGBA{R: 0xdb, G: 0x34, B: 0xf2, A: 0xff},
		SystemPink:   color.NRGBA{R: 0xff, G: 0x37, B: 0x5f, A: 0xff},
		SystemBrown:  color.NRGBA{R: 0xb7, G: 0x8a, B: 0x66, A: 0xff},
		SystemGray:   color.NRGBA{R: 0x98, G: 0x98, B: 0x9d, A: 0xff},

		Shadow:    color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		Highlight: color.NRGBA{R: 0xb4, G: 0xb4, B: 0xb4, A: 0xff},

		SidebarMaterial:                   color.NRGBA{R: 0x1c, G: 0x1c, B: 0x1c, A: 0xff},
		SidebarSelection:                  color.NRGBA{R: 0x19, G: 0x94, B: 0xfc, A: 0xff},
		SidebarSelectionUnemphasized:      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x10},
		SidebarSelectionUnemphasizedLabel: color.NRGBA{R: 0x14, G: 0x8f, B: 0xff, A: 0xff},
		SidebarCount:                      color.NRGBA{R: 0xa4, G: 0xa4, B: 0xa4, A: 0xff},
		SidebarSymbol:                     color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		CardFill:                          color.NRGBA{R: 0x25, G: 0x25, B: 0x25, A: 0xff},
		PushButtonFill:                    color.NRGBA{R: 0x2f, G: 0x2f, B: 0x2f, A: 0xff},
		DisabledControlFill:               color.NRGBA{R: 0x29, G: 0x29, B: 0x29, A: 0xff},
		DefaultButtonFill:                 color.NRGBA{R: 0x15, G: 0x7e, B: 0xfb, A: 0xff},
		AccentFill:                        color.NRGBA{R: 0x1b, G: 0x81, B: 0xfb, A: 0xff},
		TextInsertionPoint:                color.NRGBA{R: 0x19, G: 0x94, B: 0xfc, A: 0xff},
		HoverOverlay:                      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x18},
		PressOverlay:                      color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x19},
		FloatingShadow:                    DropShadow{Peak: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x13}, Reach: 24},
		FieldEdge:                         color.NRGBA{R: 0x28, G: 0x28, B: 0x28, A: 0xff},
		ScrollbarThumb:                    color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x92},

		AlternatingContentBackground: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x0d},
		ContentListSelection:         color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x27},
		Scrim:                        color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x42},
		SidebarSearchFill:            color.NRGBA{R: 0x2f, G: 0x32, B: 0x34, A: 0xff},
		ToolbarControlFill:           color.NRGBA{R: 0x26, G: 0x26, B: 0x26, A: 0xff},
		ToolbarControlRim:            color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff},
		ToolbarSearchFill:            color.NRGBA{R: 0x36, G: 0x36, B: 0x36, A: 0xff},
		ToolbarSearchRim:             color.NRGBA{R: 0x4d, G: 0x4d, B: 0x4d, A: 0xff},
		ToolbarLabel:                 color.NRGBA{R: 0xe9, G: 0xe9, B: 0xe9, A: 0xff},
		ToolbarControlSeam:           color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff},
		ToolbarControlShadow:         DropShadow{Peak: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x06}, Reach: 2, Offset: 6},
		ToolbarCheckedOverlay:        color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x29},
		FindButtonFill:               color.NRGBA{R: 0x26, G: 0x26, B: 0x26, A: 0xff},
		FindButtonRim:                color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff},
		FindButtonForeground:         color.NRGBA{R: 0xe9, G: 0xe9, B: 0xe9, A: 0xff},
		PaneRim:                      color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff},
		PaneShadow:                   DropShadow{Peak: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x0d}, Reach: 24, Offset: 9},
		HelpTagEdge: Edge{
			Side:   color.NRGBA{A: 115},
			Corner: color.NRGBA{A: 90},
			Rim:    [2]color.NRGBA{{R: 0xff, G: 0xff, B: 0xff, A: 39}, {R: 0xff, G: 0xff, B: 0xff, A: 8}},
		},
		HelpTagShadow:            ShadowCurve{Alpha: [ShadowCurveLen]color.NRGBA{{A: 35}, {A: 29}, {A: 23}, {A: 17}, {A: 13}, {A: 9}, {A: 6}, {A: 4}, {A: 2}, {A: 1}, {A: 1}}, Offset: 2},
		SliderKnob:               color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff},
		SliderKnobTickMark:       color.NRGBA{R: 0xe6, G: 0xe6, B: 0xe6, A: 0xff},
		SliderKnobShadow:         DropShadow{Peak: color.NRGBA{A: 12}, Reach: 1, Offset: 3},
		SliderFilledPartDisabled: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 31},
	}
)

// The rule approximates AppKit's derivation within a few units per channel,
// and it is the rule on Windows and Linux. On macOS theme/system asks AppKit
// for the five named rows and rebuilds the other five by this rule. The
// platform's own blue returns the set unchanged.
func (p PlatformColors) WithAccent(accent color.NRGBA) PlatformColors {
	if accent.R == p.ControlAccent.R && accent.G == p.ControlAccent.G && accent.B == p.ControlAccent.B {
		return p
	}
	hue, sat, _ := hsl(accent)
	p.ControlAccent = color.NRGBA{R: accent.R, G: accent.G, B: accent.B, A: p.ControlAccent.A}
	p.SelectedContentBackground = atAccentHue(hue, sat, p.SelectedContentBackground)
	p.SelectedTextBackground = atAccentHue(hue, sat, p.SelectedTextBackground)
	p.SelectedControl = atAccentHue(hue, sat, p.SelectedControl)
	p.KeyboardFocusIndicator = atAccentHue(hue, sat, p.KeyboardFocusIndicator)
	p.SidebarSelection = atAccentHue(hue, sat, p.SidebarSelection)
	p.SidebarSelectionUnemphasizedLabel = atAccentHue(hue, sat, p.SidebarSelectionUnemphasizedLabel)
	p.DefaultButtonFill = atAccentHue(hue, sat, p.DefaultButtonFill)
	p.AccentFill = atAccentHue(hue, sat, p.AccentFill)
	p.TextInsertionPoint = atAccentHue(hue, sat, p.TextInsertionPoint)
	return p
}

func atAccentHue(hue, sat float64, recorded color.NRGBA) color.NRGBA {
	_, _, light := hsl(recorded)
	out := fromHSL(hue, sat, light)
	out.A = recorded.A
	return out
}

// Hue is in degrees; saturation and lightness run 0..1. Alpha is ignored.
func hsl(c color.NRGBA) (hue, sat, light float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	high := math.Max(r, math.Max(g, b))
	low := math.Min(r, math.Min(g, b))
	light = (high + low) / 2
	span := high - low
	if span == 0 {
		return 0, 0, light
	}
	sat = span / (1 - math.Abs(2*light-1))
	if sat > 1 {
		sat = 1
	}
	switch high {
	case r:
		hue = math.Mod((g-b)/span, 6)
	case g:
		hue = (b-r)/span + 2
	default:
		hue = (r-g)/span + 4
	}
	hue *= 60
	if hue < 0 {
		hue += 360
	}
	return hue, sat, light
}

// The result is opaque.
func fromHSL(hue, sat, light float64) color.NRGBA {
	span := (1 - math.Abs(2*light-1)) * sat
	sector := hue / 60
	mid := span * (1 - math.Abs(math.Mod(sector, 2)-1))
	var r, g, b float64
	switch {
	case sector < 1:
		r, g, b = span, mid, 0
	case sector < 2:
		r, g, b = mid, span, 0
	case sector < 3:
		r, g, b = 0, span, mid
	case sector < 4:
		r, g, b = 0, mid, span
	case sector < 5:
		r, g, b = mid, 0, span
	default:
		r, g, b = span, 0, mid
	}
	base := light - span/2
	return color.NRGBA{R: eightBit(r + base), G: eightBit(g + base), B: eightBit(b + base), A: 0xff}
}

func eightBit(v float64) uint8 {
	n := math.Round(v * 255)
	if n < 0 {
		n = 0
	}
	if n > 255 {
		n = 255
	}
	return uint8(n)
}
