package tokens_test

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/color"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	vgcolor "github.com/vibrantgio/theme/color"
	"github.com/vibrantgio/theme/tokens"
)

// testdata holds a copy of the reference's catalogue so that this module tests
// on its own, without a sibling checkout.
const cataloguePath = "testdata/nscolors.tsv"

// referencePath exists only where this module is checked out beside the plan
// root; referenceDigest is what the test has when it is not. After editing
// either copy, re-record with
//
//	shasum -a 256 ../../organisation/reference/macos/nscolors.tsv
const (
	referencePath   = "../../organisation/reference/macos/nscolors.tsv"
	referenceDigest = "5f29c65bdde813f05310fbd6b3415a5f8af0a8a6052c35fc2c7debf932aff296"
)

// AppKit answers findHighlightColor with a saturated yellow the platform's own
// applications do not paint.
var appKitRowsWithoutField = map[string]bool{"findHighlightColor": true}

type catalogueEntry struct {
	light, dark         color.NRGBA
	lightGeom, darkGeom shadowGeometry
	provenance          string
}

// Reach and offset are in dp. spelt is false for a fill's row.
type shadowGeometry struct {
	reach, offset float64
	spelt         bool
}

const measuredSection = "# measured materials"

func readCatalogue(t *testing.T) (appKit, measured map[string]catalogueEntry) {
	t.Helper()
	f, err := os.Open(cataloguePath)
	if err != nil {
		t.Fatalf("open catalogue: %v", err)
	}
	defer f.Close()
	appKit = make(map[string]catalogueEntry)
	measured = make(map[string]catalogueEntry)
	sc := bufio.NewScanner(f)
	header := false
	inMeasured := false
	for line := 1; sc.Scan(); line++ {
		text := sc.Text()
		if strings.HasPrefix(text, measuredSection) {
			inMeasured = true
			continue
		}
		if strings.HasPrefix(text, "#") {
			header = true
			if !strings.Contains(text, "macOS") {
				t.Errorf("catalogue line %d: the header must name the macOS version it was read on, got %q", line, text)
			}
			continue
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		cols := strings.Split(text, "\t")
		want := 3
		if inMeasured {
			want = 4
		}
		if len(cols) != want {
			t.Fatalf("catalogue line %d: want %d tab-separated columns, got %d", line, want, len(cols))
		}
		light, err := parseCatalogueColor(cols[1])
		if err != nil {
			t.Fatalf("catalogue line %d, light: %v", line, err)
		}
		dark, err := parseCatalogueColor(cols[2])
		if err != nil {
			t.Fatalf("catalogue line %d, dark: %v", line, err)
		}
		if inMeasured {
			lg, err := parseCatalogueGeometry(cols[1])
			if err != nil {
				t.Fatalf("catalogue line %d, light: %v", line, err)
			}
			dg, err := parseCatalogueGeometry(cols[2])
			if err != nil {
				t.Fatalf("catalogue line %d, dark: %v", line, err)
			}
			measured[cols[0]] = catalogueEntry{light: light, dark: dark, lightGeom: lg, darkGeom: dg, provenance: cols[3]}
			continue
		}
		appKit[cols[0]] = catalogueEntry{light: light, dark: dark}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read catalogue: %v", err)
	}
	if !header {
		t.Error("the catalogue carries no header naming the macOS version it was read on")
	}
	if !inMeasured {
		t.Errorf("the catalogue carries no %q section", measuredSection)
	}
	return appKit, measured
}

func measuredName(field string) string {
	return strings.ToLower(field[:1]) + field[1:]
}

func notAskedOfAppKit(f reflect.StructField) bool {
	return f.Tag.Get("appkit") == "-"
}

func parseCatalogueColor(s string) (color.NRGBA, error) {
	fields := strings.Fields(s)
	if len(fields) == 0 || !strings.HasPrefix(fields[0], "#") || len(fields[0]) != 7 {
		return color.NRGBA{}, fmt.Errorf("want #rrggbb, got %q", s)
	}
	v, err := strconv.ParseUint(fields[0][1:], 16, 32)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("%q: %w", s, err)
	}
	c := color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
	if len(fields) > 1 {
		if !strings.HasPrefix(fields[1], "a") {
			return color.NRGBA{}, fmt.Errorf("want an alpha of the form aN/255 or a0.NN, got %q", fields[1])
		}
		// An AppKit row carries the byte AppKit reported. A measured
		// row carries a fitted coverage as a fraction, because a fit
		// is not a byte read off the platform.
		if num, den, ok := strings.Cut(fields[1][1:], "/"); ok {
			n, err := strconv.ParseUint(num, 10, 8)
			if err != nil {
				return color.NRGBA{}, fmt.Errorf("%q: %w", s, err)
			}
			if den != "255" {
				return color.NRGBA{}, fmt.Errorf("%q: an alpha byte is written over 255, got %q", s, den)
			}
			c.A = uint8(n)
			return c, nil
		}
		a, err := strconv.ParseFloat(fields[1][1:], 64)
		if err != nil {
			return color.NRGBA{}, fmt.Errorf("%q: %w", s, err)
		}
		c.A = uint8(math.Round(a * 255))
	}
	return c, nil
}

