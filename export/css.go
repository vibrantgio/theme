package export

import (
	"fmt"
	stdcolor "image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/vibrantgio/theme/tokens"
)

// cssVar is one custom property, emitted in declaration order.
type cssVar struct {
	name, value string
}

// hexRGB formats a colour as lowercase #rrggbb. Every token colour is fully
// opaque, so alpha is never written.
func hexRGB(c stdcolor.NRGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// hexRGBA formats a colour as lowercase #rrggbb, or #rrggbbaa where it
// carries a coverage: the platform's labels, seams, overlays and focus ring
// are a colour at a coverage over whatever is beneath them, and a sheet that
// dropped the coverage would state a colour the platform never paints.
func hexRGBA(c stdcolor.NRGBA) string {
	if c.A == 0xff {
		return hexRGB(c)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

// fnum formats a float32 with no trailing zeros: 16 → "16", 0.15 → "0.15".
func fnum(v float32) string {
	return strconv.FormatFloat(float64(v), 'f', -1, 32)
}

// px formats a dp value as a CSS px length. Device-independent pixels map
// 1:1 onto CSS px, both being density-abstract logical pixels.
func px(v float32) string {
	return fnum(v) + "px"
}

// platformNames orders the platform's colour set under its CSS names, one
// entry per field of tokens.PlatformColors, in the struct's own order.
//
// The naming rule is mechanical and has no table of exceptions: the AppKit
// name the field carries, kebab-cased, under a --platform- prefix. So
// windowBackgroundColor is --platform-window-background and systemRed is
// --platform-system-red, exactly as the Go field drops AppKit's trailing
// "Color" and nothing else. The ten fields AppKit has no name for are spelled
// the same way from the name the token set gives them.
//
// A test walks tokens.PlatformColors by reflection and fails if a field has
// no entry here: a name the set carries and the sheet drops is a colour a
// rule can reference and never resolve.
var platformNames = []struct {
	name string
	pick func(tokens.PlatformColors) stdcolor.NRGBA
}{
	{"window-background", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.WindowBackground }},
	{"under-page-background", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.UnderPageBackground }},
	{"control-background", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ControlBackground }},
	{"text-background", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.TextBackground }},
	{"selected-content-background", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SelectedContentBackground }},
	{"unemphasized-selected-content-background", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.UnemphasizedSelectedContentBackground }},
	{"selected-text-background", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SelectedTextBackground }},
	{"unemphasized-selected-text-background", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.UnemphasizedSelectedTextBackground }},
	{"unemphasized-selected-text", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.UnemphasizedSelectedText }},
	{"highlight-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.HighlightFill }},
	{"separator", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Separator }},
	{"grid", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Grid }},
	{"seam", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Seam }},
	{"status-footer-seam", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.StatusFooterSeam }},
	{"label", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Label }},
	{"secondary-label", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SecondaryLabel }},
	{"tertiary-label", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.TertiaryLabel }},
	{"quaternary-label", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.QuaternaryLabel }},
	{"text", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Text }},
	{"placeholder-text", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.PlaceholderText }},
	{"selected-text", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SelectedText }},
	{"link", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Link }},
	{"header-text", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.HeaderText }},
	{"control", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Control }},
	{"control-text", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ControlText }},
	{"disabled-control-text", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.DisabledControlText }},
	{"selected-control", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SelectedControl }},
	{"selected-control-text", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SelectedControlText }},
	{"alternate-selected-control-text", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.AlternateSelectedControlText }},
	{"control-accent", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ControlAccent }},
	{"keyboard-focus-indicator", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.KeyboardFocusIndicator }},
	{"system-red", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemRed }},
	{"system-orange", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemOrange }},
	{"system-yellow", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemYellow }},
	{"system-green", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemGreen }},
	{"system-mint", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemMint }},
	{"system-teal", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemTeal }},
	{"system-cyan", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemCyan }},
	{"system-blue", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemBlue }},
	{"system-indigo", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemIndigo }},
	{"system-purple", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemPurple }},
	{"system-pink", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemPink }},
	{"system-brown", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemBrown }},
	{"system-gray", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SystemGray }},
	{"shadow", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Shadow }},
	{"highlight", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Highlight }},
	{"sidebar-material", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SidebarMaterial }},
	{"sidebar-selection", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SidebarSelection }},
	{"sidebar-selection-unemphasized", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SidebarSelectionUnemphasized }},
	{"sidebar-selection-unemphasized-label", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SidebarSelectionUnemphasizedLabel }},
	{"sidebar-count", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SidebarCount }},
	{"sidebar-symbol", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SidebarSymbol }},
	{"card-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.CardFill }},
	{"push-button-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.PushButtonFill }},
	{"disabled-control-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.DisabledControlFill }},
	{"default-button-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.DefaultButtonFill }},
	{"accent-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.AccentFill }},
	{"text-insertion-point", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.TextInsertionPoint }},
	{"hover-overlay", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.HoverOverlay }},
	{"press-overlay", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.PressOverlay }},
	{"floating-shadow", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.FloatingShadow.Peak }},
	{"field-edge", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.FieldEdge }},
	{"scrollbar-thumb", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ScrollbarThumb }},
	{"alternating-content-background", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.AlternatingContentBackground }},
	{"content-list-selection", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ContentListSelection }},
	{"scrim", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.Scrim }},
	{"sidebar-search-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SidebarSearchFill }},
	{"toolbar-control-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ToolbarControlFill }},
	{"toolbar-control-rim", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ToolbarControlRim }},
	{"toolbar-search-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ToolbarSearchFill }},
	{"toolbar-search-rim", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ToolbarSearchRim }},
	{"toolbar-label", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ToolbarLabel }},
	{"toolbar-control-seam", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ToolbarControlSeam }},
	{"toolbar-control-shadow", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ToolbarControlShadow.Peak }},
	{"toolbar-checked-overlay", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.ToolbarCheckedOverlay }},
	{"find-button-fill", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.FindButtonFill }},
	{"find-button-rim", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.FindButtonRim }},
	{"find-button-foreground", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.FindButtonForeground }},
	{"pane-rim", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.PaneRim }},
	{"pane-shadow", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.PaneShadow.Peak }},
	{"help-tag-edge", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.HelpTagEdge.Side }},
	{"help-tag-shadow", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.HelpTagShadow.Alpha[0] }},
	{"slider-knob", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SliderKnob }},
	{"slider-knob-tick-mark", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SliderKnobTickMark }},
	{"slider-knob-shadow", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SliderKnobShadow.Peak }},
	{"slider-filled-part-disabled", func(p tokens.PlatformColors) stdcolor.NRGBA { return p.SliderFilledPartDisabled }},
}

// platformVars is the platform's colour set as custom properties, one per
// field.
//
// A coverage is written out. Everywhere else in this sheet a colour is opaque
// and #rrggbb says all of it, but the platform's answer for a label, a seam,
// an overlay or the focus ring IS a coverage over whatever lies beneath, so
// those are emitted as #rrggbbaa and a rule that lays one over a fill gets
// what the platform gets. A browser composites #rrggbbaa in encoded sRGB,
// which is the space the platform composites in and the space theme/color's
// Flatten takes, so the two sides land on the same pixel.
func platformVars(p tokens.PlatformColors) []cssVar {
	vars := make([]cssVar, 0, len(platformNames))
	for _, n := range platformNames {
		vars = append(vars, cssVar{"--platform-" + n.name, hexRGBA(n.pick(p))})
	}
	return vars
}

// The bordered toolbar control's drop shadow is the one thing this sheet
// draws whose GEOMETRY flips with the appearance rather than only its colour,
// so its reach and offset are emitted per appearance beside the platform's
// colour set. Its peak coverage is
// --platform-toolbar-control-shadow, a platform name like every other.
//
// Both numbers are the token's own: tokens.PlatformColors.ToolbarControlShadow
// carries the coverage with the reach and the offset it was fitted at, so
// this sheet restates no measurement and cannot drift off one.
func toolbarShadowVars(p tokens.PlatformColors) []cssVar {
	return []cssVar{
		{"--toolbar-control-shadow-reach", px(p.ToolbarControlShadow.Reach)},
		{"--toolbar-control-shadow-offset", px(p.ToolbarControlShadow.Offset)},
	}
}

// helpTagVars states the help tag's shadow and rim per appearance as the
// layers of stacked box-shadows, because both curves differ per scheme.
//
// Layer N of the shadow is a spread of N px under the tag moved Offset px
// down, so the pixel at index d of tokens.ShadowCurve is under layers d and
// out. Layer N of the rim is an inset spread of N px, so rim pixel j is
// under layers j+1 and in. Each layer's alpha is 1 − (1 − t_d)/(1 − c),
// where t_d is the measured coverage at its pixel and c is the coverage
// the layers outside it land after rounding to 8 bits. So the stack lands
// each measured pixel to within half of one 255th.
//
// The edge needs no layer of its own: --platform-help-tag-edge is its
// coverage on every side.
func helpTagVars(p tokens.PlatformColors) []cssVar {
	shadow := make([]string, tokens.ShadowCurveLen)
	c := 0.0
	for d := tokens.ShadowCurveLen - 1; d >= 0; d-- {
		var a uint8
		a, c = stackLayer(p.HelpTagShadow.Alpha[d].A, c)
		shadow[d] = hexRGBA(stdcolor.NRGBA{A: a})
	}
	rim := make([]string, len(p.HelpTagEdge.Rim))
	c = 0
	for j := len(rim) - 1; j >= 0; j-- {
		var a uint8
		a, c = stackLayer(p.HelpTagEdge.Rim[j].A, c)
		rim[j] = hexRGBA(stdcolor.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: a})
	}
	vars := []cssVar{{"--help-tag-shadow-offset", px(p.HelpTagShadow.Offset)}}
	for d, v := range shadow {
		vars = append(vars, cssVar{fmt.Sprintf("--help-tag-shadow-layer-%d", d), v})
	}
	for j, v := range rim {
		vars = append(vars, cssVar{fmt.Sprintf("--help-tag-rim-layer-%d", j+1), v})
	}
	return vars
}

// stackLayer returns the 8-bit alpha of the layer that takes a pixel from
// coverage c, out of 1, to the measured coverage t, out of 255, and the
// coverage the pixel lands with that layer on it.
func stackLayer(t uint8, c float64) (uint8, float64) {
	want := float64(t) / 255
	a := 0.0
	if want > c {
		a = 1 - (1-want)/(1-c)
	}
	b := uint8(math.Round(a * 255))
	return b, 1 - (1-c)*(1-float64(b)/255)
}

// typeRoles orders the platform's type roles under their CSS names, then
// the two section headings, then code: the mono face at Body's metrics.
var typeRoles = []struct {
	name string
	pick func(tokens.Typography) tokens.TextStyle
}{
	{"large-title", func(t tokens.Typography) tokens.TextStyle { return t.LargeTitle }},
	{"title-1", func(t tokens.Typography) tokens.TextStyle { return t.Title1 }},
	{"title-2", func(t tokens.Typography) tokens.TextStyle { return t.Title2 }},
	{"title-3", func(t tokens.Typography) tokens.TextStyle { return t.Title3 }},
	{"headline", func(t tokens.Typography) tokens.TextStyle { return t.Headline }},
	{"subheadline", func(t tokens.Typography) tokens.TextStyle { return t.Subheadline }},
	{"body", func(t tokens.Typography) tokens.TextStyle { return t.Body }},
	{"callout", func(t tokens.Typography) tokens.TextStyle { return t.Callout }},
	{"footnote", func(t tokens.Typography) tokens.TextStyle { return t.Footnote }},
	{"caption-1", func(t tokens.Typography) tokens.TextStyle { return t.Caption1 }},
	{"caption-2", func(t tokens.Typography) tokens.TextStyle { return t.Caption2 }},
	{"system-font", func(t tokens.Typography) tokens.TextStyle { return t.SystemFont }},
	{"small-system-font", func(t tokens.Typography) tokens.TextStyle { return t.SmallSystemFont }},
	{"empty-state-line", func(t tokens.Typography) tokens.TextStyle { return t.EmptyStateLine }},
	{"section-heading", func(t tokens.Typography) tokens.TextStyle { return t.SectionHeading }},
	{"small-section-heading", func(t tokens.Typography) tokens.TextStyle { return t.SmallSectionHeading }},
	{"code", func(t tokens.Typography) tokens.TextStyle { return t.Code }},
}

