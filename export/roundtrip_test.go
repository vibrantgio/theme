package export

import (
	"encoding/json"
	"fmt"
	stdcolor "image/color"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/reactivego/rx"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

func parseSheet(t *testing.T, src string) map[string]map[string]string {
	t.Helper()
	blocks := map[string]map[string]string{}
	var cur map[string]string
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasSuffix(line, "{"):
			sel := strings.TrimSpace(strings.TrimSuffix(line, "{"))
			if strings.HasPrefix(sel, "@") {
				// At-rules (@font-face) carry no custom properties and repeat,
				// one block per face.
				cur = map[string]string{}
				continue
			}
			if _, dup := blocks[sel]; dup {
				t.Fatalf("styles.css: duplicate block %q", sel)
			}
			cur = map[string]string{}
			blocks[sel] = cur
		case line == "}":
			cur = nil
		case strings.HasPrefix(line, "--"):
			if cur == nil {
				t.Fatalf("styles.css: declaration outside a block: %q", line)
			}
			// Declarations may carry a trailing kind annotation for the Claude
			// Design pane's token classifier ("; /* @kind other */").
			if i := strings.Index(line, "/*"); i >= 0 && strings.HasSuffix(line, "*/") {
				line = strings.TrimSpace(line[:i])
			}
			name, val, ok := strings.Cut(line, ":")
			if !ok || !strings.HasSuffix(val, ";") {
				t.Fatalf("styles.css: malformed declaration: %q", line)
			}
			name = strings.TrimSpace(name)
			if _, dup := cur[name]; dup {
				t.Fatalf("styles.css: duplicate declaration %q", name)
			}
			cur[name] = strings.TrimSpace(strings.TrimSuffix(val, ";"))
		}
	}
	return blocks
}

// Written out rather than shared with the implementation, so the test and the
// serialiser cannot drift together.
func wantHex(c stdcolor.NRGBA) string {
	const digits = "0123456789abcdef"
	return string([]byte{'#',
		digits[c.R>>4], digits[c.R&0xf],
		digits[c.G>>4], digits[c.G&0xf],
		digits[c.B>>4], digits[c.B&0xf]})
}

func wantPx(t *testing.T, name, v string) float32 {
	t.Helper()
	num, ok := strings.CutSuffix(v, "px")
	if !ok {
		t.Fatalf("%s: value %q is not a px length", name, v)
	}
	f, err := strconv.ParseFloat(num, 32)
	if err != nil {
		t.Fatalf("%s: value %q: %v", name, v, err)
	}
	return float32(f)
}

func writeDefault(t *testing.T) (Snapshot, map[string]map[string]string, []byte) {
	t.Helper()
	snap, err := Capture(theme.Default())
	if err != nil {
		t.Fatalf("Capture(theme.Default()): %v", err)
	}
	dir := t.TempDir()
	if err := Write(dir, snap); err != nil {
		t.Fatalf("Write: %v", err)
	}
	css, err := os.ReadFile(filepath.Join(dir, "styles.css"))
	if err != nil {
		t.Fatal(err)
	}
	js, err := os.ReadFile(filepath.Join(dir, "theme.json"))
	if err != nil {
		t.Fatal(err)
	}
	return snap, parseSheet(t, string(css)), js
}