// Reach and offset are in dp. A row that spells neither answers the zero
// value.
func parseCatalogueGeometry(s string) (shadowGeometry, error) {
	fields := strings.Fields(s)
	var g shadowGeometry
	for i := 2; i < len(fields); i += 2 {
		if i+1 >= len(fields) {
			return g, fmt.Errorf("%q: %q names no number", s, fields[i])
		}
		v, err := strconv.ParseFloat(fields[i+1], 64)
		if err != nil {
			return g, fmt.Errorf("%q: %w", s, err)
		}
		switch fields[i] {
		case "reach":
			g.reach, g.spelt = v, true
		case "offset":
			g.offset, g.spelt = v, true
		default:
			return g, fmt.Errorf("%q: unknown field %q, want reach or offset", s, fields[i])
		}
	}
	return g, nil
}

func appKitName(field string) string {
	name := strings.ToLower(field[:1]) + field[1:]
	if strings.HasPrefix(field, "System") {
		return name
	}
	return name + "Color"
}

func TestPlatformColorsMatchCatalogue(t *testing.T) {
	rows, _ := readCatalogue(t)
	light := reflect.ValueOf(tokens.PlatformLight)
	dark := reflect.ValueOf(tokens.PlatformDark)
	typ := light.Type()

	seen := make(map[string]bool, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		if notAskedOfAppKit(typ.Field(i)) {
			continue
		}
		field := typ.Field(i).Name
		name := appKitName(field)
		seen[name] = true
		row, ok := rows[name]
		if !ok {
			t.Errorf("%s: the catalogue holds no row named %q", field, name)
			continue
		}
		gotLight := light.Field(i).Interface().(color.NRGBA)
		gotDark := dark.Field(i).Interface().(color.NRGBA)
		if gotLight != row.light {
			t.Errorf("%s light = %v, catalogue %s = %v", field, gotLight, name, row.light)
		}
		if gotDark != row.dark {
			t.Errorf("%s dark = %v, catalogue %s = %v", field, gotDark, name, row.dark)
		}
	}
	for name := range rows {
		if !seen[name] && !appKitRowsWithoutField[name] {
			t.Errorf("the catalogue row %q has no field on PlatformColors", name)
		}
	}
}

var accentRows = []string{
	"ControlAccent",
	"SelectedContentBackground",
	"SelectedTextBackground",
	"SelectedControl",
	"KeyboardFocusIndicator",
	"SidebarSelection",
	"SidebarSelectionUnemphasizedLabel",
	"DefaultButtonFill",
	"AccentFill",
	"TextInsertionPoint",
}

func TestWithAccentKeepsThePlatformBlue(t *testing.T) {
	blue := tokens.PlatformLight.ControlAccent
	if got := tokens.PlatformLight.WithAccent(blue); got != tokens.PlatformLight {
		t.Error("the light set moved when asked for the accent it already carries")
	}
	if got := tokens.PlatformDark.WithAccent(blue); got != tokens.PlatformDark {
		t.Error("the dark set moved when asked for the accent it already carries")
	}
}