// spaceKeys orders the spacing stops under the Go scale's own key names.
var spaceKeys = []struct {
	name string
	pick func(tokens.SpacingScale) float32
}{
	{"0", func(s tokens.SpacingScale) float32 { return s.S0 }},
	{"1", func(s tokens.SpacingScale) float32 { return s.S1 }},
	{"2", func(s tokens.SpacingScale) float32 { return s.S2 }},
	{"3", func(s tokens.SpacingScale) float32 { return s.S3 }},
	{"4", func(s tokens.SpacingScale) float32 { return s.S4 }},
	{"5", func(s tokens.SpacingScale) float32 { return s.S5 }},
	{"6", func(s tokens.SpacingScale) float32 { return s.S6 }},
	{"8", func(s tokens.SpacingScale) float32 { return s.S8 }},
	{"10", func(s tokens.SpacingScale) float32 { return s.S10 }},
	{"12", func(s tokens.SpacingScale) float32 { return s.S12 }},
	{"16", func(s tokens.SpacingScale) float32 { return s.S16 }},
	{"20", func(s tokens.SpacingScale) float32 { return s.S20 }},
	{"24", func(s tokens.SpacingScale) float32 { return s.S24 }},
}

// radiusKeys orders the radius stops under Tailwind's names, which the Go
// field names mirror (Xl2 and Xl3 are Go spellings of 2xl and 3xl).
var radiusKeys = []struct {
	name string
	pick func(tokens.RadiusScale) float32
}{
	{"none", func(r tokens.RadiusScale) float32 { return r.None }},
	{"sm", func(r tokens.RadiusScale) float32 { return r.Sm }},
	{"base", func(r tokens.RadiusScale) float32 { return r.Base }},
	{"md", func(r tokens.RadiusScale) float32 { return r.Md }},
	{"lg", func(r tokens.RadiusScale) float32 { return r.Lg }},
	{"xl", func(r tokens.RadiusScale) float32 { return r.Xl }},
	{"2xl", func(r tokens.RadiusScale) float32 { return r.Xl2 }},
	{"3xl", func(r tokens.RadiusScale) float32 { return r.Xl3 }},
	{"full", func(r tokens.RadiusScale) float32 { return r.Full }},
}

// densityMetrics orders the per-setting density metrics under their CSS
// names.
var densityMetrics = []struct {
	name string
	pick func(tokens.Density) float32
}{
	{"control-height", func(d tokens.Density) float32 { return d.ControlHeight }},
	// The chip height is emitted rather than left to calc() over the control
	// height: the sheet states resolved values everywhere else, and a
	// var() subtraction would put the system's one statement of the relation
	// in a stylesheet instead of in the token layer.
	{"chip-height", func(d tokens.Density) float32 { return d.ChipHeight() }},
	// Each field's own height and the stacked row's pitch. A field's height
	// is measured per control and per variant: a text field, a search field
	// on the content and a search field in a sidebar. The platform draws each
	// taller than a push button and a list row shorter than all of them, so
	// each is stated rather than derived from the control height.
	{"text-field-height", func(d tokens.Density) float32 { return d.TextFieldHeight }},
	{"search-field-height", func(d tokens.Density) float32 { return d.SearchFieldHeight }},
	{"sidebar-search-field-height", func(d tokens.Density) float32 { return d.SidebarSearchFieldHeight }},
	{"row-height", func(d tokens.Density) float32 { return d.RowHeight }},
	// The content list row: one entry of a content list of one-line rows,
	// measured at 32 against the table row's 20, at both settings.
	{"content-list-row-height", func(d tokens.Density) float32 { return d.ContentListRowHeight }},
	// The checkbox's row: the square footprint the 16 dp symbol is centred in
	// and the pointer target both the checkbox and the radio offer. Measured
	// at 22 against the push button's 24 and the list row's 20, so it is a
	// number of its own and not either of theirs.
	{"checkbox-row-height", func(d tokens.Density) float32 { return d.CheckboxRowHeight }},
	// The toolbar control's own height. A bordered control standing in a
	// toolbar band is 36 on this platform against the dialog control's 24,
	// measured, so the sheet states it rather than leaving a consumer to
	// reach for the control height there.
	{"toolbar-control-height", func(d tokens.Density) float32 { return d.ToolbarControlHeight }},
	{"padding-x", func(d tokens.Density) float32 { return d.PaddingX }},
	// The chip's own title inset: the platform draws no chip, so the
	// control's measured inset does not apply to it.
	{"chip-padding-x", func(d tokens.Density) float32 { return d.ChipPaddingX }},
	// The side of a symbol drawn in a control: a value of its own, which no
	// padding derives. A control has no vertical padding metric: its padding
	// is what its height leaves around the line.
	{"symbol-size", func(d tokens.Density) float32 { return d.SymbolSize }},
}

// easeRoles orders the easing presets under their CSS names.
var easeRoles = []struct {
	name string
	pick func(tokens.MotionScale) tokens.Bezier
}{
	{"standard", func(m tokens.MotionScale) tokens.Bezier { return m.EaseStandard }},
	{"standard-accelerate", func(m tokens.MotionScale) tokens.Bezier { return m.EaseStandardAccelerate }},
	{"standard-decelerate", func(m tokens.MotionScale) tokens.Bezier { return m.EaseStandardDecelerate }},
	{"emphasized", func(m tokens.MotionScale) tokens.Bezier { return m.EaseEmphasized }},
	{"emphasized-accelerate", func(m tokens.MotionScale) tokens.Bezier { return m.EaseEmphasizedAccelerate }},
	{"emphasized-decelerate", func(m tokens.MotionScale) tokens.Bezier { return m.EaseEmphasizedDecelerate }},
}

// durationStops orders the duration stops under their CSS names.
var durationStops = []struct {
	name string
	pick func(tokens.MotionScale) time.Duration
}{
	{"x-fast", func(m tokens.MotionScale) time.Duration { return m.DurXFast }},
	{"fast", func(m tokens.MotionScale) time.Duration { return m.DurFast }},
	{"normal", func(m tokens.MotionScale) time.Duration { return m.DurNormal }},
	{"slow", func(m tokens.MotionScale) time.Duration { return m.DurSlow }},
	{"x-slow", func(m tokens.MotionScale) time.Duration { return m.DurXSlow }},
}

// cubicBezier renders a Bezier as the CSS cubic-bezier() function.
func cubicBezier(bz tokens.Bezier) string {
	return fmt.Sprintf("cubic-bezier(%s, %s, %s, %s)",
		fnum(bz.P1[0]), fnum(bz.P1[1]), fnum(bz.P2[0]), fnum(bz.P2[1]))
}

// ms formats a duration as CSS milliseconds.
func ms(d time.Duration) string {
	return strconv.FormatFloat(float64(d)/float64(time.Millisecond), 'f', -1, 64) + "ms"
}

// scaleVars renders the mode-invariant families: fonts, density
// (comfortable — the :root setting), spacing, radius, the dp shadows (the
// opt-in cue for floating transients), and the motion set.
func scaleVars(s Snapshot) []cssVar {
	vars := []cssVar{
		{"--font-family", strconv.Quote(s.Typography.Body.Typeface)},
		{"--font-family-code", strconv.Quote(s.Typography.Code.Typeface)},
	}
	for _, role := range typeRoles {
		style := role.pick(s.Typography)
		vars = append(vars,
			cssVar{"--font-" + role.name + "-size", px(style.Size)},
			cssVar{"--font-" + role.name + "-line-height", px(style.LineHeight)},
			cssVar{"--font-" + role.name + "-weight", strconv.Itoa(style.Weight)},
		)
	}
	vars = append(vars, densityVars(tokens.Comfortable)...)
	for _, key := range spaceKeys {
		vars = append(vars, cssVar{"--space-" + key.name, px(key.pick(s.Spacing))})
	}
	for _, key := range radiusKeys {
		vars = append(vars, cssVar{"--radius-" + key.name, px(key.pick(s.Radius))})
	}
	for _, role := range easeRoles {
		vars = append(vars, cssVar{"--ease-" + role.name, cubicBezier(role.pick(s.Motion))})
	}
	for _, stop := range durationStops {
		vars = append(vars, cssVar{"--duration-" + stop.name, ms(stop.pick(s.Motion))})
	}
	// The focus ring's band width, mode-invariant, which is why it is here
	// and the ring's COLOUR is not: the ring is drawn in
	// --platform-keyboard-focus-indicator, which flips with the appearance.
	// The platform's measured disabled coverage sits beside it: a switched-off
	// control is its own fill at that coverage over the surface it stands on,
	// which is a number rather than a colour and belongs to no appearance.
	// The dialog's corner joins them for the same reason: it is the sheet's
	// own measured radius, identical in both appearances, and it is not a
	// stop on the radius scale.
	vars = append(vars,
		cssVar{"--focus-ring-width", px(focusRingWidthDp)},
		cssVar{"--disabled-coverage", coverage(tokens.DisabledCoverage)},
		cssVar{"--dialog-corner", px(dialogCornerDp)},
		cssVar{"--dialog-button-width", px(dialogButtonWidthDp)},
		cssVar{"--dialog-footer-air", px(dialogFooterAirDp)},
		cssVar{"--navbar-band", px(navbarBandDp)},
	)
	return vars
}

// navbarBandDp is the depth of the toolbar band a navbar stands in — the
// same reading patterns/pane carries (pane.BandDp) and patterns/shell hands
// the bar. It takes no density: the band is the platform's, settled by where
// the window's control buttons stand, and no setting of how tightly a window
// sets its rows moves it.
//
// MEASURED: the platform draws the window's control circles nineteen px in
// from the glass on both axes and the circle is fourteen across, so the band
// that holds them centred is 2*19 + 14 = 52 — the band every stored toolbar
// capture reads, 8 px above a 36 px control and 8 below it.
const navbarBandDp = 52

// dialogCornerDp is the radius a dialog's surface is rounded at — the same
// reading patterns/dialog draws (dialog.go, dialogCornerDp).
//
// MEASURED, save-dialog-{light,dark}.png, the sheet's own corner: a circle
// fitted to the sub-pixel leading edge the per-row coverage gives, the
// sheet's hard-edged extremes pinned at x 165.000 and y 188.000. Light
// r = 27.05, dark r = 27.04, rms 0.37 px over 26 rows apiece, and the
// circular coverage of the corner block that differs least from the
// capture's is r = 27 in both appearances.
const dialogCornerDp = 27

// dialogButtonWidthDp is the width a dialog's footer lays each of its
// actions out in — the same reading patterns/dialog spends (dialog.go,
// dialogButtonWDp).
//
// MEASURED, save-dialog-{light,dark}.png: that sheet's two answers span
// x 359-432 and x 441-514 — 74 px apiece, 8 apart (the footer's own S2 gap)
// and 20 from the sheet's trailing edge and its foot (the dialog's S5
// inset). It is the platform's minimum for a dialog button: a title that
// does not fit widens its button by its own measure, which is what a
// min-width states and a width would not.
const dialogButtonWidthDp = 74