func TestRoundTripColors(t *testing.T) {
	snap, sheet, _ := writeDefault(t)
	root, dark := sheet[":root"], sheet[".dark"]
	if root == nil || dark == nil {
		t.Fatalf("styles.css must carry a :root and a .dark block; got %v", len(sheet))
	}

	schemes := []struct {
		vars     map[string]string
		platform tokens.PlatformColors
	}{{root, snap.PlatformLight}, {dark, snap.PlatformDark}}

	for _, scheme := range schemes {
		for _, n := range platformNames {
			name := "--platform-" + n.name
			if got, want := scheme.vars[name], hexRGBA(n.pick(scheme.platform)); got != want {
				t.Errorf("%s = %q, want %q", name, got, want)
			}
		}
	}

	for _, scheme := range schemes {
		for _, v := range toolbarShadowVars(scheme.platform) {
			if got := scheme.vars[v.name]; got != v.value {
				t.Errorf("%s = %q, want %q", v.name, got, v.value)
			}
		}
	}

	// Stacked again from the sheet's own values, each layer set lands every
	// measured pixel to within half of one 255th.
	for _, scheme := range schemes {
		for _, v := range helpTagVars(scheme.platform) {
			if got := scheme.vars[v.name]; got != v.value {
				t.Errorf("%s = %q, want %q", v.name, got, v.value)
			}
		}
		layer := func(name string) float64 {
			v := scheme.vars[name]
			if len(v) != 9 {
				t.Fatalf("%s = %q, want #rrggbbaa", name, v)
			}
			a, err := strconv.ParseUint(v[7:], 16, 8)
			if err != nil {
				t.Fatalf("%s = %q: %v", name, v, err)
			}
			return float64(a) / 255
		}
		rest := 1.0
		for d := tokens.ShadowCurveLen - 1; d >= 0; d-- {
			rest *= 1 - layer(fmt.Sprintf("--help-tag-shadow-layer-%d", d))
			want := float64(scheme.platform.HelpTagShadow.Alpha[d].A)
			if got := (1 - rest) * 255; math.Abs(got-want) > 0.5 {
				t.Errorf("help tag shadow at index %d stacks to %.2f, want %v", d, got, want)
			}
		}
		rest = 1.0
		for j := len(scheme.platform.HelpTagEdge.Rim) - 1; j >= 0; j-- {
			rest *= 1 - layer(fmt.Sprintf("--help-tag-rim-layer-%d", j+1))
			want := float64(scheme.platform.HelpTagEdge.Rim[j].A)
			if got := (1 - rest) * 255; math.Abs(got-want) > 0.5 {
				t.Errorf("help tag rim at pixel %d stacks to %.2f, want %v", j, got, want)
			}
		}
	}

	// Only what the appearance itself decides may differ between the two
	// blocks: the platform's own colour set, the toolbar shadow's geometry and
	// the help tag's layers.
	appearanceOnly := map[string]bool{}
	for _, v := range append(toolbarShadowVars(snap.PlatformDark), helpTagVars(snap.PlatformDark)...) {
		appearanceOnly[v.name] = true
	}
	for name := range dark {
		if _, ok := root[name]; !ok {
			t.Errorf(".dark declares %s which :root does not", name)
		}
		if !strings.HasPrefix(name, "--platform-") && !appearanceOnly[name] {
			t.Errorf(".dark declares non-scheme variable %s", name)
		}
	}
	if want := len(platformNames) + len(appearanceOnly); len(dark) != want {
		t.Errorf(".dark declares %d variables, want %d", len(dark), want)
	}
}