func TestWithAccentMovesOnlyTheAccentRows(t *testing.T) {
	follows := make(map[string]bool, len(accentRows))
	for _, name := range accentRows {
		follows[name] = true
	}
	purple := color.NRGBA{R: 0xcb, G: 0x30, B: 0xe0, A: 0xff}
	for _, set := range []struct {
		name string
		in   tokens.PlatformColors
	}{{"light", tokens.PlatformLight}, {"dark", tokens.PlatformDark}} {
		got := reflect.ValueOf(set.in.WithAccent(purple))
		want := reflect.ValueOf(set.in)
		typ := want.Type()
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i).Name
			if !follows[field] {
				// Compared as whatever the field is: a shadow
				// carries a measured geometry beside its
				// coverage, and the accent moves neither.
				if g, w := got.Field(i).Interface(), want.Field(i).Interface(); g != w {
					t.Errorf("%s %s = %v, want the recorded %v: it does not follow the accent", set.name, field, g, w)
				}
				continue
			}
			g := got.Field(i).Interface().(color.NRGBA)
			w := want.Field(i).Interface().(color.NRGBA)
			if g == w {
				t.Errorf("%s %s did not follow the accent", set.name, field)
			}
			if g.A != w.A {
				t.Errorf("%s %s alpha = %d, want the recorded %d", set.name, field, g.A, w.A)
			}
		}
		if c := set.in.WithAccent(purple).ControlAccent; c.R != purple.R || c.G != purple.G || c.B != purple.B {
			t.Errorf("%s ControlAccent = %v, want the accent %v", set.name, c, purple)
		}
	}
}

func TestWithAccentDrainsAGreyAccent(t *testing.T) {
	graphite := tokens.PlatformLight.SystemGray
	got := tokens.PlatformLight.WithAccent(graphite)
	for _, c := range []color.NRGBA{got.SelectedContentBackground, got.SelectedTextBackground, got.SelectedControl, got.KeyboardFocusIndicator} {
		span := int(max3(c.R, c.G, c.B)) - int(min3(c.R, c.G, c.B))
		if span > 8 {
			t.Errorf("%v spans %d across its channels; a graphite accent leaves these rows grey", c, span)
		}
	}
}

func max3(a, b, c uint8) uint8 {
	if b > a {
		a = b
	}
	if c > a {
		a = c
	}
	return a
}

