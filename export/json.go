package export

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/vibrantgio/theme/tokens"
)

// The theme colour rebuilds the platform's accent rows exactly; the rest is
// recorded so that a reader need not run the generator to know it.
type Parameters struct {
	// The key is theme/brand's own, so an exported theme.json loads as a kept
	// brand without translation.
	ThemeColor string `json:"themeColour"`

	// Keyed by the names of the sheet's --platform-* custom properties.
	Platform ModePlatform `json:"platform"`

	// Heading and body are Roboto until a heading face exists.
	Fonts Fonts `json:"fonts"`

	// In dp.
	Radius float64 `json:"radius"`

	Density DensityParams `json:"density"`

	// Springs are Go-side physics with no CSS counterpart; this is their only
	// serialisation.
	Motion MotionParams `json:"motion"`
}

// A control's pointer target is no number here: it is the control's own
// height, which the metrics already carry.
type DensityParams struct {
	Setting     string         `json:"setting"`
	Comfortable DensityMetrics `json:"comfortable"`
	Compact     DensityMetrics `json:"compact"`
}

// In dp.
type DensityMetrics struct {
	ControlHeight float64 `json:"controlHeight"`
	ChipHeight    float64 `json:"chipHeight"`
	// The platform draws each field taller than a push button and a list row
	// shorter than all of them, each one measured, so each is a number of its
	// own rather than one derived from the control height.
	TextFieldHeight          float64 `json:"textFieldHeight"`
	SearchFieldHeight        float64 `json:"searchFieldHeight"`
	SidebarSearchFieldHeight float64 `json:"sidebarSearchFieldHeight"`
	RowHeight                float64 `json:"rowHeight"`
	// 32 at both settings, measured.
	ContentListRowHeight float64 `json:"contentListRowHeight"`
	// Also the pointer target the checkbox and the radio offer: 22 against the
	// push button's 24 and the list row's 20, measured.
	CheckboxRowHeight float64 `json:"checkboxRowHeight"`
	// The platform draws it taller than the control height: 36 against 24,
	// measured.
	ToolbarControlHeight float64 `json:"toolbarControlHeight"`
	PaddingX             float64 `json:"paddingX"`
	// A value of its own: the platform draws no chip.
	ChipPaddingX float64 `json:"chipPaddingX"`
	// A value of its own, and no padding derives it.
	SymbolSize float64 `json:"symbolSize"`
}

type MotionParams struct {
	Durations DurationParams `json:"durations"`
	Easings   EasingParams   `json:"easings"`
	Springs   SpringParams   `json:"springs"`
}

// In milliseconds.
type DurationParams struct {
	XFast  float64 `json:"xFast"`
	Fast   float64 `json:"fast"`
	Normal float64 `json:"normal"`
	Slow   float64 `json:"slow"`
	XSlow  float64 `json:"xSlow"`
}

// [x1, y1, x2, y2]: the same four numbers the sheet's --ease-* variables carry
// inside cubic-bezier().
type EasingParams struct {
	Standard             [4]float64 `json:"standard"`
	StandardAccelerate   [4]float64 `json:"standardAccelerate"`
	StandardDecelerate   [4]float64 `json:"standardDecelerate"`
	Emphasized           [4]float64 `json:"emphasized"`
	EmphasizedAccelerate [4]float64 `json:"emphasizedAccelerate"`
	EmphasizedDecelerate [4]float64 `json:"emphasizedDecelerate"`
}

type SpringParams struct {
	Default SpringParam `json:"default"`
	Snappy  SpringParam `json:"snappy"`
	Gentle  SpringParam `json:"gentle"`
}

// Damping is recorded at the shortest decimal that reproduces the float32
// exactly (the critical presets are 2·√(k·m), an irrational number), so the
// file reproduces the Go value bit for bit.
type SpringParam struct {
	Mass      float64 `json:"mass"`
	Stiffness float64 `json:"stiffness"`
	Damping   float64 `json:"damping"`
}

// Through the shortest decimal representation of the float32 (0.2, not
// 0.20000000298023224), which converts back to the identical float32 while it
// stays readable.
func f64(v float32) float64 {
	f, err := strconv.ParseFloat(strconv.FormatFloat(float64(v), 'g', -1, 32), 64)
	if err != nil {
		panic("export: f64: " + err.Error()) // unreachable: FormatFloat output always parses
	}
	return f
}