func TestRoundTripScales(t *testing.T) {
	snap, sheet, _ := writeDefault(t)
	root := sheet[":root"]

	if got, err := strconv.Unquote(root["--font-family"]); err != nil || got != snap.Typography.Body.Typeface {
		t.Errorf("--font-family = %q (%v), want quoted %q", root["--font-family"], err, snap.Typography.Body.Typeface)
	}
	if got, err := strconv.Unquote(root["--font-family-code"]); err != nil || got != snap.Typography.Code.Typeface {
		t.Errorf("--font-family-code = %q (%v), want quoted %q", root["--font-family-code"], err, snap.Typography.Code.Typeface)
	}
	for _, role := range typeRoles {
		style := role.pick(snap.Typography)
		base := "--font-" + role.name
		if got := wantPx(t, base+"-size", root[base+"-size"]); got != style.Size {
			t.Errorf("%s-size = %v, want %v", base, got, style.Size)
		}
		if got := wantPx(t, base+"-line-height", root[base+"-line-height"]); got != style.LineHeight {
			t.Errorf("%s-line-height = %v, want %v", base, got, style.LineHeight)
		}
		if got, err := strconv.Atoi(root[base+"-weight"]); err != nil || got != style.Weight {
			t.Errorf("%s-weight = %q, want %d", base, root[base+"-weight"], style.Weight)
		}
	}
	for name := range root {
		if strings.HasSuffix(name, "-tracking") {
			t.Errorf("%s: the sheet states a tracking; a role adds none", name)
		}
	}

	for _, key := range spaceKeys {
		name := "--space-" + key.name
		if got := wantPx(t, name, root[name]); got != key.pick(snap.Spacing) {
			t.Errorf("%s = %v, want %v", name, got, key.pick(snap.Spacing))
		}
	}
	for _, key := range radiusKeys {
		name := "--radius-" + key.name
		if got := wantPx(t, name, root[name]); got != key.pick(snap.Radius) {
			t.Errorf("%s = %v, want %v", name, got, key.pick(snap.Radius))
		}
	}
}

func TestRoundTripDensity(t *testing.T) {
	_, sheet, _ := writeDefault(t)
	root, compact := sheet[":root"], sheet[".compact"]
	if compact == nil {
		t.Fatalf("styles.css must carry a .compact block")
	}

	for _, m := range densityMetrics {
		name := "--density-" + m.name
		if got := wantPx(t, name, root[name]); got != m.pick(tokens.Comfortable) {
			t.Errorf(":root %s = %v, want comfortable %v", name, got, m.pick(tokens.Comfortable))
		}
		if got := wantPx(t, name, compact[name]); got != m.pick(tokens.Compact) {
			t.Errorf(".compact %s = %v, want compact %v", name, got, m.pick(tokens.Compact))
		}
	}
	for n := range compact {
		if _, ok := root[n]; !ok {
			t.Errorf(".compact declares %s which :root does not", n)
		}
		if !strings.HasPrefix(n, "--density-") {
			t.Errorf(".compact declares non-density variable %s", n)
		}
	}
	if want := len(densityMetrics); len(compact) != want {
		t.Errorf(".compact declares %d variables, want %d", len(compact), want)
	}
}

func TestRoundTripMotion(t *testing.T) {
	snap, sheet, _ := writeDefault(t)
	root := sheet[":root"]

	for _, role := range easeRoles {
		name := "--ease-" + role.name
		// The emitted decimals are shortest float32 representations, so they
		// must parse back to the exact float32 control points.
		var p [4]float32
		if _, err := fmt.Sscanf(root[name], "cubic-bezier(%f, %f, %f, %f)", &p[0], &p[1], &p[2], &p[3]); err != nil {
			t.Errorf("%s = %q: not a cubic-bezier(): %v", name, root[name], err)
			continue
		}
		bz := role.pick(snap.Motion)
		if want := [4]float32{bz.P1[0], bz.P1[1], bz.P2[0], bz.P2[1]}; p != want {
			t.Errorf("%s = %v, want control points %v", name, p, want)
		}
	}

	for _, stop := range durationStops {
		name := "--duration-" + stop.name
		num, ok := strings.CutSuffix(root[name], "ms")
		if !ok {
			t.Errorf("%s = %q: not a ms duration", name, root[name])
			continue
		}
		f, err := strconv.ParseFloat(num, 64)
		if err != nil {
			t.Errorf("%s = %q: %v", name, root[name], err)
			continue
		}
		if want := float64(stop.pick(snap.Motion)) / 1e6; f != want {
			t.Errorf("%s = %v ms, want %v ms", name, f, want)
		}
	}
}