func min3(a, b, c uint8) uint8 {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

func TestMeasuredMaterialsMatchTheCatalogue(t *testing.T) {
	appKit, measured := readCatalogue(t)
	light := reflect.ValueOf(tokens.PlatformLight)
	dark := reflect.ValueOf(tokens.PlatformDark)
	typ := light.Type()

	seen := make(map[string]bool, len(measured))
	for i := 0; i < typ.NumField(); i++ {
		if !notAskedOfAppKit(typ.Field(i)) {
			continue
		}
		field := typ.Field(i).Name
		name := measuredName(field)
		seen[name] = true
		row, ok := measured[name]
		if !ok {
			t.Errorf("%s: the catalogue's measured materials hold no row named %q", field, name)
			continue
		}
		if row.provenance == "" {
			t.Errorf("%s: the row %q names no provenance", field, name)
		}
		if _, clash := appKit[appKitName(field)]; clash {
			t.Errorf("%s carries `appkit:\"-\"` but the catalogue answers for %q; it belongs in the AppKit rows", field, appKitName(field))
		}
		checkMeasuredRow(t, field, name, "light", light.Field(i).Interface(), row.light, row.lightGeom)
		checkMeasuredRow(t, field, name, "dark", dark.Field(i).Interface(), row.dark, row.darkGeom)
	}
	for name := range measured {
		if !seen[name] {
			t.Errorf("the measured row %q has no field on PlatformColors carrying `appkit:\"-\"`", name)
		}
	}
	if len(seen) == 0 {
		t.Error("no field carries `appkit:\"-\"`; the measured materials have lost their rule")
	}
}

func checkMeasuredRow(t *testing.T, field, name, appearance string, got any, want color.NRGBA, geom shadowGeometry) {
	t.Helper()
	switch v := got.(type) {
	case color.NRGBA:
		if geom.spelt {
			t.Errorf("%s: the catalogue's %s row spells a shadow geometry the field does not carry", field, name)
		}
		if v != want {
			t.Errorf("%s %s = %v, catalogue %s = %v", field, appearance, v, name, want)
		}
	case tokens.DropShadow:
		if !geom.spelt {
			t.Errorf("%s: the catalogue's %s row spells no reach or offset for a shadow", field, name)
		}
		if v.Peak != want {
			t.Errorf("%s %s peak = %v, catalogue %s = %v", field, appearance, v.Peak, name, want)
		}
		if float64(v.Reach) != geom.reach || float64(v.Offset) != geom.offset {
			t.Errorf("%s %s = reach %v offset %v, catalogue %s = reach %v offset %v",
				field, appearance, v.Reach, v.Offset, name, geom.reach, geom.offset)
		}
	case tokens.Edge:
		// The row spells the edge along its sides; the corner pixel and
		// the rim are pinned by TestHelpTagEdgeAndShadowAreTheMeasuredRows.
		if geom.spelt {
			t.Errorf("%s: the catalogue's %s row spells a shadow geometry an edge does not carry", field, name)
		}
		if v.Side != want {
			t.Errorf("%s %s side = %v, catalogue %s = %v", field, appearance, v.Side, name, want)
		}
	case tokens.ShadowCurve:
		// The row spells the curve's first alpha, its reach in pixels and
		// its offset; the whole curve is pinned by
		// TestHelpTagEdgeAndShadowAreTheMeasuredRows.
		if !geom.spelt {
			t.Errorf("%s: the catalogue's %s row spells no reach or offset for a shadow", field, name)
		}
		if v.Alpha[0] != want {
			t.Errorf("%s %s first alpha = %v, catalogue %s = %v", field, appearance, v.Alpha[0], name, want)
		}
		if float64(v.Reach()) != geom.reach || float64(v.Offset) != geom.offset {
			t.Errorf("%s %s = reach %v offset %v, catalogue %s = reach %v offset %v",
				field, appearance, v.Reach(), v.Offset, name, geom.reach, geom.offset)
		}
	default:
		t.Errorf("%s: a measured material is a colour, an edge or a shadow, got %T", field, got)
	}
}

func TestCardFillIsTheMeasuredGroupedBox(t *testing.T) {
	for _, c := range []struct {
		name string
		in   tokens.PlatformColors
		want color.NRGBA
	}{
		{"light", tokens.PlatformLight, color.NRGBA{R: 0xf7, G: 0xf7, B: 0xf7, A: 0xff}},
		{"dark", tokens.PlatformDark, color.NRGBA{R: 0x25, G: 0x25, B: 0x25, A: 0xff}},
	} {
		if c.in.CardFill != c.want {
			t.Errorf("%s CardFill = %v, want the measured grouped box %v", c.name, c.in.CardFill, c.want)
		}
		if c.in.CardFill == c.in.ControlBackground {
			t.Errorf("%s CardFill = %v, the content's fill; the box was measured apart from it", c.name, c.in.CardFill)
		}
		// Light, the box and the chrome material are one value,
		// measured off different windows; only the dark pair differs.
		if c.name == "dark" && c.in.CardFill == c.in.SidebarMaterial {
			t.Errorf("%s CardFill = %v, the chrome material; the box was measured apart from it", c.name, c.in.CardFill)
		}
	}
}

func TestStatusFooterSeamIsTheStatusBarsMeasuredSeam(t *testing.T) {
	for _, c := range []struct {
		name string
		in   tokens.PlatformColors
		want color.NRGBA
	}{
		{"light", tokens.PlatformLight, color.NRGBA{R: 0xd9, G: 0xd9, B: 0xd9, A: 0xff}},
		{"dark", tokens.PlatformDark, color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff}},
	} {
		if c.in.StatusFooterSeam != c.want {
			t.Errorf("%s StatusFooterSeam = %v, want the status bar's measured seam %v", c.name, c.in.StatusFooterSeam, c.want)
		}
		if c.name == "light" && c.in.StatusFooterSeam == c.in.Seam {
			t.Errorf("light StatusFooterSeam = %v, the column seam; the status bar's seam was measured apart from it", c.in.StatusFooterSeam)
		}
	}
}

func TestPushButtonFillIsTheMeasuredPushButton(t *testing.T) {
	for _, c := range []struct {
		name string
		in   tokens.PlatformColors
		want color.NRGBA
	}{
		{"light", tokens.PlatformLight, color.NRGBA{R: 0xec, G: 0xec, B: 0xec, A: 0xff}},
		{"dark", tokens.PlatformDark, color.NRGBA{R: 0x2f, G: 0x2f, B: 0x2f, A: 0xff}},
	} {
		if c.in.PushButtonFill != c.want {
			t.Errorf("%s PushButtonFill = %v, want the measured push button %v", c.name, c.in.PushButtonFill, c.want)
		}
		if c.in.PushButtonFill == c.in.Control {
			t.Errorf("%s PushButtonFill = %v, controlColor's own value; the button was measured apart from it", c.name, c.in.PushButtonFill)
		}
		if c.in.PushButtonFill.A != 0xff {
			t.Errorf("%s PushButtonFill = %v; the fill was read as a pixel, so it is opaque", c.name, c.in.PushButtonFill)
		}
	}
}