// dialogFooterAirDp is the clear air between a decision's footer hairline and
// the actions standing under it — the same reading patterns/dialog draws
// (dialog.go, footerAirDp).
//
// MEASURED, save-dialog-{light,dark}.png: the band under that sheet's second
// hairline runs y 480-544, 65 px, and its push buttons run y 501-524 — 21
// clear rows above and 20 below. The 20 is the sheet's own S5 inset, which the
// dialog already spends; the 21 is that inset plus the half pixel an exact
// centring of a 24 px control in a 65 px band leaves.
const dialogFooterAirDp = 21

// focusRingWidthDp is the focus ring's band width — the 4 dp every control in
// this library draws (components/internal/focus.Width), half of it past the
// control's own box and half over the control's outermost band. It is
// identical in every variant because keyboard visibility is not a matter of
// prominence, and identical at every density because a ring is a keyboard
// affordance rather than an ornament.
//
// MEASURED, save-dialog-{light,dark}.png, the focused "Save As:" field: four
// px on every side of a box running x 264-495, hard-edged, straddling the box.
const focusRingWidthDp = 4

// coverage formats a 0-255 coverage as a CSS percentage, which is the form
// color-mix() takes it in: a rule states the platform's own colour at the
// platform's own coverage and lets the browser composite it over whatever is
// beneath, exactly as theme/color.Fade and Flatten do on the Gio side.
func coverage(a uint8) string {
	return strconv.FormatFloat(math.Round(float64(a)/255*1e4)/100, 'f', -1, 64) + "%"
}

// densityVars renders one density setting's per-setting metrics. The :root
// block carries tokens.Comfortable's; the .compact override block carries
// tokens.Compact's. A control's pointer target is not among them because it
// is not a metric of its own: a control's target is the box it draws, which
// --density-control-height already gives.
func densityVars(d tokens.Density) []cssVar {
	var vars []cssVar
	for _, m := range densityMetrics {
		vars = append(vars, cssVar{"--density-" + m.name, px(m.pick(d))})
	}
	return vars
}

// block renders one selector's declarations.
// kindOther is the Claude Design pane's kind marker for custom properties
// its token classifier cannot type on its own — the easing curves and
// durations. Without the marker the pane's self-check re-adds it by hand on
// every pass and the next regeneration wipes it again; emitting it here is
// the durable half of that handshake.
const kindOther = "/* @kind other */"

func block(b *strings.Builder, selector string, vars []cssVar) {
	b.WriteString(selector)
	b.WriteString(" {\n")
	for _, v := range vars {
		if strings.HasPrefix(v.name, "--ease-") || strings.HasPrefix(v.name, "--duration-") {
			fmt.Fprintf(b, "  %s: %s; %s\n", v.name, v.value, kindOther)
		} else {
			fmt.Fprintf(b, "  %s: %s;\n", v.name, v.value)
		}
	}
	b.WriteString("}\n")
}

// stylesCSS renders the full token sheet: the platform's light set and
// every mode-invariant scale under :root, the platform's dark set under
// .dark, and the compact density metrics under .compact. The two class
// blocks are orthogonal switches — .dark flips the colours, .compact flips
// the per-setting density metrics — so a surface can be any of the four
// combinations.
func stylesCSS(s Snapshot) string {
	var b strings.Builder
	b.WriteString("/* Generated by theme/export (cmd/vg-tokens). Do not edit. */\n\n")
	// The faces behind --font-family and --font-family-code, self-hosted in
	// the bundle's fonts/ directory: the same Roboto regular and medium the
	// Gio applications embed, and the font repo's Roboto Mono. Without these
	// rules the design surface renders every specimen in a substitute face —
	// claude.ai/design flags the family as a missing brand font — and a
	// mirror scored against substitute-shaped text measures the machine, not
	// the mirror. Weights 400 and 500 are the only ones the token sheet uses.
	fontFace := func(family, weight, file string) {
		fmt.Fprintf(&b, "@font-face {\n  font-family: %s;\n  font-weight: %s;\n  font-style: normal;\n  src: url(\"fonts/%s\") format(\"truetype\");\n}\n", strconv.Quote(family), weight, file)
	}
	fontFace("Roboto", "400", "roboto-regular.ttf")
	fontFace("Roboto", "500", "roboto-medium.ttf")
	fontFace("Roboto Mono", "400", "robotomono-regular.ttf")
	b.WriteString("\n")
	light := append(platformVars(s.PlatformLight), toolbarShadowVars(s.PlatformLight)...)
	light = append(light, helpTagVars(s.PlatformLight)...)
	block(&b, ":root", append(light, scaleVars(s)...))
	b.WriteString("\n")
	dark := append(platformVars(s.PlatformDark), toolbarShadowVars(s.PlatformDark)...)
	block(&b, ".dark", append(dark, helpTagVars(s.PlatformDark)...))
	b.WriteString("\n")
	block(&b, ".compact", densityVars(tokens.Compact))
	b.WriteString("\n")
	b.WriteString(componentClasses)
	return b.String()
}