func TestRoundTripButtonClasses(t *testing.T) {
	snap, sheet, _ := writeDefault(t)
	root := sheet[":root"]

	if got := wantPx(t, "--focus-ring-width", root["--focus-ring-width"]); got != 4 {
		t.Errorf("--focus-ring-width = %v, want the 4 dp band every control in this library draws", got)
	}
	if got, want := root["--disabled-coverage"], coverage(tokens.DisabledCoverage); got != want {
		t.Errorf("--disabled-coverage = %q, want %q", got, want)
	}
	src := stylesCSS(snap)
	idx := strings.Index(src, ".btn")
	if idx < 0 {
		t.Fatal("styles.css has no .btn class layer")
	}
	classes := src[idx:]
	if strings.Contains(classes, "#") {
		t.Error("the class layer contains a literal colour; every value must be a token reference")
	}
	// A class that names a family the sheet does not emit draws with an
	// undefined value.
	for _, gone := range []string{"var(--color-", "var(--shadow-", "var(--surface-"} {
		if strings.Contains(classes, gone) {
			t.Errorf("the class layer still names %s; every colour in it is the platform's", gone)
		}
	}
	for _, frag := range []string{
		"min-height: var(--density-control-height);",
		"padding: 0 var(--density-padding-x);",
		"border-radius: var(--radius-md);",
		"font-size: var(--font-system-font-size);",
		"background: var(--platform-default-button-fill);",
		"color: var(--platform-alternate-selected-control-text);",
		"background: var(--platform-push-button-fill);",
		"border: 1px solid var(--platform-separator);",
		"color: var(--platform-control-text);",
		".btn.ghost {",
		"background: transparent;",
		".btn:hover:not(:disabled), .btn.is-hover {",
		"background-image: linear-gradient(var(--platform-hover-overlay), var(--platform-hover-overlay));",
		".btn:active:not(:disabled), .btn.is-active {",
		"background-image: linear-gradient(var(--platform-press-overlay), var(--platform-press-overlay));",
		"outline: var(--focus-ring-width) solid var(--platform-keyboard-focus-indicator);",
		"outline-offset: calc(var(--focus-ring-width) / -2);",
		".btn:focus-visible, .btn.is-focus {",
		".checkbox:focus-visible, .checkbox.is-focus {",
		".radio:focus-visible, .radio.is-focus {",
		"background: color-mix(in srgb, var(--platform-push-button-fill) var(--disabled-coverage), transparent);",
		"color: var(--platform-disabled-control-text);",
		".btn.chrome {",
		"min-height: var(--density-toolbar-control-height);",
		"border-radius: calc(var(--density-toolbar-control-height) / 2);",
		"background: var(--platform-toolbar-control-fill);",
		"inset 0 0 0 1px var(--platform-toolbar-control-rim);",
		"0 var(--toolbar-control-shadow-offset) 0 var(--toolbar-control-shadow-reach) var(--toolbar-shadow-step),",
		"width: var(--density-control-height);",
		"padding: calc((var(--density-control-height) - var(--density-symbol-size)) / 2);",
		".badge {",
		"font-size: var(--font-small-system-font-size);",
		"background: var(--platform-system-gray);",
		".badge.success { background: var(--platform-system-green); }",
		".badge.warning { background: var(--platform-system-orange); }",
		".badge.error { background: var(--platform-system-red); }",
		".badge.info { background: var(--platform-system-blue); }",
		"border: 1px solid var(--platform-field-edge);",
		"background: var(--platform-text-background);",
		"background-clip: padding-box;",
		"min-height: var(--density-text-field-height);",
		"font-size: var(--font-system-font-size);",
		".input::placeholder { color: var(--platform-placeholder-text); opacity: 1; }",
		// The pop-up trigger is a button and not a field: no edge, the
		// measured 11 dp lead, the 9 dp the mark stands clear of the trailing
		// edge, and the platform's 8 by 11 chevron pair.
		".select {",
		"background-color: var(--platform-push-button-fill);",
		"padding: 0 calc(var(--space-3) + 8px + 9px) 0 11px;",
		"right: 9px;  /* PopupMarkTrailDp */",
		"width: 8px;   /* MarkWDp */",
		"height: 11px; /* MarkHDp: two 5-row chevrons and the clear row between */",
		"background: var(--platform-control-text);",
		// The 16 dp measured symbol, the box cornered at the measured 5, the
		// radio's dot at the measured five sixteenths of its disc, and the
		// checkbox's ring 1 px over the box, as measured.
		"margin: calc((var(--density-checkbox-row-height) - 16px) / 2);",
		"border: 1px solid transparent;  /* no edge; the width keeps the symbol in place */",
		"border-radius: 5px;  /* checkboxCornerRadius: measured */",
		"background-color: var(--platform-separator);  /* uncheckedFill */",
		".checkbox:checked, .checkbox.is-checked {",
		"background-color: var(--platform-accent-fill);",
		"background-position: 3.387px 8.029px, 6.363px 3.890px;",
		"background-size: 4.226px 4.772px, 5.934px 9.000px;",
		"radial-gradient(circle, var(--platform-alternate-selected-control-text) 2.5px, var(--platform-accent-fill) 2.5px)",
		"outline-offset: -1px;  /* checkboxRingOver: 1 dp, measured */",
		"background-color: var(--platform-disabled-control-fill);",
		"radial-gradient(circle, var(--platform-tertiary-label) 2.5px, var(--platform-disabled-control-fill) 2.5px)",
		"background: var(--platform-card-fill);",
		".group {",
		"padding: calc(var(--space-4) - 1px);",
		"border-radius: var(--radius-lg);",
		"color: var(--platform-secondary-label);",
		"background: var(--platform-control-background);",
		"height: var(--density-row-height);",
		"box-shadow: inset 0 -1px 0 var(--platform-grid);",
		".table tbody tr:nth-child(even) td {",
		"background: var(--platform-alternating-content-background);",
		"padding: 0 var(--space-3);",
		".table th.sort-asc::after { border-bottom: 5px solid var(--platform-header-text); }",
		".table th.sort-desc::after { border-top: 5px solid var(--platform-header-text); }",
		// The rail draws no line down its trailing edge: the platform's
		// sidebar is an inset pane, and the pane's rim and shadow are the
		// boundary.
		"height: var(--navbar-band);",
		"padding: 0 var(--space-4);",
		"min-height: var(--density-toolbar-control-height);",
		"background: var(--platform-sidebar-material);",
		"box-shadow: inset 0 -1px 0 var(--platform-separator);",
		"color: var(--platform-sidebar-symbol);",
		".navbar-link.selected, .tab.selected {",
		"border-bottom-color: var(--platform-selected-content-background);",
		".sidebar.collapsed { width: 48px; }",
		"height: 32px;  /* RowHeight */",
		".sidebar-item.selected::before {",
		"inset: 0 10px;  /* SelectionInset */",
		"border-radius: 8px;  /* SelectionRadius */",
		"background: var(--platform-sidebar-selection);",
		"font-size: var(--font-system-font-size);",
		"border-right: 1.4px solid var(--platform-secondary-label);",
		"transform: translateX(-2.42px) rotate(-45deg);",
		"background: var(--platform-scrim);",
		"min-width: 180px;",
		"max-width: 560px;",
		"min-height: 120px;",
		"padding: var(--space-5);",
		"font-size: var(--font-title-2-size);",
		".dialog-footer {",
		"justify-content: flex-end;",
		"background: var(--platform-window-background);",
		"padding: calc(var(--space-3) - 1px);",
		"border-top: 6px solid var(--platform-window-background);",
		"--floating-shadow-step: color-mix(in srgb, var(--platform-floating-shadow) 12.5%, transparent);",
		"0 0 0 24px var(--floating-shadow-step);",
		".menu {",
		".menu-item {",
		"padding: 0 16px 0 32px;",
		"inset: 0 10px;  /* selectionInsetDp */",
		"background: var(--platform-sidebar-selection);",
		".pane {",
		"margin: 8px;  /* MarginDp */",
		"border-radius: 18px;  /* RadiusDp: the window's 26 less one margin */",
		"inset 0 0 0 1px var(--platform-pane-rim);  /* RimDp */",
		"border-radius: var(--radius-sm);",
		"padding: var(--space-1) var(--space-2);",
		"0 0 0 1px var(--platform-help-tag-edge),",
		"0 var(--help-tag-shadow-offset) 0 0 var(--help-tag-shadow-layer-0),",
		"0 var(--help-tag-shadow-offset) 0 11px var(--help-tag-shadow-layer-11),",
		"inset 0 0 0 1px var(--help-tag-rim-layer-1),",
		"inset 0 0 0 2px var(--help-tag-rim-layer-2);",
		"background: linear-gradient(to right, var(--platform-system-blue) 0 var(--space-2), var(--platform-window-background) var(--space-2));",
		"min-height: 36px;",
		"padding-left: calc(var(--space-2) + var(--space-3));",
		"background: linear-gradient(to right, var(--platform-system-green) 0 var(--space-2), var(--platform-window-background) var(--space-2));",
		"background: linear-gradient(to right, var(--platform-system-orange) 0 var(--space-2), var(--platform-window-background) var(--space-2));",
		"background: linear-gradient(to right, var(--platform-system-red) 0 var(--space-2), var(--platform-window-background) var(--space-2));",
	} {
		if !strings.Contains(classes, frag) {
			t.Errorf("class layer lacks %q", frag)
		}
	}

}