func TestDisabledControlFillIsTheMeasuredSwitchedOffBox(t *testing.T) {
	for _, c := range []struct {
		name string
		in   tokens.PlatformColors
		want color.NRGBA
	}{
		{"light", tokens.PlatformLight, color.NRGBA{R: 0xf2, G: 0xf2, B: 0xf2, A: 0xff}},
		{"dark", tokens.PlatformDark, color.NRGBA{R: 0x29, G: 0x29, B: 0x29, A: 0xff}},
	} {
		if c.in.DisabledControlFill != c.want {
			t.Errorf("%s DisabledControlFill = %v, want the measured switched-off box %v", c.name, c.in.DisabledControlFill, c.want)
		}
	}
}

func TestFieldEdgeIsTheUntintedSearchFieldEdge(t *testing.T) {
	for _, c := range []struct {
		name  string
		in    tokens.PlatformColors
		sheet color.NRGBA
		want  color.NRGBA
	}{
		{"light", tokens.PlatformLight, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, color.NRGBA{R: 0xf3, G: 0xf3, B: 0xf3, A: 0xff}},
		{"dark", tokens.PlatformDark, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff}, color.NRGBA{R: 0x28, G: 0x28, B: 0x28, A: 0xff}},
	} {
		if c.in.FieldEdge != c.want {
			t.Errorf("%s FieldEdge = %v, want the untinted search field's edge %v", c.name, c.in.FieldEdge, c.want)
		}
		if c.in.WindowBackground != c.sheet {
			t.Errorf("%s WindowBackground = %v, want the untinted sheet %v the edge was read over", c.name, c.in.WindowBackground, c.sheet)
		}
	}
}

func TestAccentFillIsTheMeasuredCheckedFill(t *testing.T) {
	for _, c := range []struct {
		name string
		in   tokens.PlatformColors
		want color.NRGBA
	}{
		{"light", tokens.PlatformLight, color.NRGBA{R: 0x15, G: 0x7b, B: 0xf5, A: 0xff}},
		{"dark", tokens.PlatformDark, color.NRGBA{R: 0x1b, G: 0x81, B: 0xfb, A: 0xff}},
	} {
		if c.in.AccentFill != c.want {
			t.Errorf("%s AccentFill = %v, want the measured %v", c.name, c.in.AccentFill, c.want)
		}
		if c.in.AccentFill == c.in.ControlAccent {
			t.Errorf("%s AccentFill = %v, controlAccentColor's own value; the checked box was measured apart from it", c.name, c.in.AccentFill)
		}
	}
}

func TestDefaultButtonFillIsTheMeasuredDefaultButton(t *testing.T) {
	want := color.NRGBA{R: 0x15, G: 0x7e, B: 0xfb, A: 0xff}
	for _, c := range []struct {
		name string
		in   tokens.PlatformColors
	}{{"light", tokens.PlatformLight}, {"dark", tokens.PlatformDark}} {
		if c.in.DefaultButtonFill != want {
			t.Errorf("%s DefaultButtonFill = %v, want the measured default button %v", c.name, c.in.DefaultButtonFill, want)
		}
		if c.in.DefaultButtonFill == c.in.ControlAccent {
			t.Errorf("%s DefaultButtonFill = %v, controlAccentColor's own value; the button was measured apart from it", c.name, c.in.DefaultButtonFill)
		}
		if c.in.DefaultButtonFill == c.in.PushButtonFill {
			t.Errorf("%s DefaultButtonFill = %v, the ordinary push button's fill; the sheet fills its default action apart from the rest", c.name, c.in.DefaultButtonFill)
		}
		if c.in.DefaultButtonFill.A != 0xff {
			t.Errorf("%s DefaultButtonFill = %v; the fill was read as a pixel, so it is opaque", c.name, c.in.DefaultButtonFill)
		}
		if c.in.AlternateSelectedControlText != (color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}) {
			t.Errorf("%s AlternateSelectedControlText = %v, want the #ffffff the Save button's label measures", c.name, c.in.AlternateSelectedControlText)
		}
	}
}

