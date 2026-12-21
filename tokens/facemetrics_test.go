package tokens_test

import (
	"math"
	"testing"

	"github.com/vibrantgio/theme/tokens"
)

// Roboto's OS/2 sCapHeight is 1456 units of a 2048 unit em, and the Medium
// weight's 'I' outline is 252 units wide.
const (
	robotoCapEm       = 1456.0 / 2048.0
	robotoMediumStem  = 252.0 / 2048.0
	robotoRegularStem = 193.0 / 2048.0
)

func closeTo(got, want float64) bool { return math.Abs(got-want) < 0.001 }

func TestFaceMetricsReadsTheShippedFace(t *testing.T) {
	for _, tc := range []struct {
		name    string
		style   tokens.TextStyle
		wantCap float64
		wantSte float64
	}{
		{
			"Medium at 14 dp",
			tokens.TextStyle{Typeface: "Roboto", Weight: tokens.WeightMedium, Size: 14},
			14 * robotoCapEm, 14 * robotoMediumStem,
		},
		{
			"SystemFont is Regular",
			tokens.DefaultTypography.SystemFont,
			float64(tokens.DefaultTypography.SystemFont.Size) * robotoCapEm,
			float64(tokens.DefaultTypography.SystemFont.Size) * robotoRegularStem,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := tc.style.FaceMetrics()
			if !closeTo(float64(m.CapHeight), tc.wantCap) {
				t.Errorf("CapHeight = %v, want %v", m.CapHeight, tc.wantCap)
			}
			if !closeTo(float64(m.Stem), tc.wantSte) {
				t.Errorf("Stem = %v, want %v", m.Stem, tc.wantSte)
			}
		})
	}
}

func TestFaceMetricsFallsBackForAnUnknownFamily(t *testing.T) {
	m := tokens.TextStyle{Typeface: "Nothing Here", Weight: tokens.WeightMedium, Size: 20}.FaceMetrics()
	if m.CapHeight <= 0 || m.Stem <= 0 {
		t.Fatalf("unknown family gave %+v, want both positive", m)
	}
	if m.CapHeight >= 20 || m.Stem >= m.CapHeight {
		t.Errorf("unknown family gave %+v, want a cap under the size and a stem under the cap", m)
	}
}

func TestFaceMetricsScalesWithTheRole(t *testing.T) {
	small := tokens.DefaultTypography.Caption1.FaceMetrics()
	large := tokens.DefaultTypography.LargeTitle.FaceMetrics()
	if !(small.CapHeight < large.CapHeight) {
		t.Errorf("Caption1 cap %v is not under LargeTitle cap %v", small.CapHeight, large.CapHeight)
	}
}