// A transparent border keeps the symbol in place.
func TestUncheckedSymbolDrawsNoEdge(t *testing.T) {
	snap, _, _ := writeDefault(t)
	src := stylesCSS(snap)
	const opener = "\n.checkbox, .radio {\n"
	start := strings.Index(src, opener)
	if start < 0 {
		t.Fatal("styles.css has no shared .checkbox, .radio rule")
	}
	if strings.Count(src, opener) != 1 {
		t.Fatal("styles.css has more than one shared .checkbox, .radio rule")
	}
	body := src[start+len(opener):]
	end := strings.Index(body, "\n}")
	if end < 0 {
		t.Fatal(".checkbox, .radio rule is not closed")
	}
	body = body[:end]
	if strings.Contains(body, "field-edge") {
		t.Errorf(".checkbox, .radio rule draws the field edge; the unchecked symbol has no edge:\n%s", body)
	}
	for _, want := range []string{
		"border: 1px solid transparent;",
		"background-color: var(--platform-separator);",
		"background-clip: border-box;",
	} {
		if !strings.Contains(body, want) {
			t.Errorf(".checkbox, .radio rule lacks %q:\n%s", want, body)
		}
	}
	if !strings.Contains(src, "\n.radio { border-radius: var(--radius-full); }\n") {
		t.Error("styles.css has no .radio rule that rounds the symbol to a disc")
	}
}