func TestTheStateOverlaysAreBlackOnLightAndWhiteOnDark(t *testing.T) {
	for _, set := range []struct {
		name  string
		in    tokens.PlatformColors
		level uint8
	}{{"light", tokens.PlatformLight, 0x00}, {"dark", tokens.PlatformDark, 0xff}} {
		for _, o := range []struct {
			field string
			c     color.NRGBA
		}{{"HoverOverlay", set.in.HoverOverlay}, {"PressOverlay", set.in.PressOverlay}} {
			if o.c.R != set.level || o.c.G != set.level || o.c.B != set.level {
				t.Errorf("%s %s = %v, want %#02x on every channel", set.name, o.field, o.c, set.level)
			}
			if o.c.A == 0 || o.c.A == 0xff {
				t.Errorf("%s %s alpha = %d; an overlay composites, so it is neither absent nor opaque", set.name, o.field, o.c.A)
			}
		}
		if set.in.PressOverlay.A <= set.in.HoverOverlay.A {
			t.Errorf("%s PressOverlay covers %d and HoverOverlay %d; a press is the heavier of the two", set.name, set.in.PressOverlay.A, set.in.HoverOverlay.A)
		}
	}
}

// The expected bytes are the glyph cores of the Save dialog captures: the
// sheet's own text and the Cancel button's title.
func TestAlphaNamesFlattenToTheCapturedBytes(t *testing.T) {
	for _, tc := range []struct {
		name          string
		fg, surface   color.NRGBA
		want, capture color.NRGBA
	}{
		{"Label on the light sheet", tokens.PlatformLight.Label, tokens.PlatformLight.WindowBackground,
			color.NRGBA{0x27, 0x27, 0x27, 0xff}, color.NRGBA{0x27, 0x27, 0x27, 0xff}},
		{"Label on the light push button", tokens.PlatformLight.Label, tokens.PlatformLight.PushButtonFill,
			color.NRGBA{0x24, 0x24, 0x24, 0xff}, color.NRGBA{0x24, 0x24, 0x24, 0xff}},
		{"Label on the tinted dark push button", tokens.PlatformDark.Label, color.NRGBA{0x33, 0x3a, 0x3f, 0xff},
			color.NRGBA{0xe0, 0xe1, 0xe2, 0xff}, color.NRGBA{0xe0, 0xe1, 0xe2, 0xff}},
		{"SecondaryLabel on the dark sheet", tokens.PlatformDark.SecondaryLabel, color.NRGBA{0x23, 0x2a, 0x2f, 0xff},
			color.NRGBA{0x9c, 0x9f, 0xa1, 0xff}, color.NRGBA{0x9c, 0x9f, 0xa1, 0xff}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := vgcolor.Flatten(tc.fg, tc.surface)
			if got != tc.want {
				t.Errorf("Flatten(%v, %v) = %v, want %v", tc.fg, tc.surface, got, tc.want)
			}
			for _, d := range []int{int(got.R) - int(tc.capture.R), int(got.G) - int(tc.capture.G), int(got.B) - int(tc.capture.B)} {
				if d < -1 || d > 1 {
					t.Errorf("Flatten(%v, %v) = %v, more than one 255th from the captured %v", tc.fg, tc.surface, got, tc.capture)
				}
			}
		})
	}
}

// MEASURED, save-panel-untinted-{light,dark}.png.
func TestDisabledCoverageLandsOnTheCapturedSwitchedOffFill(t *testing.T) {
	for _, tc := range []struct {
		name  string
		in    tokens.PlatformColors
		sheet color.NRGBA
		want  color.NRGBA
		slack int
	}{
		{"light", tokens.PlatformLight, color.NRGBA{0xff, 0xff, 0xff, 0xff}, color.NRGBA{0xf2, 0xf2, 0xf2, 0xff}, 0},
		{"dark", tokens.PlatformDark, color.NRGBA{0x1e, 0x1e, 0x1e, 0xff}, color.NRGBA{0x29, 0x29, 0x29, 0xff}, 0},
	} {
		got := vgcolor.Flatten(vgcolor.Fade(tc.in.PushButtonFill, tokens.DisabledCoverage), tc.sheet)
		off := func(a, b uint8) int {
			if a > b {
				return int(a) - int(b)
			}
			return int(b) - int(a)
		}
		if off(got.R, tc.want.R) > tc.slack || off(got.G, tc.want.G) > tc.slack || off(got.B, tc.want.B) > tc.slack {
			t.Errorf("%s: the push button's fill at the disabled coverage lands on %v, want the capture's %v within %d",
				tc.name, got, tc.want, tc.slack)
		}
	}
}

func TestDisabledCoverageIsAFade(t *testing.T) {
	if tokens.DisabledCoverage == 0 || tokens.DisabledCoverage == 0xff {
		t.Errorf("DisabledCoverage = %d; a switched-off control neither disappears nor draws at full strength", tokens.DisabledCoverage)
	}
}

