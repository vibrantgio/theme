package imagecolor

import (
	stdcolor "image/color"
	"math"
	"testing"

	"github.com/vibrantgio/theme/color"
)

// The palette fixtures reuse the image fixtures' colours, because the two entry
// points must rank the same colours the same way.

func repeat(c stdcolor.NRGBA, n int) []stdcolor.NRGBA {
	out := make([]stdcolor.NRGBA, n)
	for i := range out {
		out[i] = c
	}
	return out
}

func palette(parts ...[]stdcolor.NRGBA) []stdcolor.NRGBA {
	var out []stdcolor.NRGBA
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func TestExtractPaletteRanksLikeTheImagePath(t *testing.T) {
	got := ExtractPalette(palette(
		repeat(grey, 60),
		repeat(orange, 20),
		repeat(blue, 12),
		repeat(green, 8),
	))
	want := []stdcolor.NRGBA{orange, blue, green, grey}
	if len(got) != len(want) {
		t.Fatalf("got %d candidates %v, want %d %v", len(got), colors(got), len(want), want)
	}
	for i := range want {
		if got[i].Color != want[i] {
			t.Errorf("rank %d = %v, want %v (whole order %v)", i, got[i].Color, want[i], colors(got))
		}
	}
	for i, share := range []float64{0.20, 0.12, 0.08, 0.60} {
		if math.Abs(got[i].Share-share) > 0.001 {
			t.Errorf("rank %d share = %.3f, want %.3f", i, got[i].Share, share)
		}
	}
}

func TestExtractPaletteWeighsRepeats(t *testing.T) {
	once := ExtractPalette([]stdcolor.NRGBA{orange, blue})
	if len(once) != 2 || once[0].Color != blue {
		t.Errorf("one each: leader %v, want %v (whole order %v)", once[0].Color, blue, colors(once))
	}
	twice := ExtractPalette(palette(repeat(orange, 2), repeat(blue, 1)))
	if len(twice) != 2 || twice[0].Color != orange {
		t.Errorf("orange twice: leader %v, want %v (whole order %v)", twice[0].Color, orange, colors(twice))
	}
	if math.Abs(twice[0].Share-2.0/3.0) > 0.001 {
		t.Errorf("orange share = %.3f, want %.3f", twice[0].Share, 2.0/3.0)
	}
}

// The three entries are built at one OKLCh hue so the fixture cannot drift into
// three hues by accident.
func TestExtractPaletteGathersOneHue(t *testing.T) {
	l, chroma, hue := color.OKLChFromNRGBA(blue)
	pale := color.NRGBAFromOKLCh(l+0.20, chroma*0.6, hue)
	deep := color.NRGBAFromOKLCh(l-0.15, chroma*0.8, hue)
	got := ExtractPalette([]stdcolor.NRGBA{pale, blue, deep})
	if len(got) != 1 {
		t.Fatalf("got %d candidates %v, want 1", len(got), colors(got))
	}
	if got[0].Color != blue {
		t.Errorf("swatch = %v, want the most chromatic member %v", got[0].Color, blue)
	}
	if math.Abs(got[0].Share-1) > 0.001 {
		t.Errorf("share = %.3f, want 1", got[0].Share)
	}
}

func TestExtractPaletteNearGrey(t *testing.T) {
	var (
		black = rgb(0x00, 0x00, 0x00)
		mid   = rgb(0x66, 0x66, 0x66)
		pale  = rgb(0xcc, 0xcc, 0xcc)
	)
	got := ExtractPalette(palette(repeat(black, 1), repeat(mid, 4), repeat(pale, 2)))
	want := []stdcolor.NRGBA{mid, pale, black}
	if len(got) != len(want) {
		t.Fatalf("got %d candidates %v, want %d %v", len(got), colors(got), len(want), want)
	}
	for i := range want {
		if got[i].Color != want[i] {
			t.Errorf("rank %d = %v, want %v (whole order %v)", i, got[i].Color, want[i], colors(got))
		}
		if got[i].Chroma > greyChroma {
			t.Errorf("rank %d chroma = %.4f, want no more than the grey floor %.4f",
				i, got[i].Chroma, greyChroma)
		}
	}
}

func TestExtractPaletteDegenerate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		in      []stdcolor.NRGBA
		want    int
		leader  stdcolor.NRGBA
		wantAll float64
	}{
		{name: "nil", in: nil},
		{name: "empty", in: []stdcolor.NRGBA{}},
		{name: "transparent", in: []stdcolor.NRGBA{{R: 0xff, G: 0x00, B: 0x00, A: 0x00}}},
		{name: "one colour", in: []stdcolor.NRGBA{red}, want: 1, leader: red, wantAll: 1},
		{name: "one colour repeated", in: repeat(red, 9), want: 1, leader: red, wantAll: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractPalette(tc.in)
			if len(got) != tc.want {
				t.Fatalf("got %d candidates %v, want %d", len(got), colors(got), tc.want)
			}
			if tc.want == 0 {
				return
			}
			if got[0].Color != tc.leader {
				t.Errorf("leader = %v, want %v", got[0].Color, tc.leader)
			}
			if math.Abs(got[0].Share-tc.wantAll) > 0.001 {
				t.Errorf("share = %.3f, want %.3f", got[0].Share, tc.wantAll)
			}
		})
	}
}

func TestExtractPaletteSkipsTransparent(t *testing.T) {
	clear := stdcolor.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 0x02}
	got := ExtractPalette([]stdcolor.NRGBA{red, clear, blue})
	if len(got) != 2 {
		t.Fatalf("got %d candidates %v, want 2", len(got), colors(got))
	}
	for _, c := range got {
		if math.Abs(c.Share-0.5) > 0.001 {
			t.Errorf("%v share = %.3f, want 0.5 — the invisible entry was counted", c.Color, c.Share)
		}
	}
}

// A palette read off a style comes out of a map, so the answer must not depend
// on the order of its entries.
func TestExtractPaletteOrderIndependent(t *testing.T) {
	in := palette(repeat(grey, 5), repeat(orange, 3), repeat(blue, 2), repeat(beige, 4))
	want := ExtractPalette(in)
	// A fixed stride, not a random shuffle: a test that fails only sometimes is a
	// test nobody can act on. The stride is coprime with the length, so it visits
	// every entry exactly once.
	shuffled := make([]stdcolor.NRGBA, len(in))
	for i := range in {
		shuffled[i] = in[(i*5)%len(in)]
	}
	got := ExtractPalette(shuffled)
	if len(got) != len(want) {
		t.Fatalf("shuffled gave %d candidates %v, want %d %v",
			len(got), colors(got), len(want), colors(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("rank %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestExtractPaletteWithOptions(t *testing.T) {
	in := []stdcolor.NRGBA{red, orange, green, blue, grey, beige}
	if got := ExtractPaletteWith(in, Options{Max: 2}); len(got) != 2 {
		t.Errorf("Max 2 gave %d candidates %v", len(got), colors(got))
	}
	want := ExtractPalette(in)
	got := ExtractPaletteWith(in, Options{Samples: 4})
	if len(got) != len(want) {
		t.Fatalf("Samples changed the answer: %v vs %v", colors(got), colors(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Samples changed rank %d: %+v vs %+v", i, got[i], want[i])
		}
	}
}