func TestTabsRuleStandsOnRegionFill(t *testing.T) {
	snap, _, _ := writeDefault(t)
	src := stylesCSS(snap)
	const opener = "\n.tabs {\n"
	start := strings.Index(src, opener)
	if start < 0 {
		t.Fatal("styles.css has no .tabs rule")
	}
	if strings.Count(src, opener) != 1 {
		t.Fatal("styles.css has more than one .tabs rule")
	}
	body := src[start+len(opener):]
	end := strings.Index(body, "\n}")
	if end < 0 {
		t.Fatal(".tabs rule is not closed")
	}
	body = body[:end]
	if strings.Contains(body, "sidebar-material") {
		t.Errorf(".tabs rule paints the sidebar material:\n%s", body)
	}
	if strings.Contains(body, "background") {
		t.Errorf(".tabs rule declares a background; the strip stands on the fill of the region it is in:\n%s", body)
	}
	if !strings.Contains(body, "box-shadow: inset 0 -1px 0 var(--platform-separator);") {
		t.Errorf(".tabs rule lacks the separator along its foot:\n%s", body)
	}
}

func TestThemeJSONReproduces(t *testing.T) {
	snap, sheet, js := writeDefault(t)
	var p Parameters
	if err := json.Unmarshal(js, &p); err != nil {
		t.Fatalf("theme.json: %v", err)
	}

	if got, want := p.ThemeColor, wantHex(snap.PlatformLight.ControlAccent); got != want {
		t.Errorf("the theme colour is %q, want %q", got, want)
	}

	root, darkVars := sheet[":root"], sheet[".dark"]
	for _, mode := range []struct {
		name string
		set  map[string]string
		vars map[string]string
	}{{":root", p.Platform.Light, root}, {".dark", p.Platform.Dark, darkVars}} {
		if len(mode.set) != len(platformNames) {
			t.Errorf("theme.json platform.%s carries %d names, want %d", mode.name, len(mode.set), len(platformNames))
		}
		for _, n := range platformNames {
			if got, want := mode.set[n.name], mode.vars["--platform-"+n.name]; got != want {
				t.Errorf("theme.json platform.%s[%s] = %q, sheet says %q", mode.name, n.name, got, want)
			}
		}
	}

	if p.Fonts.Heading != "Roboto" || p.Fonts.Body != "Roboto" || p.Fonts.Mono != "Roboto Mono" {
		t.Errorf("fonts = %+v, want Roboto/Roboto/Roboto Mono", p.Fonts)
	}
	if p.Radius != float64(snap.Radius.Base) {
		t.Errorf("radius = %v, want the base radius %v", p.Radius, snap.Radius.Base)
	}
	if p.Density.Setting != "comfortable" {
		t.Errorf("density.setting = %q, want %q (theme.Default() emits tokens.Comfortable)", p.Density.Setting, "comfortable")
	}
	wantMetrics := func(label string, got DensityMetrics, d tokens.Density) {
		want := DensityMetrics{
			ControlHeight:            float64(d.ControlHeight),
			ChipHeight:               float64(d.ChipHeight()),
			TextFieldHeight:          float64(d.TextFieldHeight),
			SearchFieldHeight:        float64(d.SearchFieldHeight),
			SidebarSearchFieldHeight: float64(d.SidebarSearchFieldHeight),
			RowHeight:                float64(d.RowHeight),
			ContentListRowHeight:     float64(d.ContentListRowHeight),
			CheckboxRowHeight:        float64(d.CheckboxRowHeight),
			ToolbarControlHeight:     float64(d.ToolbarControlHeight),
			PaddingX:                 float64(d.PaddingX),
			ChipPaddingX:             float64(d.ChipPaddingX),
			SymbolSize:               float64(d.SymbolSize),
		}
		if got != want {
			t.Errorf("density.%s = %+v, want %+v", label, got, want)
		}
	}
	wantMetrics("comfortable", p.Density.Comfortable, tokens.Comfortable)
	wantMetrics("compact", p.Density.Compact, tokens.Compact)

	// Exact: float64(float32) round-trips through JSON unchanged.
	durs := []struct {
		name string
		got  float64
		want time.Duration
	}{
		{"xFast", p.Motion.Durations.XFast, snap.Motion.DurXFast},
		{"fast", p.Motion.Durations.Fast, snap.Motion.DurFast},
		{"normal", p.Motion.Durations.Normal, snap.Motion.DurNormal},
		{"slow", p.Motion.Durations.Slow, snap.Motion.DurSlow},
		{"xSlow", p.Motion.Durations.XSlow, snap.Motion.DurXSlow},
	}
	for _, d := range durs {
		if d.got != float64(d.want)/1e6 {
			t.Errorf("motion.durations.%s = %v ms, want %v ms", d.name, d.got, float64(d.want)/1e6)
		}
	}
	eases := []struct {
		name string
		got  [4]float64
		want tokens.Bezier
	}{
		{"standard", p.Motion.Easings.Standard, snap.Motion.EaseStandard},
		{"standardAccelerate", p.Motion.Easings.StandardAccelerate, snap.Motion.EaseStandardAccelerate},
		{"standardDecelerate", p.Motion.Easings.StandardDecelerate, snap.Motion.EaseStandardDecelerate},
		{"emphasized", p.Motion.Easings.Emphasized, snap.Motion.EaseEmphasized},
		{"emphasizedAccelerate", p.Motion.Easings.EmphasizedAccelerate, snap.Motion.EaseEmphasizedAccelerate},
		{"emphasizedDecelerate", p.Motion.Easings.EmphasizedDecelerate, snap.Motion.EaseEmphasizedDecelerate},
	}
	for _, e := range eases {
		// The file records shortest-float32 decimals.
		got := [4]float32{float32(e.got[0]), float32(e.got[1]), float32(e.got[2]), float32(e.got[3])}
		if want := [4]float32{e.want.P1[0], e.want.P1[1], e.want.P2[0], e.want.P2[1]}; got != want {
			t.Errorf("motion.easings.%s = %v, want %v", e.name, e.got, want)
		}
	}
	springs := []struct {
		name string
		got  SpringParam
		want tokens.Spring
	}{
		{"default", p.Motion.Springs.Default, snap.Motion.SpringDefault},
		{"snappy", p.Motion.Springs.Snappy, snap.Motion.SpringSnappy},
		{"gentle", p.Motion.Springs.Gentle, snap.Motion.SpringGentle},
	}
	for _, sp := range springs {
		got := tokens.Spring{
			Mass:      float32(sp.got.Mass),
			Stiffness: float32(sp.got.Stiffness),
			Damping:   float32(sp.got.Damping),
		}
		if got != sp.want {
			t.Errorf("motion.springs.%s = %+v, want %+v", sp.name, sp.got, sp.want)
		}
	}
}