func TestToolbarControlFillStandsOffTheChrome(t *testing.T) {
	for _, c := range []struct {
		name string
		in   tokens.PlatformColors
		want color.NRGBA
	}{
		{"light", tokens.PlatformLight, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}},
		{"dark", tokens.PlatformDark, color.NRGBA{R: 0x26, G: 0x26, B: 0x26, A: 0xff}},
	} {
		if c.in.ToolbarControlFill != c.want {
			t.Errorf("%s ToolbarControlFill = %v, want the measured toolbar control %v",
				c.name, c.in.ToolbarControlFill, c.want)
		}
		if c.in.ToolbarControlFill == c.in.SidebarMaterial {
			t.Errorf("%s ToolbarControlFill = %v, the chrome material itself; a control that reads as its band is not a control",
				c.name, c.in.ToolbarControlFill)
		}
		fill, band := c.in.ToolbarControlFill, c.in.SidebarMaterial
		if fill.R <= band.R || fill.G <= band.G || fill.B <= band.B {
			t.Errorf("%s ToolbarControlFill = %v is not lighter than the chrome %v on every channel",
				c.name, fill, band)
		}
		if c.in.ToolbarControlFill == c.in.PushButtonFill {
			t.Errorf("%s ToolbarControlFill = %v, the push button's fill; the two controls were measured apart",
				c.name, c.in.ToolbarControlFill)
		}
	}
}

func TestToolbarSearchFillIsMeasuredApart(t *testing.T) {
	for _, c := range []struct {
		name string
		in   tokens.PlatformColors
		want color.NRGBA
	}{
		{"light", tokens.PlatformLight, color.NRGBA{R: 0xe8, G: 0xe8, B: 0xe8, A: 0xff}},
		{"dark", tokens.PlatformDark, color.NRGBA{R: 0x36, G: 0x36, B: 0x36, A: 0xff}},
	} {
		if c.in.ToolbarSearchFill != c.want {
			t.Errorf("%s ToolbarSearchFill = %v, want the measured toolbar recess %v",
				c.name, c.in.ToolbarSearchFill, c.want)
		}
		if c.in.ToolbarSearchFill == c.in.ToolbarControlFill {
			t.Errorf("%s ToolbarSearchFill = %v, the bordered control's own fill; the two were measured apart",
				c.name, c.in.ToolbarSearchFill)
		}
		fill, band := c.in.ToolbarSearchFill, c.in.SidebarMaterial
		if fill == band {
			t.Errorf("%s ToolbarSearchFill = %v, the chrome material itself; a recess that reads as its band is not a recess",
				c.name, fill)
		}
	}
	// Light, the two recesses are one value; dark they are not, which is why
	// the toolbar's is a name of its own rather than the sidebar's reused.
	if tokens.PlatformLight.ToolbarSearchFill != tokens.PlatformLight.SidebarSearchFill {
		t.Errorf("light ToolbarSearchFill = %v against SidebarSearchFill %v; the two captures read one value",
			tokens.PlatformLight.ToolbarSearchFill, tokens.PlatformLight.SidebarSearchFill)
	}
	if tokens.PlatformDark.ToolbarSearchFill == tokens.PlatformDark.SidebarSearchFill {
		t.Errorf("dark ToolbarSearchFill = %v is the sidebar recess; the two were measured apart",
			tokens.PlatformDark.ToolbarSearchFill)
	}
}