// Each value is lowercase #rrggbb, or #rrggbbaa where the platform's answer is
// a colour at a coverage.
type ModePlatform struct {
	Light map[string]string `json:"light"`
	Dark  map[string]string `json:"dark"`
}

type Fonts struct {
	Heading string `json:"heading"`
	Body    string `json:"body"`
	Mono    string `json:"mono"`
}

func densityMetricsOf(d tokens.Density) DensityMetrics {
	return DensityMetrics{
		ControlHeight:            f64(d.ControlHeight),
		ChipHeight:               f64(d.ChipHeight()),
		TextFieldHeight:          f64(d.TextFieldHeight),
		SearchFieldHeight:        f64(d.SearchFieldHeight),
		SidebarSearchFieldHeight: f64(d.SidebarSearchFieldHeight),
		RowHeight:                f64(d.RowHeight),
		ContentListRowHeight:     f64(d.ContentListRowHeight),
		CheckboxRowHeight:        f64(d.CheckboxRowHeight),
		ToolbarControlHeight:     f64(d.ToolbarControlHeight),
		PaddingX:                 f64(d.PaddingX),
		ChipPaddingX:             f64(d.ChipPaddingX),
		SymbolSize:               f64(d.SymbolSize),
	}
}

func bezier4(bz tokens.Bezier) [4]float64 {
	return [4]float64{f64(bz.P1[0]), f64(bz.P1[1]), f64(bz.P2[0]), f64(bz.P2[1])}
}

func springOf(sp tokens.Spring) SpringParam {
	return SpringParam{Mass: f64(sp.Mass), Stiffness: f64(sp.Stiffness), Damping: f64(sp.Damping)}
}

func durMs(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}

func parameters(s Snapshot) Parameters {
	setting, _ := densitySetting(s.Density) // Capture already validated it
	return Parameters{
		ThemeColor: hexRGB(s.PlatformLight.ControlAccent),
		Platform:   ModePlatform{Light: platformMap(s.PlatformLight), Dark: platformMap(s.PlatformDark)},
		Fonts:      Fonts{Heading: s.Typography.LargeTitle.Typeface, Body: s.Typography.Body.Typeface, Mono: s.Typography.Code.Typeface},
		Radius:     float64(s.Radius.Base),
		Density: DensityParams{
			Setting:     setting,
			Comfortable: densityMetricsOf(tokens.Comfortable),
			Compact:     densityMetricsOf(tokens.Compact),
		},
		Motion: MotionParams{
			Durations: DurationParams{
				XFast:  durMs(s.Motion.DurXFast),
				Fast:   durMs(s.Motion.DurFast),
				Normal: durMs(s.Motion.DurNormal),
				Slow:   durMs(s.Motion.DurSlow),
				XSlow:  durMs(s.Motion.DurXSlow),
			},
			Easings: EasingParams{
				Standard:             bezier4(s.Motion.EaseStandard),
				StandardAccelerate:   bezier4(s.Motion.EaseStandardAccelerate),
				StandardDecelerate:   bezier4(s.Motion.EaseStandardDecelerate),
				Emphasized:           bezier4(s.Motion.EaseEmphasized),
				EmphasizedAccelerate: bezier4(s.Motion.EaseEmphasizedAccelerate),
				EmphasizedDecelerate: bezier4(s.Motion.EaseEmphasizedDecelerate),
			},
			Springs: SpringParams{
				Default: springOf(s.Motion.SpringDefault),
				Snappy:  springOf(s.Motion.SpringSnappy),
				Gentle:  springOf(s.Motion.SpringGentle),
			},
		},
	}
}

// Under the names of the sheet's --platform-* custom properties.
func platformMap(p tokens.PlatformColors) map[string]string {
	m := make(map[string]string, len(platformNames))
	for _, n := range platformNames {
		m[n.name] = hexRGBA(n.pick(p))
	}
	return m
}

func themeJSON(s Snapshot) ([]byte, error) {
	js, err := json.MarshalIndent(parameters(s), "", "  ")
	if err != nil {
		return nil, err
	}
	return append(js, '\n'), nil
}
