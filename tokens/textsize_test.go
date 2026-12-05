package tokens

import (
	"image/color"
	"math"
	"reflect"
	"testing"
)

// roles returns every TextStyle of typ by name: each TextStyle field and
// each document heading level.
func roles(typ Typography) map[string]TextStyle {
	out := map[string]TextStyle{}
	v := reflect.ValueOf(typ)
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if !f.IsExported() {
			continue
		}
		if s, ok := v.Field(i).Interface().(TextStyle); ok {
			out[f.Name] = s
		}
	}
	for i, s := range typ.DocumentHeadings {
		out["DocumentHeading"+string(rune('1'+i))] = s
	}
	return out
}

// TestTheTextSizeRange: the platform's text size is the Body role's size,
// the zero value, and the middle of the range; the steps move one step
// at a time and stop at the ends.
func TestTheTextSizeRange(t *testing.T) {
	var zero TextSize
	if !zero.IsPlatform() || zero.Points() != DefaultTypography.Body.Size || zero.Ratio() != 1 {
		t.Errorf("zero value: platform %v, %v pt, ratio %v; want the Body role's %v pt at ratio 1",
			zero.IsPlatform(), zero.Points(), zero.Ratio(), DefaultTypography.Body.Size)
	}
	if PlatformTextSizePt != DefaultTypography.Body.Size {
		t.Errorf("platform's text size %v pt, want the Body role's %v pt", PlatformTextSizePt, DefaultTypography.Body.Size)
	}
	if got, want := TextSizeSmallest.Points(), float32(10); got != want {
		t.Errorf("smallest text size %v pt, want %v pt", got, want)
	}
	if got, want := TextSizeLargest.Points(), float32(16); got != want {
		t.Errorf("largest text size %v pt, want %v pt", got, want)
	}
	if TextSizeSteps != 7 {
		t.Errorf("%d steps, want 7", TextSizeSteps)
	}
	for i := range TextSizeSteps {
		s := TextSizeAt(i)
		if s.Position() != i {
			t.Errorf("position %d gives %v at position %d", i, s, s.Position())
		}
		if want := TextSizeSmallest.Points() + float32(i)*TextSizeStepPt; s.Points() != want {
			t.Errorf("position %d: %v pt, want %v pt", i, s.Points(), want)
		}
		if s.IsSmallest() != (i == 0) || s.IsLargest() != (i == TextSizeSteps-1) {
			t.Errorf("position %d: smallest %v, largest %v", i, s.IsSmallest(), s.IsLargest())
		}
		if !s.IsLargest() && s.Bigger() != s+1 || !s.IsSmallest() && s.Smaller() != s-1 {
			t.Errorf("position %d: bigger %v, smaller %v", i, s.Bigger(), s.Smaller())
		}
	}
	if TextSizeLargest.Bigger() != TextSizeLargest || TextSizeSmallest.Smaller() != TextSizeSmallest {
		t.Error("a step past an end leaves the range")
	}
	if TextSize(40).Clamp() != TextSizeLargest || TextSize(-40).Clamp() != TextSizeSmallest {
		t.Error("a stored value outside the range does not give the nearest end")
	}
	if TextSizeAt(-1) != TextSizeSmallest || TextSizeAt(TextSizeSteps) != TextSizeLargest {
		t.Error("a position outside the range does not give the nearest end")
	}
}

// TestEveryRoleFollowsTheTextSizeInOneProportion: at the platform's text
// size every role is the platform's; at the smallest and the largest every
// role's size and line height change by the one ratio, the typeface and
// weight stay, and no role changes places with another.
func TestEveryRoleFollowsTheTextSizeInOneProportion(t *testing.T) {
	base := roles(DefaultTypography)
	at := DefaultTypography.AtTextSize(0)
	if !reflect.DeepEqual(roles(at), base) || at.shapers != DefaultTypography.shapers {
		t.Fatal("at the platform's text size the roles or the shapers differ")
	}
	for _, s := range []TextSize{TextSizeSmallest, 0, TextSizeLargest} {
		typ := DefaultTypography.AtTextSize(s)
		if typ.shapers != DefaultTypography.shapers {
			t.Errorf("%v pt: the copy does not share the shapers", s.Points())
		}
		got := roles(typ)
		if len(got) != len(base) {
			t.Fatalf("%v pt: %d roles, want %d", s.Points(), len(got), len(base))
		}
		r := float64(s.Ratio())
		for name, b := range base {
			g := got[name]
			if g != b.AtTextSize(s) {
				t.Errorf("%v pt %s: %+v, want the style's own %+v", s.Points(), name, g, b.AtTextSize(s))
			}
			if g.Typeface != b.Typeface || g.Weight != b.Weight {
				t.Errorf("%v pt %s: %s %d, want %s %d", s.Points(), name, g.Typeface, g.Weight, b.Typeface, b.Weight)
			}
			if math.Abs(float64(g.Size)-float64(b.Size)*r) > 1e-4 || math.Abs(float64(g.LineHeight)-float64(b.LineHeight)*r) > 1e-4 {
				t.Errorf("%v pt %s: %v / %v, want %v / %v", s.Points(), name, g.Size, g.LineHeight, float64(b.Size)*r, float64(b.LineHeight)*r)
			}
			for other, ob := range base {
				if b.Size > ob.Size && !(g.Size > got[other].Size) {
					t.Errorf("%v pt: %s is no longer larger than %s", s.Points(), name, other)
				}
			}
		}
		if s == 0 {
			continue
		}
		if !(got["DocumentHeading1"].Size > got["Body"].Size && got["LargeTitle"].Size > got["Body"].Size) {
			t.Errorf("%v pt: a heading is not larger than the body", s.Points())
		}
	}
	if TextSizeSmallest.Ratio() >= 1 || TextSizeLargest.Ratio() <= 1 {
		t.Error("the ends do not make the text smaller and bigger")
	}
}

// TestEveryRoleFindsItsStemAtEachEnd: Roboto Regular text in every role
// needs a stem weight the shaper holds at the smallest and at the largest
// text size, for darker and for lighter text. The one exception is text
// under 8 pt, the 10 pt roles at the smallest text size: it may need one
// step over the highest held step, and draws at that step, 0.04 px under
// the stem it needs.
func TestEveryRoleFindsItsStemAtEachEnd(t *testing.T) {
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	l, d := PlatformLight, PlatformDark
	pairs := []struct {
		name     string
		fg, fill color.NRGBA
	}{
		{"light: label colour", l.Label, l.WindowBackground},
		{"light: secondary label colour", l.SecondaryLabel, l.WindowBackground},
		{"light: tertiary label colour", l.TertiaryLabel, l.WindowBackground},
		{"dark: label colour", d.Label, d.WindowBackground},
		{"dark: secondary label colour", d.SecondaryLabel, d.WindowBackground},
		{"dark: white on the default button", white, d.DefaultButtonFill},
	}
	for _, s := range []TextSize{TextSizeSmallest, 0, TextSizeLargest} {
		for name, style := range roles(DefaultTypography.AtTextSize(s)) {
			if style.Weight != WeightRegular || style.Typeface != "Roboto" {
				continue
			}
			for _, p := range pairs {
				hi := stemStepMax
				if style.Size < 8 {
					hi++
				}
				if k := neededStemStep(style.Size, p.fg, p.fill); k < stemStepMin || k > hi {
					t.Errorf("%v pt %s at %v pt, %s: needs step %d, the shaper holds %d to %d",
						s.Points(), name, style.Size, p.name, k, stemStepMin, stemStepMax)
				}
			}
		}
	}
}