func TestToolbarControlShadowIsTheMeasuredDarkening(t *testing.T) {
	for _, c := range []struct {
		name string
		in   tokens.PlatformColors
		want color.NRGBA
		// Dark, darkened is the byte the capture reads under the
		// control. Light, the capture reads 244 there against this
		// 246: the two 255ths the fitted ramp misses the darkest row
		// by.
		band, darkened color.NRGBA
	}{
		{
			"light", tokens.PlatformLight,
			color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x09},
			color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			color.NRGBA{R: 0xf6, G: 0xf6, B: 0xf6, A: 0xff},
		},
		{
			"dark", tokens.PlatformDark,
			color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x06},
			color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff},
			color.NRGBA{R: 0x1d, G: 0x1d, B: 0x1d, A: 0xff},
		},
	} {
		got := c.in.ToolbarControlShadow.Peak
		if got != c.want {
			t.Errorf("%s ToolbarControlShadow = %v, want the measured peak %v", c.name, got, c.want)
		}
		if got.R != 0 || got.G != 0 || got.B != 0 {
			t.Errorf("%s ToolbarControlShadow = %v, want a coverage of black: the platform darkens its band and never tints it", c.name, got)
		}
		if got.A == 0 || got.A == 0xff {
			t.Errorf("%s ToolbarControlShadow alpha = %d, want the platform's partial coverage", c.name, got.A)
		}
		if flat := vgcolor.Flatten(got, c.band); flat != c.darkened {
			t.Errorf("%s: the peak over the band gives %v, want %v", c.name, flat, c.darkened)
		}
	}
	// The light shadow is the deeper one: it is all that tells a #ffffff
	// control from a #ffffff band, where the dark control carries a fill and
	// a rim of its own and the platform leaves its band all but untouched.
	if tokens.PlatformLight.ToolbarControlShadow.Peak.A <= tokens.PlatformDark.ToolbarControlShadow.Peak.A {
		t.Errorf("the light shadow's coverage %d does not exceed the dark one's %d",
			tokens.PlatformLight.ToolbarControlShadow.Peak.A, tokens.PlatformDark.ToolbarControlShadow.Peak.A)
	}
	// It is not the floating surface's shadow: a control standing in a
	// toolbar is not a surface floating over the window.
	for _, c := range []tokens.PlatformColors{tokens.PlatformLight, tokens.PlatformDark} {
		if c.ToolbarControlShadow == c.FloatingShadow {
			t.Errorf("ToolbarControlShadow = %v, the floating surface's own; the two were measured apart", c.ToolbarControlShadow)
		}
	}
}

// Where the plan root is not a sibling, the recorded digest is all the test
// has, so a drift in the reference copy shows as a stale digest.
func TestTheCatalogueCopyIsTheReferenceCopy(t *testing.T) {
	copyBytes, err := os.ReadFile(cataloguePath)
	if err != nil {
		t.Fatalf("read %s: %v", cataloguePath, err)
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(copyBytes))
	if sum != referenceDigest {
		t.Errorf("%s hashes to %s, and the recorded digest of the reference copy is %s", cataloguePath, sum, referenceDigest)
	}
	referenceBytes, err := os.ReadFile(referencePath)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", referencePath, err)
	}
	if !bytes.Equal(copyBytes, referenceBytes) {
		t.Errorf("%s and %s differ; the two are one document", cataloguePath, referencePath)
	}
}

func TestHighlightFillIsNotAppKitsAnswer(t *testing.T) {
	rows, _ := readCatalogue(t)
	row, ok := rows["findHighlightColor"]
	if !ok {
		t.Fatal("the catalogue holds no row named findHighlightColor")
	}
	if tokens.PlatformLight.HighlightFill == row.light || tokens.PlatformDark.HighlightFill == row.dark {
		t.Error("HighlightFill has taken the AppKit findHighlightColor answer; it carries the fill read off Mail")
	}
}

func TestSliderColoursLandTheOffscreenReadings(t *testing.T) {
	grey := func(v uint8) color.NRGBA { return color.NRGBA{R: v, G: v, B: v, A: 0xff} }
	for _, c := range []struct {
		name                   string
		p                      tokens.PlatformColors
		track, tick, filledOff color.NRGBA
	}{
		{"light", tokens.PlatformLight, grey(0xe6), grey(0xbd), grey(0xe1)},
		{"dark", tokens.PlatformDark, grey(0x34), grey(0x56), grey(0x39)},
	} {
		w := c.p.WindowBackground
		if got := vgcolor.Flatten(c.p.QuaternaryLabel, w); got != c.track {
			t.Errorf("%s: the track's rest = %v, want the reading %v", c.name, got, c.track)
		}
		if got := vgcolor.Flatten(c.p.TertiaryLabel, w); got != c.tick {
			t.Errorf("%s: a tick mark = %v, want the reading %v", c.name, got, c.tick)
		}
		if got := vgcolor.Flatten(c.p.SliderFilledPartDisabled, w); got != c.filledOff {
			t.Errorf("%s: the disabled filled part = %v, want the reading %v", c.name, got, c.filledOff)
		}
	}
	if tokens.PlatformLight.SliderKnobTickMark != tokens.PlatformLight.SliderKnob {
		t.Errorf("light SliderKnobTickMark = %v, want the knob's own fill %v: the light knob hides the tick mark",
			tokens.PlatformLight.SliderKnobTickMark, tokens.PlatformLight.SliderKnob)
	}
}
