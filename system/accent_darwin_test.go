package system

import "testing"

func TestAccentFromIndex(t *testing.T) {
	cases := []struct {
		raw  int
		want Accent
	}{
		{-1, AccentGraphite},
		{0, AccentRed},
		{1, AccentOrange},
		{2, AccentYellow},
		{3, AccentGreen},
		{4, AccentBlue},
		{5, AccentPurple},
		{6, AccentPink},
		{7, AccentDefault}, // unassigned by macOS; fold, don't guess
		{-2, AccentDefault},
		{42, AccentDefault},
	}
	for _, tc := range cases {
		if got := accentFromIndex(tc.raw); got != tc.want {
			t.Errorf("accentFromIndex(%d) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestAccentColorTotal(t *testing.T) {
	for a := AccentRed; a <= AccentGraphite; a++ {
		if _, ok := a.Color(); !ok {
			t.Errorf("Accent(%d).Color() not defined", a)
		}
	}
	for _, a := range []Accent{AccentDefault, Accent(-1), AccentGraphite + 1} {
		if _, ok := a.Color(); ok {
			t.Errorf("Accent(%d).Color() should be undefined", a)
		}
	}
}