// componentClasses is the class layer: the component vocabulary the design surface composes screens from, defined
// entirely over the tokens above.
//
// It mirrors the Gio components, which are the sources of truth, and since
// Phase CE every colour in it is the platform's own name for what that
// element is on the platform — the same mapping components/button,
// components/input, components/badge and the patterns took. Nothing is
// derived here: every value is a platform name.
//
// A coverage composites the same on both sides, which is what lets the
// sheet name a platform colour and stop. AppKit's labels, seams, overlays
// and focus ring are a colour at a coverage over whatever lies beneath; a
// browser composites #rrggbbaa in encoded sRGB, and so does the platform,
// and so does theme/color.Flatten, which is what the Gio side calls before
// it hands the rasterizer an opaque fill. So a rule may name the coverage
// directly and let the browser do the flattening — with one geometric
// proviso: the Gio side flattens each name onto the surface the component
// actually stands on (its Surface property), and CSS composites a
// translucent border or outline over whatever the painting order puts
// under it. Where the two agree — a hairline over the control's own fill —
// the rule lets the element's background paint under the border, as CSS
// does by default. Where the Gio side flattens onto the surface INSTEAD of
// the control's fill — the text field's focus ring, the checkbox's edge —
// the rule sets background-clip: padding-box, so the fill stops at the
// padding box and the edge composites over the page. That pair of clips is
// the whole of what replaced the old --surface-* inheritance chain: a
// control no longer asks which level hosts it, because the browser already
// knows what is under the pixel.
//
// The states are the platform's own answers. A press lays
// --platform-press-overlay over whatever fill the variant carries, and
// over the page where it carries none, which is how a ghost gets a fill at
// all. Focus is the ring: --platform-keyboard-focus-indicator at
// --focus-ring-width on the control's own outline, the same band in every
// variant. Disabled fades a fill to the push button's own at
// --disabled-coverage over the surface the control stands on and takes every
// foreground to --platform-disabled-control-text.
//
// The pointer overlays and the switched-off fade are the platform's answers
// too, and this sheet states them the way the components draw them: hover
// lays --platform-hover-overlay over whatever fill the variant carries, a
// press lays --platform-press-overlay there instead, and a switched-off
// control is the push button's own fill at --disabled-coverage over the
// surface it stands on. The switched-off checkbox and radio button take
// --platform-disabled-control-fill, the box's own measured fill. A coverage over a fill is what color-mix() renders
// and what theme/color.Fade computes, so the two sides land on the same
// pixel.
//
// No rule in this layer adds letter spacing. A type role adds no tracking,
// and the library's typeset lays a label out at the role's size, weight and
// line height alone.
//
// Every pointer/keyboard state rule also carries a forcing twin class
// (.is-hover, .is-active, .is-focus, .is-checked) grouped into the same
// rule. A static component page cannot press itself, and duplicating the
// declarations in the page would fork the resolution; a grouped selector
// emitted by this generator shares the exact declarations with the live
// pseudo-class, so a forced specimen provably renders as the live state.
// Disabled needs no twin: the pages force it with the native attribute.
const componentClasses = `/* ---- Component classes ----
   The class vocabulary, built only on the tokens above, and every colour in
   it the platform's own name. .btn mirrors components/button: filled by
   default, .tonal and .ghost the less pronounced variants, states resolved
   exactly as buttonColors resolves them. .input/.select/.checkbox/.radio
   mirror components/input and the trigger components/picker draws for it,
   .badge the inline annotation components/badge draws (the plain category
   title and the four statuses; the close mark is a Gio interaction and has
   no class here), .card the patterns/card box and .group the patterns/group
   hairline, .table the patterns/table grid, the navigation family —
   .navbar, .tabs, .sidebar (patterns) and .crumbs (components/breadcrumb) —
   and the overlay family — .scrim/.dialog (patterns/dialog), .popover,
   .tooltip, .toast — the transient surfaces. Each state rule carries a
   forcing twin class (.is-hover, .is-active, .is-focus, .is-checked) so a
   static page can show the state with the very declarations the live
   pseudo-class applies.

   The button's corner is the radius scale's Md, and Md is what the platform
   draws. MEASURED, save-dialog-{light,dark}.png: a circular fit to the
   per-row coverage of the "Cancel" button's corners, its extremes pinned,
   gives r = 6.11 light (rms 0.088 px) and r = 6.17 dark (rms 0.069), all
   four corners agreeing to the hundredth in both appearances; every circular
   fit in that reference sits above the radius drawn, the platform's corner
   being a continuous curve. */

.btn {
  box-sizing: border-box;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  appearance: none;
  border: none;
  margin: 0;
  text-decoration: none;
  user-select: none;
  white-space: nowrap;
  cursor: pointer;
  min-height: var(--density-control-height);
  padding: 0 var(--density-padding-x);
  border-radius: var(--radius-md);
  font-family: var(--font-family);
  font-size: var(--font-system-font-size);
  line-height: var(--font-system-font-line-height);
  font-weight: var(--font-system-font-weight);
  letter-spacing: 0;
  background: var(--platform-default-button-fill);
  color: var(--platform-alternate-selected-control-text);
}

/* Tonal is the platform's ordinary push button: its own measured fill under
   the control text, with no edge around it — the platform draws none in any
   captured state, the push button's boundary stepping in one row from the
   sheet to its own fill. The title is a coverage the platform states over
   that fill, so the element's background paints under it and the browser
   flattens the two there. */
.btn.tonal {
  background: var(--platform-push-button-fill);
  color: var(--platform-control-text);
}

/* Ghost is the borderless kind: no fill at rest, the control text over
   whatever it stands on, and no edge either. Held, the press overlay
   composites straight onto that surface, which is the only fill a ghost ever
   has. */
.btn.ghost {
  background: transparent;
  color: var(--platform-control-text);
}

/* Icon-only form (components/button drawIconButton): a square the density's
   control height on a side, the symbol --density-symbol-size on a side and
   centred in it, icon.Size's rule. The
   variant reaches the colours and stops there: the square never shrinks. The
   symbol inherits the variant's text colour via currentColor. */
.btn.icon {
  width: var(--density-control-height);
  height: var(--density-control-height);
  min-height: var(--density-control-height);
  padding: calc((var(--density-control-height) - var(--density-symbol-size)) / 2);
}
.btn.icon svg {
  width: 100%;
  height: 100%;
  fill: currentColor;
}

/* The bordered toolbar control (components/button's chrome variant, drawn
   through internal/controlface): a capsule at the toolbar band's own measured
   height - 36 against a dialog control's 24 - cornered at half of it, filled
   with the platform's measured toolbar control fill, rimmed with the
   platform's measured value for that rim (which answers no colour in the
   light appearance, where the platform draws none) and casting the measured
   drop shadow that tells a light control from a light band. The rim is an
   inset ring rather than a border so the control's box does not grow, exactly
   as controlface lays its band ON the shape's outline.

   The shadow's ramp is the linear falloff effects/depth draws, approximated
   by eight stacked spreads each carrying an eighth of the peak, sunk the
   measured offset below the control and reaching the measured reach out (the
   two --toolbar-control-shadow-* lengths). Both flip with the appearance,
   which is why they are emitted per appearance beside the colour set: this is
   the one thing here whose geometry the platform draws differently light and
   dark. */
.btn.chrome {
  min-height: var(--density-toolbar-control-height);
  height: var(--density-toolbar-control-height);
  border: none;
  border-radius: calc(var(--density-toolbar-control-height) / 2);
  padding: 0 var(--space-3);
  background: var(--platform-toolbar-control-fill);
  color: var(--platform-control-text);
  --toolbar-shadow-step: color-mix(in srgb, var(--platform-toolbar-control-shadow) 12.5%, transparent);
  box-shadow:
    0 var(--toolbar-control-shadow-offset) 0 calc(var(--toolbar-control-shadow-reach) / 8) var(--toolbar-shadow-step),
    0 var(--toolbar-control-shadow-offset) 0 calc(var(--toolbar-control-shadow-reach) / 4) var(--toolbar-shadow-step),
    0 var(--toolbar-control-shadow-offset) 0 calc(var(--toolbar-control-shadow-reach) * 3 / 8) var(--toolbar-shadow-step),
    0 var(--toolbar-control-shadow-offset) 0 calc(var(--toolbar-control-shadow-reach) / 2) var(--toolbar-shadow-step),
    0 var(--toolbar-control-shadow-offset) 0 calc(var(--toolbar-control-shadow-reach) * 5 / 8) var(--toolbar-shadow-step),
    0 var(--toolbar-control-shadow-offset) 0 calc(var(--toolbar-control-shadow-reach) * 3 / 4) var(--toolbar-shadow-step),
    0 var(--toolbar-control-shadow-offset) 0 calc(var(--toolbar-control-shadow-reach) * 7 / 8) var(--toolbar-shadow-step),
    0 var(--toolbar-control-shadow-offset) 0 var(--toolbar-control-shadow-reach) var(--toolbar-shadow-step),
    inset 0 0 0 1px var(--platform-toolbar-control-rim);
}
/* A chrome control whose whole title is a symbol: the measured 24 dp mark
   box with the measured 7 dp of clear room a side, so the capsule is 38
   across at the band's own height. */
.btn.chrome.icon {
  width: calc(24px + 2 * 7px);  /* ChromeMarkDp + 2 x ChromeMarkSideDp */
  height: var(--density-toolbar-control-height);
  padding: 0;
}
.btn.chrome.icon svg {
  width: 24px;  /* ChromeMarkDp */
  height: 24px;
  margin: auto;
}

/* Under the pointer the platform lays its hover overlay over whatever fill
   the variant carries, and held its press overlay over that same fill - each
   written as a one-colour gradient layer over the background colour, which is
   how CSS composites a coverage onto a fill in the same space Flatten does,
   and straight onto the page where the variant carries no fill, which is how
   a ghost gets one at all. A press wins over a hover: the two are one answer
   and not two laid on each other, so the held rule stands after the hovered
   one and replaces its layer. */
.btn:hover:not(:disabled), .btn.is-hover {
  background-image: linear-gradient(var(--platform-hover-overlay), var(--platform-hover-overlay));
}
.btn:active:not(:disabled), .btn.is-active {
  background-image: linear-gradient(var(--platform-press-overlay), var(--platform-press-overlay));
}

/* Keyboard focus: the platform's ring, a --focus-ring-width band lying on the
   control's own outline with half of it past the box and half over the box's
   outermost band, so the button's box does not grow and the fill and edge
   under it stay where they are. The same band at the same width in every
   variant - keyboard visibility is not a prominence property. The indicator
   carries a coverage, so the half past the box composites over the page and
   the half on the box over the control's own fill, which is exactly the pair
   of colours focus.Ring is handed on the Gio side. */
.btn:focus-visible, .btn.is-focus {
  outline: var(--focus-ring-width) solid var(--platform-keyboard-focus-indicator);
  outline-offset: calc(var(--focus-ring-width) / -2);
}

/* Disabled is the platform's fade: a variant that carries a fill falls back
   to the push button's own fill at --disabled-coverage over the surface the
   control stands on, and every foreground becomes the platform's disabled
   control text. A switched-off control draws no edge either — the Save
   sheet's switched-off checkbox meets it with a one-pixel ramp and no stroke
   row — so the box is the same one the enabled button draws. A ghost keeps
   its absence of fill: there is nothing to fall back to. */
.btn:disabled {
  cursor: default;
  background: color-mix(in srgb, var(--platform-push-button-fill) var(--disabled-coverage), transparent);
  color: var(--platform-disabled-control-text);
}
.btn.ghost:disabled {
  background: transparent;
  color: var(--platform-disabled-control-text);
}

/* ---- Badge ----
   The inline annotation components/badge draws: the system's own word about
   a thing. A status is the platform's system colour for it, and the badge is
   that colour filled with its content in white — alternateSelectedControlText,
   which is white in both appearances — which is how the platform draws a
   count badge. The fill does not vary with the status beyond the hue and the
   white does not vary at all; never invert the pair, and never tint the
   system colour toward the surface. Neutral is systemGray, the platform
   giving no status colour for "no status".

   It is off the control metrics — no boundary, no minimum height, no vertical
   padding — so its whole height is the small system font's line box. The side
   padding is the S2 stop and the corner the radius scale's Base stop,
   deliberately not the pill, which is a chip's shape.

   The role is the comfortable density's. The sheet re-maps no type role
   under .compact, so the class states the comfortable role and a compact page
   sets its badges in the same one.

   The close mark is a Gio interaction and has no class in this sheet, so a
   badge here carries no gap and no affordance — only the utterance. */
.badge {
  box-sizing: border-box;
  display: inline-flex;
  align-items: center;
  white-space: nowrap;
  padding: 0 var(--space-2);
  border-radius: var(--radius-base);
  font-family: var(--font-family);
  font-size: var(--font-small-system-font-size);
  line-height: var(--font-small-system-font-line-height);
  font-weight: var(--font-small-system-font-weight);
  letter-spacing: 0;
  background: var(--platform-system-gray);
  color: var(--platform-alternate-selected-control-text);
}
.badge.success { background: var(--platform-system-green); }
.badge.warning { background: var(--platform-system-orange); }
.badge.error { background: var(--platform-system-red); }
.badge.info { background: var(--platform-system-blue); }

/* ---- Form controls ----
   Native elements with components/input's resolution applied: the platform's text
   background under its text colour, the measured field edge as the resting
   hairline, the placeholder text for a prompt, the keyboard focus indicator
   focused, and the platform's disabled control text where a control cannot be
   used — the fill staying exactly where it was, because the platform fades
   the wording and leaves the control.

   background-clip is the padding box throughout this family, and that is the
   geometry rather than a style: components/input draws the edge as an outer
   shape with the fill inset inside it, so a focus ring is the platform's
   indicator over the SURFACE the control stands on, not over the control's
   own fill. Clipping the background to the padding box is how CSS composites
   the same pixel. */

/* Text field (components/input textfield.go). The height floor is
   Density.TextFieldHeight, not ControlHeight — the platform draws a field
   taller than the button beside it — and the drawn height is max(that, line box),
   the line centred. The horizontal inset is S3 (12 dp, static: it does not follow
   density) measured from the OUTER edge, so the padding gives back whatever
   the border occupies and the text lands where the Gio side puts it.

   The value carries --platform-label and not --platform-text: MEASURED,
   voicememos-multi-folder-search-2026-09-18.png at 1x, where a typed query
   standing unselected in the toolbar recess plateaus at the label's black at
   216 of 255 over that recess's own fill, to the byte on every channel, where
   an opaque text colour would plateau at black outright. The var carries that
   coverage, so the browser composites it onto the field's own fill exactly as
   the Gio side flattens it.

   The insertion point carries --platform-text-insertion-point, the colour
   the Gio side draws it in. */
.input {
  box-sizing: border-box;
  display: block;
  width: 100%;
  margin: 0;
  appearance: none;
  min-height: var(--density-text-field-height);
  padding: 0 calc(var(--space-3) - 1px);
  border: 1px solid var(--platform-field-edge);
  border-radius: var(--radius-md);
  background: var(--platform-text-background);
  background-clip: padding-box;
  color: var(--platform-label);
  caret-color: var(--platform-text-insertion-point);
  font-family: var(--font-family);
  font-size: var(--font-system-font-size);
  line-height: var(--font-system-font-line-height);
  font-weight: var(--font-system-font-weight);
  letter-spacing: 0;
}
.input::placeholder { color: var(--platform-placeholder-text); opacity: 1; }

/* Focus adds the ring and moves nothing: the field keeps its own edge, its
   own fill and its own insets, and is drawn with the --focus-ring-width band on the
   box it already draws, half past it and half over its outermost band. That
   is the one focus idiom every control in this library has (focus.Ring),
   and the indicator's coverage composites over the page outside the box and
   over the field's own edge and fill inside it. */
.input:focus-visible, .input.is-focus {
  outline: var(--focus-ring-width) solid var(--platform-keyboard-focus-indicator);
  outline-offset: calc(var(--focus-ring-width) / -2);
}
.input:disabled {
  color: var(--platform-disabled-control-text);
}
.input:disabled::placeholder {
  color: var(--platform-disabled-control-text);
}

/* The pop-up trigger (components/picker's form trigger, which
   components/input's dropdown forwards to): a BUTTON and not a field, and
   drawn as the platform's pop-up button rather than as the field beside it.

   MEASURED, save-dialog-{light,dark}.png, the "File Format:" pop-up: the
   control is 24 px tall, the same height the push button beside it draws and
   not the text field's 27; a run down its middle gives the push button's own
   fill from its first row to its last with no darker column at either end, so
   it draws NO edge and its fill meets the surface directly; its title's
   origin is 11 columns in from that fill's edge (the measured twelve less the
   one column of bearing the capture's own first letter carries), five deeper
   than the field's; and the mark's last column stands 9 clear of the trailing
   edge. Because there is no edge column, both insets are spent from the
   fill's own edge and nothing gives a hairline back.

   The pointer states are the pop-up's own. MEASURED,
   control-hover-{light,dark}.png - the Finder toolbar's view pop-up, the
   control drawing this very mark, under the pointer: the platform's hover
   overlay over the fill it stands on. Held, the press overlay over the same
   fill. Switched off, the fill is the push button's at --disabled-coverage
   over the surface the trigger stands on, and every foreground over it
   becomes the platform's disabled control text.

   The trailing room the title is kept clear of is the S3 gap plus the mark's
   own 8 px plus the measured 9 px of clearance - the gap is the trigger's,
   what stops a long value running into the mark, and not one of its two
   ends. */
.select {
  min-height: var(--density-control-height);
  border: none;
  border-radius: var(--radius-md);
  padding: 0 calc(var(--space-3) + 8px + 9px) 0 11px;  /* S3 gap + MarkWDp + PopupMarkTrailDp; PopupLeadDp */
  background-color: var(--platform-push-button-fill);
  background-clip: border-box;
  color: var(--platform-control-text);
}
.select:hover:not(:disabled), .select.is-hover {
  background-image: linear-gradient(var(--platform-hover-overlay), var(--platform-hover-overlay));
}
.select:active:not(:disabled), .select.is-active {
  background-image: linear-gradient(var(--platform-press-overlay), var(--platform-press-overlay));
}
/* Focus is the ring on the edgeless shape the trigger already draws, and
   adds nothing else: the insets and the height do not move. */
.select:focus-visible, .select.is-focus {
  border: none;
  padding: 0 calc(var(--space-3) + 8px + 9px) 0 11px;
  outline: var(--focus-ring-width) solid var(--platform-keyboard-focus-indicator);
  outline-offset: calc(var(--focus-ring-width) / -2);
}
.select:disabled {
  background-color: color-mix(in srgb, var(--platform-push-button-fill) var(--disabled-coverage), transparent);
  background-image: none;
  color: var(--platform-disabled-control-text);
}
.select-wrap { position: relative; display: block; }

/* The mark is the platform's pop-up mark: two chevrons stacked point to
   point, the upper pointing up and the lower down, saying the control holds
   one of several values and never which way its menu goes. A native select
   cannot carry a generated child, so the .select-wrap wrapper draws it.

   MEASURED, save-dialog-{light,dark}.png, both appearances agreeing to the
   pixel: the pair spans 8 columns and 11 rows - each chevron 5 rows with one
   clear row between them - and its last column stands 9 clear of the fill's
   trailing edge. The size is FIXED: the Finder toolbar draws the same 8 by 11
   in a control 36 px tall, so the mark does not scale with what it stands in.
   The arm's weight is the icon set's one measured band, 1.4 px perpendicular,
   which the capture's own 1.36 to 1.44 brackets.

   It is a masked SVG rather than a border-built triangle because the platform
   draws two strokes and not a solid wedge: the mask carries the two chevrons
   at exactly the geometry control.DrawMark strokes, and what shows through is
   the platform's own name for a control's own marks, --platform-control-text
   (MEASURED: the pair's covered pixels read the control text's coverage over
   the trigger's fill to the byte; the secondary label's would land a hundred
   levels away). */
.select-wrap::after {
  content: "";
  position: absolute;
  right: 9px;  /* PopupMarkTrailDp */
  top: 50%;
  margin-top: -5.5px;  /* half MarkHDp */
  width: 8px;   /* MarkWDp */
  height: 11px; /* MarkHDp: two 5-row chevrons and the clear row between */
  background: var(--platform-control-text);
  /* The two chevrons as control.DrawMark strokes them: each arm a V from
     (0,5) to (4,0) to (8,5) closed back along the base, the closing side
     offset by the 1.4 px arm's own weight resolved along the base: 1.7929
     across, which is stroke x sqrt(1+k2)/k, and 2.2411 down at the apex,
     which is stroke x sqrt(1+k2), for the centreline's k = 2h/w = 1.25. The
     lower chevron is the same figure inverted one clear row below it. */
  -webkit-mask: url("data:image/svg+xml,%3Csvg%20xmlns=%22http://www.w3.org/2000/svg%22%20width=%228%22%20height=%2211%22%20viewBox=%220%200%208%2011%22%3E%3Cpath%20d=%22M0%205L4%200L8%205L6.2071%205L4%202.2411L1.7929%205ZM0%206L4%2011L8%206L6.2071%206L4%208.7589L1.7929%206Z%22/%3E%3C/svg%3E") center / 8px 11px no-repeat;
  mask: url("data:image/svg+xml,%3Csvg%20xmlns=%22http://www.w3.org/2000/svg%22%20width=%228%22%20height=%2211%22%20viewBox=%220%200%208%2011%22%3E%3Cpath%20d=%22M0%205L4%200L8%205L6.2071%205L4%202.2411L1.7929%205ZM0%206L4%2011L8%206L6.2071%206L4%208.7589L1.7929%206Z%22/%3E%3C/svg%3E") center / 8px 11px no-repeat;
  pointer-events: none;
}
.select-wrap:has(.select:disabled)::after {
  background: var(--platform-disabled-control-text);
}

/* Checkbox (components/input checkbox.go): the 16 dp symbol the Save panel
   measures, centred in the density's checkbox row - the square footprint the
   platform gives a pointer, 22 dp comfortable against the push button's 24
   and the list row's 20. The symbol does not follow density and the footprint
   does, so the slack around it is written as the margin that centres it;
   nothing else in this family moves with the density.

   The corner is the measured 5 dp: a circular fit to the per-row coverage of
   the switched-off boxes' corner ramp in save-dialog-{light,dark}.png answers
   5.04 and 5.34 against the same fit's habit of sitting a fifth over
   everywhere in that reference.

   Unchecked, the box is one fill and no edge: the platform's separator over
   the surface the box stands on, darker in light and lighter in dark. MEASURED,
   the find bar's Replace box in both schemes: its fill is the separator over
   the bar, to the byte. The unselected radio button is the same fill on a
   circle, with no edge. The border keeps its width in transparent, so the
   drawn symbol does not move.

   Checked, the box is the platform's accent under a check mark in
   alternateSelectedControlText, because a fill says a colour was applied and
   only the mark says what that means: a column of fills carries completion in
   hue alone, which is the one channel a reader may not have.

   The mark is drawn, not encoded. It is the platform's measured mark: 10 x 10
   px, 3 px in from each side, a stroke 2.06 px wide with its long arm at
   56.6 degrees. Gio strokes its centre line (4.07,8.80) -> (6.93,12.03) ->
   (11.73,4.75) on the 16 px symbol with round caps and joins. Each arm is one
   background layer: a band 2.06 px wide (+/-1.03 either side of the 50%
   line) on the diagonal of a box sized to the arm. A corner keyword aims the
   gradient, so its 50% line runs through the box's other two corners at any
   aspect: "to top right" for the short "\" arm and "to bottom right" for the
   long "/" one. Each box is the arm grown by half the band along its own
   axis, so the box's corners are the caps' tips:
     short arm: 4.226 x 4.772 px at 3.387,8.029   (4.07,8.80)->(6.93,12.03)
     long arm:  5.934 x 9.000 px at 6.363,3.890   (6.93,12.03)->(11.73,4.75)
   CSS has no line cap, so the caps come out pointed at those tips rather
   than rounded, a sub-pixel difference at this size. background-origin is
   the border box so the coordinates are the 16 px symbol the Gio side draws
   on, not the 14 px inside the transparent border. */
.checkbox, .radio {
  box-sizing: border-box;
  appearance: none;
  flex: none;
  width: 16px;  /* checkboxBoxSize / radioCircleSize: 16 dp, measured */
  height: 16px;
  /* The slack the density's footprint holds around the symbol, which is what
     centres it in the row and what a pointer is given. */
  margin: calc((var(--density-checkbox-row-height) - 16px) / 2);
  border: 1px solid transparent;  /* no edge; the width keeps the symbol in place */
  background-color: var(--platform-separator);  /* uncheckedFill */
  background-clip: border-box;
  cursor: pointer;
}
/* Focus is the same ring every other control has, in the slack the
   footprint holds around the symbol - so nothing about the control moves
   when it takes the keyboard. MEASURED, checkbox-focused-{light,dark}.png:
   the checkbox's ring is 3 px outside the box and 1 px over it. No capture
   holds a focused radio button, so the radio button takes the field's
   placement, 2 px outside and 2 px over: that placement is unmeasured for
   the radio button. */
.checkbox:focus-visible, .checkbox.is-focus {
  outline: var(--focus-ring-width) solid var(--platform-keyboard-focus-indicator);
  outline-offset: -1px;  /* checkboxRingOver: 1 dp, measured */
}
.radio:focus-visible, .radio.is-focus {
  outline: var(--focus-ring-width) solid var(--platform-keyboard-focus-indicator);
  outline-offset: calc(var(--focus-ring-width) / -2);
}
.checkbox {
  border-radius: 5px;  /* checkboxCornerRadius: measured */
}
.checkbox:checked, .checkbox.is-checked {
  border-color: var(--platform-accent-fill);
  background-color: var(--platform-accent-fill);
  background-clip: border-box;
  background-image:
    linear-gradient(to top right, transparent calc(50% - 1.03px), var(--platform-alternate-selected-control-text) calc(50% - 1.03px), var(--platform-alternate-selected-control-text) calc(50% + 1.03px), transparent calc(50% + 1.03px)),
    linear-gradient(to bottom right, transparent calc(50% - 1.03px), var(--platform-alternate-selected-control-text) calc(50% - 1.03px), var(--platform-alternate-selected-control-text) calc(50% + 1.03px), transparent calc(50% + 1.03px));
  background-origin: border-box;
  background-repeat: no-repeat;
  background-position: 3.387px 8.029px, 6.363px 3.890px;
  background-size: 4.226px 4.772px, 5.934px 9.000px;
}
/* Switched off, the symbol is ONE FILL AND NO EDGE at all. MEASURED,
   save-panel-untinted-{light,dark}.png: both switched-off "Options:"
   checkboxes read --platform-disabled-control-fill, and neither box draws an
   edge column in either appearance. No capture
   holds a switched-off radio button, so it takes the box's fill. The border is
   kept at its width in transparent so the symbol's drawn box does not move. Checked, the mark takes the colour the
   switched-off title beside it takes, the platform's tertiary label, no
   stored capture holding a switched-off checked box. */
.checkbox:disabled, .radio:disabled {
  cursor: default;
  border-color: transparent;
  background-color: var(--platform-disabled-control-fill);
  background-clip: border-box;
}
.checkbox:checked:disabled, .checkbox.is-checked:disabled {
  background-image:
    linear-gradient(to top right, transparent calc(50% - 1.03px), var(--platform-tertiary-label) calc(50% - 1.03px), var(--platform-tertiary-label) calc(50% + 1.03px), transparent calc(50% + 1.03px)),
    linear-gradient(to bottom right, transparent calc(50% - 1.03px), var(--platform-tertiary-label) calc(50% - 1.03px), var(--platform-tertiary-label) calc(50% + 1.03px), transparent calc(50% + 1.03px));
}

/* Radio (components/input radio.go): the same 16 dp symbol as a circle.
   Unselected is the unchecked box's fill on the circle: the platform's
   separator over the surface the disc stands on, with no edge. MEASURED,
   system-settings-radios-{light,dark}.png and
   finder-view-options-{light,dark}.png: one fill from edge to edge, the
   separator over its surface to the byte.

   Selected is the accent fill the platform draws, measured per appearance,
   filling the whole disc with the dot in
   alternateSelectedControlText at its centre - one fill and one mark, exactly
   the Gio nested ellipses, and no gap ring.

   The dot is 5 dp across, MEASURED off System Settings' selected radio in
   both appearances: a least-squares circle fitted to the white dot's
   sub-pixel edges reads 5.00 px across inside a 16 px disc - five sixteenths
   of the symbol, not the half a fill drawn to the symbol's own ratio would
   give. */
.radio { border-radius: var(--radius-full); }
.radio:checked, .radio.is-checked {
  border-color: var(--platform-accent-fill);
  background: radial-gradient(circle, var(--platform-alternate-selected-control-text) 2.5px, var(--platform-accent-fill) 2.5px); /* radioDotSize: 5 dp, measured */
  background-clip: border-box;
}
.radio:checked:disabled, .radio.is-checked:disabled {
  background: radial-gradient(circle, var(--platform-tertiary-label) 2.5px, var(--platform-disabled-control-fill) 2.5px);
  background-clip: border-box;
}

/* ---- Card and group ----
   The two are one ruling with two answers, and both are the platform's.
   patterns/card singles something out: the grouped box System Settings draws
   — a small step of fill from the surface it stands on, darker in the light
   appearance and lighter in the dark one, with NO hairline and no shadow. The
   step is the whole of what does the singling out. patterns/group divides the
   page: a separator hairline around related components, taking the fill of
   the surface the group is in, so it declares no background at all.

   Both carry radius Lg, an S4 inset and S3 gaps between the slots — exactly
   drawCard's rad.Lg / sp.S4 / sp.S3. The group's line lies inside its bounds
   where the CSS border does, so its padding gives the border's 1px back and
   the slots land where the Gio inset puts them; the card has no line to give
   back. Neither styles slot text of its own: the Gio card draws no text at
   all, and the group draws only its own title. */
.card {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  padding: var(--space-4);
  border: none;
  border-radius: var(--radius-lg);
  background: var(--platform-card-fill);
  color: var(--platform-label);
}
.group {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  padding: calc(var(--space-4) - 1px);
  border: 1px solid var(--platform-separator);
  border-radius: var(--radius-lg);
  color: var(--platform-label);
}
/* The group's own title: top-leading, inside the hairline, as the first row
   of the group's stack — the platform's idiom for a section header over a
   bordered container, and not the fieldset legend cut into the top line,
   which has no native counterpart and does not survive a Lg corner. The
   section heading role in the platform's secondary label: a group's own name
   is set under the content it names. */
.group-title {
  font-size: var(--font-section-heading-size);
  line-height: var(--font-section-heading-line-height);
  font-weight: var(--font-section-heading-weight);
  letter-spacing: 0;
  color: var(--platform-secondary-label);
}

/* ---- Table ----
   patterns/table: the grid is printed on the platform's content fill, which
   is what a list, a table and a text view all stand on there, and the header
   band takes no fill of its own — on this platform a table's header is the
   content's fill under the header text, closed by a separator along its foot.
   Header and body rows are each exactly Density.RowHeight tall — the
   platform's stacked row, 20 dp comfortable, which is shorter than a control
   — so .compact re-pitches the whole grid. Every body row closes with the
   platform's grid colour drawn inside its own height; the header's foot is
   the separator over the content fill. Cells inset horizontally by S3
   (cellPadDp, 12 dp — static, the same inset rule the input uses); body text
   is the system font in the platform's label (RenderTextCell), header text the
   platform's header text. Every second body row is laid on the platform's
   alternating content background, which is what Finder's list view draws.
   Sort is a 10 dp chevron in the header's own foreground at
   the header's right inset (drawSortChevron), drawn on the active column only
   — .sort-asc / .sort-desc on a .sortable header. */
.table {
  box-sizing: border-box;
  border-collapse: separate;
  border-spacing: 0;
  table-layout: fixed;
  width: 100%;
  background: var(--platform-control-background);
  color: var(--platform-label);
  font-family: var(--font-family);
  font-size: var(--font-system-font-size);
  line-height: var(--font-system-font-line-height);
  font-weight: var(--font-system-font-weight);
  letter-spacing: 0;
}
.table th, .table td {
  box-sizing: border-box;
  height: var(--density-row-height);
  padding: 0 var(--space-3);
  box-shadow: inset 0 -1px 0 var(--platform-grid);
  text-align: left;
  vertical-align: middle;
  white-space: nowrap;
  overflow: hidden;
}
/* The rule that closes a row is an inset shadow rather than a border,
   because a table cell's height is its content's floor: a 1 dp border would
   add a pixel to every row and walk the whole grid off the platform's pitch.
   Drawn inside the row's own height, which is where drawRow draws it. */
.table tbody tr:nth-child(even) td {
  background: var(--platform-alternating-content-background);
}
.table th {
  position: relative;
  background: var(--platform-control-background);
  box-shadow: inset 0 -1px 0 var(--platform-separator);
  color: var(--platform-header-text);
  font-size: var(--font-system-font-size);
  line-height: var(--font-system-font-line-height);
  font-weight: var(--font-system-font-weight);
  letter-spacing: 0;
}
.table th.sortable { cursor: pointer; }
.table th.sort-asc::after, .table th.sort-desc::after {
  content: "";
  position: absolute;
  right: var(--space-3);
  top: 50%;
  transform: translateY(-50%);
  width: 0;
  height: 0;
  border-left: 5px solid transparent;  /* 10 dp chevron width */
  border-right: 5px solid transparent;
}
.table th.sort-asc::after { border-bottom: 5px solid var(--platform-header-text); }  /* 5 dp tall, apex up */
.table th.sort-desc::after { border-top: 5px solid var(--platform-header-text); }

/* ---- Navigation ----
   The four navigation patterns. All four stand on the chrome: the platform's
   sidebar material, which is a shade off the content in both appearances and
   is what a navbar, a tab strip and a rail are filled with. Two flush regions
   cannot be told apart by fill in the light appearance — the chrome material
   IS the content's white there — so the region above or leading draws the
   separator that says where it ends, inside its own bounds: the navbar's
   foot, the tab strip's foot, the rail's trailing edge. None of the four
   tints under the pointer: the platform tints neither a list row nor a
   sidebar row, and this is the measured absence rather than an omission. What
   they do draw is selection — the 2 dp underline on a link or a tab, the
   selected row's own fill on a rail — in the platform's selection colour,
   which follows the user's accent. */

/* Navbar (patterns/navbar navbar.go): a horizontal chrome bar. drawNavbar
   fills it with the platform's sidebar material and draws it at the toolbar
   band's depth, the variable --navbar-band (pane.BandDp, 52 px), which takes
   no density. The bar has no vertical inset: each slot is centred in the
   band. Its horizontal inset is S4. Slots run brand, centred links, actions; the
   links row centres in the space brand and actions leave over (that space
   halved), which margin-inline auto reproduces exactly. The foot hairline is
   an inset shadow rather than a border, because the Gio side paints it over
   the bar's own bottom pixel without insetting the slots above it. */
.navbar {
  box-sizing: border-box;
  display: flex;
  align-items: center;
  height: var(--navbar-band);
  padding: 0 var(--space-4);
  background: var(--platform-sidebar-material);
  box-shadow: inset 0 -1px 0 var(--platform-separator);
  color: var(--platform-label);
}
.navbar-links {
  display: flex;
  align-items: center;
  gap: var(--space-2);  /* linksRow's HSpacer(sp.S2) between link cells */
  margin-inline: auto;  /* the leftover space, halved on either side */
}

/* A link cell (navbar.go linkWidget): the system font in the platform's label,
   in a cell of the toolbar control height. The title is centred above a 2 dp
   underline slot along the bottom edge, with S3 padding either side. The
   Active link fills the slot with the platform's selection colour — the
   underline runs the full cell width, padding included, exactly the
   image.Rect the Gio side fills. */
.navbar-link, .tab {
  box-sizing: border-box;
  display: inline-flex;
  align-items: center;
  appearance: none;
  margin: 0;
  border: none;
  background: transparent;
  text-decoration: none;
  user-select: none;
  white-space: nowrap;
  cursor: pointer;
  font-family: var(--font-family);
  font-size: var(--font-system-font-size);
  line-height: var(--font-system-font-line-height);
  font-weight: var(--font-system-font-weight);
  letter-spacing: 0;
  color: var(--platform-label);
  border-bottom: 2px solid transparent;  /* underlineDp: the underline slot */
}
.navbar-link {
  min-height: var(--density-toolbar-control-height);
  padding: 0 var(--space-3);
}
.navbar-link.selected, .tab.selected {
  border-bottom-color: var(--platform-selected-content-background);
}

/* Tabs (patterns/tabs tabs.go): the strip has no fill of its own. It
   declares no background, so it shows the fill of the region it is in,
   and the separator along its foot lies over that fill — the Go side
   flattens the separator onto the fill it is handed, which is the same
   colour. The strip is exactly ControlHeight tall (drawTabs pins stripH
   to the density), each cell its title plus 2*S3 horizontal padding with
   the title centred in the height that remains above the 2 dp underline
   slot — which border-box centring reproduces. The selected cell fills the
   slot with the platform's selection colour; the active tab's content is
   the caller's and stands on the same fill. */
.tabs {
  box-sizing: border-box;
  display: flex;
  align-items: stretch;
  height: var(--density-control-height);
  box-shadow: inset 0 -1px 0 var(--platform-separator);
}
.tab {
  height: 100%;
  padding: 0 var(--space-3);
  justify-content: center;
}

/* Sidebar (patterns/sidebar sidebar.go): a vertical chrome rail at the
   pattern's two contractual widths — 220 dp expanded, 48 dp collapsed
   (sidebar.ExpandedWidth and collapsedDp: component constants, deliberately
   not tokens and not density-responsive; a different rail copies the
   pattern). The 220 is MEASURED: the pane in
   voicememos-multi-folder-2026-09-18.png spans x 64–283, and
   patterns/sidebar owns that reading — the Go side reads it there and
   restates it nowhere. It draws no line down its trailing edge — the platform's sidebar
   is an inset pane, and its rim and shadow are what part it from the content
   (patterns/pane draws both). The toggle row is ControlHeight;
   every item row is the sidebar's OWN row height, the pattern's RowHeight
   rather than the density scale's, because a chrome rail draws a taller row
   than a content list. The whole rail is one keyboard stop — the
   focus ring belongs to the rail, and the Arrow keys move .selected — so the
   ring rule below targets .sidebar itself, not the rows. */
.sidebar {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  width: 220px;  /* sidebar.ExpandedWidth */
  background: var(--platform-sidebar-material);
  color: var(--platform-label);
  overflow: hidden;
}
.sidebar.collapsed { width: 48px; }  /* collapsedDp */

/* The collapse affordance (drawToggle): a full-width ControlHeight row with
   the icon set's sidebar mark centred in it at icon.Size — the density's
   symbol size — in the platform's
   secondary label. Pointer-only, never a Tab stop. */
.sidebar-toggle {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  height: var(--density-control-height);
  cursor: pointer;
}
.sidebar-toggle::after {
  content: "";
  width: var(--density-symbol-size);
  height: var(--density-symbol-size);
  background: var(--platform-secondary-label);
}

/* An item row (drawItem): a symbol, a title and, at the trailing end, a count
   when the entry has one. The symbol stands in a 24 dp square set 17 in from
   the rail's leading edge, the title starts at 48 in, and the
   count's trailing edge is 17 in from the rail's trailing edge; each part is
   vertically centred, one line, clipped rather than wrapped — which is also
   what hides the title and the count at the collapsed width. The symbol is drawn in
   the sidebar's own measured symbol colour, which stands stronger than the
   title beside it. A selected row has the platform's sidebar pill, and on it the
   symbol, the title and the count all take the foreground the platform pairs
   with that fill; nothing else moves, and nothing tints under the pointer.

   The row height, the pill's inset and its corner, the three columns and the
   heading's block are MEASURED off the organization's macOS reference
   (patterns/sidebar RowHeight, SelectionInset, SelectionRadius, SymbolBox,
   SymbolInset, TitleInset, CountInset, SectionHeight, SectionInset,
   SectionBaseline): Finder's and Voice Memos' selected sidebar rows span 32 px
   at 1x, the pill is inset 10 from each edge of the rail, and a circular fit
   to its corner reads 8; Voice Memos' folder mark is centred on 29 in from the
   pane's edge, its names start at 48 and its counts end 17 in from the
   trailing edge. */
.sidebar-item {
  box-sizing: border-box;
  position: relative;
  z-index: 0;
  flex: none;
  display: flex;
  align-items: center;
  height: 32px;  /* RowHeight */
  overflow: hidden;
  white-space: nowrap;
  cursor: pointer;
  font-family: var(--font-family);
  font-size: var(--font-system-font-size);
  line-height: var(--font-system-font-line-height);
  font-weight: var(--font-system-font-weight);
  letter-spacing: 0;
  color: var(--platform-label);
  text-decoration: none;
  user-select: none;
}
/* The pill is a layer behind the row's own content rather than the row's
   fill, because it is inset from the rail while the icon column and the
   title are not. */
.sidebar-item.selected {
  color: var(--platform-alternate-selected-control-text);
}
.sidebar-item.selected::before {
  content: "";
  position: absolute;
  inset: 0 10px;  /* SelectionInset */
  z-index: -1;
  border-radius: 8px;  /* SelectionRadius */
  background: var(--platform-sidebar-selection);
}
/* A sidebar whose list does not hold the keyboard draws the platform's other
   pill: the grey one, with the title, the symbol and the count on it in the
   accent as the platform's vibrancy lands it there. Both are MEASURED off
   finder-sidebar-unfocused-{light,dark}.png, where the pill keeps the
   emphasized one's geometry exactly. */
.sidebar.unfocused .sidebar-item.selected,
.sidebar.unfocused .sidebar-item.selected .sidebar-item-icon,
.sidebar.unfocused .sidebar-item.selected .sidebar-item-count {
  color: var(--platform-sidebar-selection-unemphasized-label);
}
.sidebar.unfocused .sidebar-item.selected::before {
  background: var(--platform-sidebar-selection-unemphasized);
}
.sidebar-item-icon {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;  /* SymbolBox */
  height: 100%;
  margin-left: 17px;  /* SymbolInset */
  margin-right: 7px;  /* TitleInset less SymbolInset and SymbolBox */
  color: var(--platform-sidebar-symbol);
}
.sidebar-item.selected .sidebar-item-icon {
  color: var(--platform-alternate-selected-control-text);
}
/* Collapsed a row is its symbol and nothing else: drawItem returns after the
   symbol, so the title, the count and the section heading are not drawn at
   all, and the symbol box is centred in the rail rather than set at the
   leading inset. */
.sidebar.collapsed .sidebar-item-icon {
  margin-left: calc((48px - 24px) / 2);  /* collapsedDp less SymbolBox, halved */
  margin-right: 0;
}
.sidebar.collapsed .sidebar-item-title,
.sidebar.collapsed .sidebar-item-count,
.sidebar.collapsed .sidebar-section {
  display: none;
}
/* A row with no symbol still starts its title at the same column, so the
   names of a list whose entries differ still line up. */
.sidebar-item-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.sidebar-item-title:first-child { margin-left: 48px; }  /* TitleInset */
.sidebar-item-count {
  flex: none;
  margin-left: var(--space-2);
  margin-right: 17px;  /* CountInset */
  color: var(--platform-sidebar-count);
}
.sidebar-item.selected .sidebar-item-count {
  color: var(--platform-alternate-selected-control-text);
}

/* A section's heading: set small in the platform's secondary label,
   17 in from the rail's leading edge, its baseline 30 down a block of 42,
   and parted from the rows around it by that air alone — the platform draws
   no line there and neither does this.

   A sheet cannot place a baseline, so what is written is where the library's
   own placement puts the line box: 30 less the role's ascent inside its line
   box. Roboto at 11 dp draws its line 14 px tall, taller than the role's
   13 dp, and its ascent in that line is 11, so the line box starts at 19. */
.sidebar-section {
  box-sizing: border-box;
  flex: none;
  display: flex;
  align-items: flex-start;
  height: 42px;  /* SectionHeight */
  padding: 19px 17px 0;  /* SectionBaseline less the role's ascent; SectionInset */
  font-family: var(--font-family);
  font-size: var(--font-small-section-heading-size);
  line-height: var(--font-small-section-heading-line-height);
  font-weight: var(--font-small-section-heading-weight);
  letter-spacing: 0;
  color: var(--platform-secondary-label);
  user-select: none;
}

/* Breadcrumb (components/breadcrumb breadcrumb.go): a row of system-font
   places parted by the icon set's chevron, drawn as the platform's path bar.
   Every place is set in the platform's label, the one before the last as
   much as the last, and which place you are at is told by standing last and
   answering nothing — so no rule here colours a place by its position. The
   pointer over the row stays the arrow, as it does over the platform's path
   bar; the pointing hand belongs to links in the content. The gap is the
   row's own stated one: 8 px clear of the chevron's drawn figure on each
   side, of which the square the mark stands in already leaves 6.67, so the
   row lays out the 1.33 that is left. */
.crumbs {
  display: flex;
  align-items: center;
  gap: 1.33px;   /* the stated 8 less the 6.67 the mark box leaves clear */
  font-family: var(--font-family);
  font-size: var(--font-system-font-size);
  line-height: var(--font-system-font-line-height);
  font-weight: var(--font-system-font-weight);
  letter-spacing: 0;
}
.crumb {
  color: var(--platform-label);
  text-decoration: none;
  white-space: nowrap;
  cursor: default;
}

/* The chevron separator: the one right-pointing chevron the icon set draws,
   in the platform's secondary label, standing in the 20 px square the
   library gives a mark beside text (DefaultChevron). It is drawn as two
   borders of a square turned a quarter less an eighth, at the side that
   brings the covered figure out at the mark's own 6.7 by 11.7 px at 1x; the
   turn leaves that figure 2.42 px right of the square's middle, which the
   shift takes back, so the mark stands centred in its box as it does in the
   drawing. */
.crumb-sep {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;   /* DefaultChevron */
  height: 20px;
}
.crumb-sep::before {
  content: "";
  box-sizing: border-box;
  width: 8.25px;
  height: 8.25px;
  border-right: 1.4px solid var(--platform-secondary-label);
  border-bottom: 1.4px solid var(--platform-secondary-label);
  transform: translateX(-2.42px) rotate(-45deg);
}

/* The keyboard ring, identical to every other control's: per-cell for the
   navbar, tabs and breadcrumb (each cell is its own Clickable focus tag); on
   the rail itself for the sidebar, whose single stop is the item list. */
.navbar-link:focus-visible, .navbar-link.is-focus,
.tab:focus-visible, .tab.is-focus,
.crumb:focus-visible, .crumb.is-focus,
.sidebar:focus-visible, .sidebar.is-focus {
  outline: var(--focus-ring-width) solid var(--platform-keyboard-focus-indicator);
  outline-offset: calc(var(--focus-ring-width) / -2);
}

/* ---- Overlays ----
   The transient surfaces: the scrimmed dialog (patterns/dialog), the
   unscrimmed popover (patterns/popover), the tooltip (components/tooltip) and
   the floating toast (components/toast, stood in a column by
   patterns/notifications). On this platform a floating surface is filled with
   the window's own background, and what says it floats is the measured
   shadow — not a lighter fill, and not a level. The popover carries the
   separator around its fill as well, because a still surface flush against
   the plane behind it needs the line; the dialog does not, the scrim being
   what parts it. The tooltip draws the help tag's own edge, rim and shadow.

   The shadow is a measurement rather than a blur radius: it stands at the
   platform's floating shadow at the surface's edge and falls LINEARLY to
   nothing 24 px out (effects/depth, fitted to the stored sidebar-shadow
   captures). CSS has no linear falloff, so it is approximated by eight
   stacked spreads, each carrying an eighth of the coverage, which reproduces
   the ramp to within one level of the measured one. */
.dialog, .popover, .toast {
  --floating-shadow-step: color-mix(in srgb, var(--platform-floating-shadow) 12.5%, transparent);
  box-shadow:
    0 0 0 3px var(--floating-shadow-step),
    0 0 0 6px var(--floating-shadow-step),
    0 0 0 9px var(--floating-shadow-step),
    0 0 0 12px var(--floating-shadow-step),
    0 0 0 15px var(--floating-shadow-step),
    0 0 0 18px var(--floating-shadow-step),
    0 0 0 21px var(--floating-shadow-step),
    0 0 0 24px var(--floating-shadow-step);
}

/* Scrim (dialog.go drawDialog): the whole-plane dimmer under a dialog — the
   platform's own scrim coverage, identical in both appearances, because a
   scrim dims by reducing luminance and never flips with the scheme. The scrim
   centres the dialog, exactly as drawDialog centres the surface in the window.
   Behaviour is part of the pattern: on a DISMISSIBLE DIALOG a scrim press invokes
   OnClose; on a DECISION the scrim is INERT — it absorbs presses and answers
   none of them, because dismissal is one of the decision's answers and a
   stray click must not give it. */
.scrim {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  background: var(--platform-scrim);
}

/* Dialog (dialog.go drawDialog): the centred surface — width 75% of the window
   surface clamped to 180-560 dp, height hugging its content between the 120 dp
   floor and the 560 dp cap (overflow clips), the window background under the
   platform's shadow and no hairline at all, the sheet's own measured corner
   (--dialog-corner), an S5 inset and S3 gaps between header, body and footer.
   A dialog's two purposes share this one surface: a DISMISSIBLE DIALOG carries a
   ghost icon close (.btn.ghost.icon) in its header and no footer of its own; a DECISION
   carries no X anywhere and a .dialog-footer whose right-aligned actions end
   in the Return-bound default, drawn as the platform draws a sheet's push
   buttons: the default filled with the accent and the other an ordinary push
   button (.btn.tonal), never borderless. */
.dialog {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  width: 75%;
  min-width: 180px;
  max-width: 560px;
  min-height: 120px;
  max-height: min(75%, 560px);
  overflow: hidden;
  padding: var(--space-5);
  border: none;
  border-radius: var(--dialog-corner);
  background: var(--platform-window-background);
  color: var(--platform-label);
}

/* The header row (dialog.go headerWidget): the title-2 title on the
   left, the close affordance — when the purpose shows one — on the right,
   middle-aligned so the ghost button's square drives the row height. */
.dialog-header {
  display: flex;
  align-items: center;
}
.dialog-title {
  flex: 1;
  font-family: var(--font-family);
  font-size: var(--font-title-2-size);
  line-height: var(--font-title-2-line-height);
  font-weight: var(--font-title-2-weight);
  letter-spacing: 0;
}

/* The footer row (dialog.go drawDialog): right-aligned actions with S2 gaps,
   each laid out in the platform's measured dialog button width
   (--dialog-button-width). Each action is a bare component owning its own
   focus ring — the dialog wraps and decorates nothing. The width is a floor,
   so a title that does not fit widens its own button and nothing else.

   The footer is a band of the SHEET and not of the inset column, which is why
   it reaches back over the dialog's padding: a 1px separator hairline runs
   edge to edge above it, and under that line the band holds the actions with
   the air of --dialog-footer-air above and the dialog's own S5 inset below.
   MEASURED,
   save-dialog-{light,dark}.png: the line at y=479 runs x 165-534, the sheet's
   own first column to its last, and the 65px band under it holds the 24px
   push buttons with 21 rows clear above and 20 below. A DISMISSIBLE DIALOG has no footer
   and so no line: the sheet's other hairline parts its own rows from an
   accessory view, one body region from another, and a dismissible dialog here has one
   body. */
.dialog-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--space-2);
  margin: 0 calc(-1 * var(--space-5)) calc(-1 * var(--space-5));
  padding: var(--dialog-footer-air) var(--space-5) var(--space-5);
  border-top: 1px solid var(--platform-separator);
}
.dialog-footer .btn {
  min-width: var(--dialog-button-width);
}

/* Popover (popover.go drawPopover): the unscrimmed anchored surface —
   content plus an S3 inset (the padding gives back the hairline's 1px),
   clamped to the 48x24 dp minimum, the window background under the platform's
   shadow inside the platform's separator, radius Md. Positioning against the
   anchor is the page's: the pattern centres the surface on the anchor's
   midline, one S2 gap away on the Placement side. */
.popover {
  box-sizing: border-box;
  display: inline-block;
  min-width: 48px;
  min-height: 24px;
  padding: calc(var(--space-3) - 1px);
  border: 1px solid var(--platform-separator);
  border-radius: var(--radius-md);
  background: var(--platform-window-background);
  color: var(--platform-label);
}

/* The tail (popover.go drawTail): a triangle 12 dp across the base and 6 dp
   deep in the surface's own fill, bridging the gap with its tip at the
   anchor. The modifier names the popover's Placement — a .top popover sits
   above its anchor, so its tail points down. */
.popover-tail { width: 0; height: 0; }
.popover-tail.top {
  border-left: 6px solid transparent;   /* 12 dp base */
  border-right: 6px solid transparent;
  border-top: 6px solid var(--platform-window-background);
}
.popover-tail.bottom {
  border-left: 6px solid transparent;
  border-right: 6px solid transparent;
  border-bottom: 6px solid var(--platform-window-background);
}
.popover-tail.left {
  border-top: 6px solid transparent;
  border-bottom: 6px solid transparent;
  border-left: 6px solid var(--platform-window-background);
}
.popover-tail.right {
  border-top: 6px solid transparent;
  border-bottom: 6px solid transparent;
  border-right: 6px solid var(--platform-window-background);
}

/* Menu (components/picker menu.go, the surface its trigger opens): the
   platform's menu as the Level entry gives every floating surface - the
   window's own background under the measured floating shadow, which is the
   whole of what tells the menu's fill from the window's behind it, inside the
   platform's separator laid ON the plane's outline so the edge costs the
   plane no height.

   The plane's corner and the rows' pill are NOT MEASURED: no stored capture
   holds an open menu at all, so each is the corner and the inset of the one
   pill the reference does measure - the sidebar's selected row, inset 10 from
   its rail and cornered at 8 - and the capture that would settle a menu's own
   is on the reference's list.

   A row is max(the control height, its line) tall with the line centred, its
   mark box standing 10 in from the leading edge at the 16 dp size a mark
   beside a line of body text is drawn at, its title starting a text lead
   after that box, and 16 clear at the trailing end. The current row has the
   pill and takes the foreground the platform pairs with that fill; nothing
   else moves.

   An open menu stands OVER its trigger with the current row on the trigger's
   own title rather than dropping below it, which is placement and the page's
   to arrange - the class carries the surface and the rows. */
.menu {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-width: 48px;
  overflow: hidden;
  border-radius: 8px;  /* planeRadius: the sidebar pill's own corner */
  background: var(--platform-window-background);
  color: var(--platform-label);
  font-family: var(--font-family);
  font-size: var(--font-system-font-size);
  line-height: var(--font-system-font-line-height);
  font-weight: var(--font-system-font-weight);
  letter-spacing: 0;
  --floating-shadow-step: color-mix(in srgb, var(--platform-floating-shadow) 12.5%, transparent);
  box-shadow:
    0 0 0 3px var(--floating-shadow-step),
    0 0 0 6px var(--floating-shadow-step),
    0 0 0 9px var(--floating-shadow-step),
    0 0 0 12px var(--floating-shadow-step),
    0 0 0 15px var(--floating-shadow-step),
    0 0 0 18px var(--floating-shadow-step),
    0 0 0 21px var(--floating-shadow-step),
    0 0 0 24px var(--floating-shadow-step),
    inset 0 0 0 1px var(--platform-separator);  /* edgeDp, laid on the outline */
}
.menu-item {
  box-sizing: border-box;
  position: relative;
  z-index: 0;
  display: flex;
  align-items: center;
  min-height: var(--density-control-height);
  padding: 0 16px 0 32px;  /* selectionInset + TextTrail; selectionInset + markBox + TextLead */
  white-space: nowrap;
  cursor: pointer;
  user-select: none;
}
/* The pill is a layer behind the row's own content rather than the row's
   fill, because it is inset from the plane while the mark column is not. */
.menu-item.selected { color: var(--platform-alternate-selected-control-text); }
.menu-item.selected::before {
  content: "";
  position: absolute;
  inset: 0 10px;  /* selectionInsetDp */
  z-index: -1;
  border-radius: 8px;  /* selectionRadiusDp */
  background: var(--platform-sidebar-selection);
}
/* The check beside the current item, drawn in the row's own foreground out of
   two gradient bands at 45 degrees, 1.333 px wide, on the centre line
   (3,8) -> (6,11) -> (13,4), in a 16 dp box standing 10 in from the plane's
   leading edge. */
.menu-item.selected::after {
  content: "";
  position: absolute;
  left: 10px;  /* selectionInsetDp */
  top: 50%;
  margin-top: -8px;
  width: 16px;  /* markBoxDp */
  height: 16px;
  background-image:
    linear-gradient(45deg, transparent calc(50% - 0.667px), currentColor calc(50% - 0.667px), currentColor calc(50% + 0.667px), transparent calc(50% + 0.667px)),
    linear-gradient(135deg, transparent calc(50% - 0.667px), currentColor calc(50% - 0.667px), currentColor calc(50% + 0.667px), transparent calc(50% + 0.667px));
  background-repeat: no-repeat;
  background-position: 2.529px 7.529px, 5.529px 3.529px;
  background-size: 3.943px 3.943px, 7.943px 7.943px;
}

/* Pane (patterns/pane): the platform's sidebar is an inset rounded pane
   standing inside the window, not a flush column parted by a seam. MEASURED
   off the stored Voice Memos captures: the pane is inset 8 from the window's
   leading, top and bottom edges, cornered at 18 - concentric with the
   window's own 26 one margin out - has a 1 px rim just inside its edge in
   the platform's measured value for it, and casts a shadow onto what lies
   beside it from a rectangle sunk 9 below the pane, carrying 24 out. The
   rim is an inset ring so the pane's box does not grow, and the shadow is
   the same eight-step approximation of effects/depth's linear falloff the
   floating surfaces take. The content beside it is the window's own plane:
   the rim and the shadow are the boundary, and no seam is drawn. */
.pane {
  box-sizing: border-box;
  overflow: hidden;
  margin: 8px;  /* MarginDp */
  border-radius: 18px;  /* RadiusDp: the window's 26 less one margin */
  background: var(--platform-sidebar-material);
  --pane-shadow-step: color-mix(in srgb, var(--platform-pane-shadow) 12.5%, transparent);
  box-shadow:
    0 9px 0 3px var(--pane-shadow-step),
    0 9px 0 6px var(--pane-shadow-step),
    0 9px 0 9px var(--pane-shadow-step),
    0 9px 0 12px var(--pane-shadow-step),
    0 9px 0 15px var(--pane-shadow-step),
    0 9px 0 18px var(--pane-shadow-step),
    0 9px 0 21px var(--pane-shadow-step),
    0 9px 0 24px var(--pane-shadow-step),  /* ShadowSinkDp, ShadowReachDp */
    inset 0 0 0 1px var(--platform-pane-rim);  /* RimDp */
}

/* Tooltip (components/tooltip tooltip.go drawSurface): the window background
   under its text in the platform's label colour, the small system font,
   radius Sm, S2/S1 padding, clamped to the 24x16 dp minimum. A tooltip is at
   the floating level, so it casts a shadow: its edge, rim and shadow are the
   platform's help tag's, measured per appearance. The edge is one pixel
   outside the bounds, the rim is on the first pixels inside them, and the
   shadow is cast from the bounds moved --help-tag-shadow-offset down.
   Plain box-shadows draw the edge's corner pixel at the side's coverage and
   the shadow's corners square, not at the measured corner values. */
.tooltip {
  box-sizing: border-box;
  display: inline-flex;
  align-items: center;
  min-width: 24px;
  min-height: 16px;
  padding: var(--space-1) var(--space-2);
  border-radius: var(--radius-sm);
  box-shadow:
    0 0 0 1px var(--platform-help-tag-edge),
    0 var(--help-tag-shadow-offset) 0 0 var(--help-tag-shadow-layer-0),
    0 var(--help-tag-shadow-offset) 0 1px var(--help-tag-shadow-layer-1),
    0 var(--help-tag-shadow-offset) 0 2px var(--help-tag-shadow-layer-2),
    0 var(--help-tag-shadow-offset) 0 3px var(--help-tag-shadow-layer-3),
    0 var(--help-tag-shadow-offset) 0 4px var(--help-tag-shadow-layer-4),
    0 var(--help-tag-shadow-offset) 0 5px var(--help-tag-shadow-layer-5),
    0 var(--help-tag-shadow-offset) 0 6px var(--help-tag-shadow-layer-6),
    0 var(--help-tag-shadow-offset) 0 7px var(--help-tag-shadow-layer-7),
    0 var(--help-tag-shadow-offset) 0 8px var(--help-tag-shadow-layer-8),
    0 var(--help-tag-shadow-offset) 0 9px var(--help-tag-shadow-layer-9),
    0 var(--help-tag-shadow-offset) 0 10px var(--help-tag-shadow-layer-10),
    0 var(--help-tag-shadow-offset) 0 11px var(--help-tag-shadow-layer-11),
    inset 0 0 0 1px var(--help-tag-rim-layer-1),
    inset 0 0 0 2px var(--help-tag-rim-layer-2);
  background: var(--platform-window-background);
  color: var(--platform-label);
  white-space: nowrap;
  font-family: var(--font-family);
  font-size: var(--font-small-system-font-size);
  line-height: var(--font-small-system-font-line-height);
  font-weight: var(--font-small-system-font-weight);
  letter-spacing: 0;
}

/* Toast: one queued notification — 240 dp wide, a 36 dp legibility floor that
   deliberately does not follow density (a toast is not a control), radius Md,
   the small system font in the platform's label over the window background, and
   floating on the platform's measured shadow. The status is carried on the
   leading edge alone, one S2 wide, in the platform's system colour for it —
   painted as a two-stop gradient so the chip's own radius rounds it. A toast
   says one thing about one event, and the colour of that edge is the whole of
   what it says; the message stays in the reading colour every other surface
   uses. */
.toast {
  box-sizing: border-box;
  display: flex;
  align-items: center;
  width: 240px;
  min-height: 36px;
  padding: var(--space-2) var(--space-3);
  padding-left: calc(var(--space-2) + var(--space-3));
  border-radius: var(--radius-md);
  background: linear-gradient(to right, var(--platform-system-blue) 0 var(--space-2), var(--platform-window-background) var(--space-2));
  color: var(--platform-label);
  font-family: var(--font-family);
  font-size: var(--font-small-system-font-size);
  line-height: var(--font-small-system-font-line-height);
  font-weight: var(--font-small-system-font-weight);
  letter-spacing: 0;
}
.toast.success {
  background: linear-gradient(to right, var(--platform-system-green) 0 var(--space-2), var(--platform-window-background) var(--space-2));
}
.toast.warning {
  background: linear-gradient(to right, var(--platform-system-orange) 0 var(--space-2), var(--platform-window-background) var(--space-2));
}
.toast.error {
  background: linear-gradient(to right, var(--platform-system-red) 0 var(--space-2), var(--platform-window-background) var(--space-2));
}

/* The column (notifications.go paintColumn): a corner-anchored column with
   S2 gaps, inset S4 from the window plane's edges (the page anchors it);
   newest toast nearest the anchored edge. */
.toast-stack {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  width: 240px;
}
`