func TestCaptureRejectsIrreproducible(t *testing.T) {
	if _, err := Capture(theme.Theme{}); err == nil {
		t.Error("Capture of a zero Theme (nil observables) must error")
	}

	th := theme.Default()
	th.Density = rx.Of(tokens.Density{ControlHeight: 30, PaddingX: 10, SymbolSize: 5})
	if _, err := Capture(th); err == nil {
		t.Error("Capture of a non-preset density must error: theme.json records density as a named setting")
	}
}

func TestCaptureAChosenThemeColour(t *testing.T) {
	chosen := stdcolor.NRGBA{R: 0x00, G: 0x68, B: 0x74, A: 0xff}
	th := theme.Default()
	th.Platform = rx.Of(tokens.PlatformLight.WithAccent(chosen))
	snap, err := Capture(th)
	if err != nil {
		t.Fatalf("Capture: %v", err)
	}
	if got := snap.PlatformLight.ControlAccent; got != chosen {
		t.Errorf("PlatformLight.ControlAccent = %v, want %v", got, chosen)
	}
	if want := tokens.PlatformDark.WithAccent(chosen); snap.PlatformDark != want {
		t.Error("the dark counterpart does not carry the chosen theme colour")
	}
}

func TestPlatformNamesCoverEveryField(t *testing.T) {
	byName := make(map[string]bool, len(platformNames))
	for _, n := range platformNames {
		byName[n.name] = true
	}
	typ := reflect.TypeOf(tokens.PlatformColors{})
	if typ.NumField() != len(platformNames) {
		t.Errorf("PlatformColors has %d fields and platformNames %d entries", typ.NumField(), len(platformNames))
	}
	for i := range typ.NumField() {
		if want := kebab(typ.Field(i).Name); !byName[want] {
			t.Errorf("PlatformColors.%s has no --platform-%s entry", typ.Field(i).Name, want)
		}
	}
}

func kebab(field string) string {
	var b strings.Builder
	for i, r := range field {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte('-')
		}
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}
