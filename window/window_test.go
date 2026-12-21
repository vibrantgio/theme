package window_test

import (
	"context"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/reactivego/rx"

	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
	"github.com/vibrantgio/theme/window"
)

func collect[T any](obs rx.Observable[T]) ([]T, error) {
	var out []T
	err := obs.Subscribe(context.Background(), func(v T, _ error, done bool) {
		if !done {
			out = append(out, v)
		}
	}).Wait()
	return out, err
}

func lightTheme() theme.Theme {
	return theme.Theme{
		Platform:   rx.Of(tokens.PlatformLight),
		Typography: rx.Of(tokens.DefaultTypography),
		Density:    rx.Of(tokens.Comfortable),
		Motion:     rx.Of(tokens.Motion),
		Spacing:    rx.Of(tokens.Spacing),
		Radius:     rx.Of(tokens.Radius),
	}
}

func darkTheme() theme.Theme {
	return theme.Theme{
		Platform:   rx.Of(tokens.PlatformDark),
		Typography: rx.Of(tokens.DefaultTypography),
		Density:    rx.Of(tokens.Comfortable),
		Motion:     rx.Of(tokens.Motion),
		Spacing:    rx.Of(tokens.Spacing),
		Radius:     rx.Of(tokens.Radius),
	}
}

// The test does not invoke [Window.Render]: that would call
// [mvu.Window.Render], which blocks on Gio's OS event loop and requires
// app.Main() plus a real display.
func TestPerWindowThemeIsolation(t *testing.T) {
	// Nil makes the dependency on the event loop explicit: the build callback
	// never reads the mvu.Window.
	winA := window.New(nil, rx.Of(lightTheme()))
	winB := window.New(nil, rx.Of(darkTheme()))

	var capturedA, capturedB []tokens.PlatformColors
	captureColors := func(dst *[]tokens.PlatformColors) func(rx.Observable[theme.Theme]) []rx.Observable[layout.Widget] {
		return func(themeObs rx.Observable[theme.Theme]) []rx.Observable[layout.Widget] {
			return []rx.Observable[layout.Widget]{
				rx.SwitchMap(themeObs, func(th theme.Theme) rx.Observable[layout.Widget] {
					return rx.Map(th.Platform, func(c tokens.PlatformColors) layout.Widget {
						*dst = append(*dst, c)
						return func(layout.Context) layout.Dimensions {
							return layout.Dimensions{}
						}
					})
				}),
			}
		}
	}

	// build(w.Theme) is what (*Window).Render does internally. Calling it
	// directly drives the layer observables to completion without entering
	// mvu's event loop.
	layersA := captureColors(&capturedA)(winA.Theme)
	layersB := captureColors(&capturedB)(winB.Theme)

	if _, err := collect(layersA[0]); err != nil {
		t.Fatalf("window A layer subscribe: %v", err)
	}
	if _, err := collect(layersB[0]); err != nil {
		t.Fatalf("window B layer subscribe: %v", err)
	}

	if len(capturedA) != 1 || capturedA[0] != tokens.PlatformLight {
		t.Errorf("window A captured colours: got %+v, want [PlatformLight]", capturedA)
	}
	if len(capturedB) != 1 || capturedB[0] != tokens.PlatformDark {
		t.Errorf("window B captured colours: got %+v, want [PlatformDark]", capturedB)
	}

	for _, c := range capturedA {
		if c == tokens.PlatformDark {
			t.Errorf("window A leaked window B's PlatformDark colour: %+v", capturedA)
		}
	}
	for _, c := range capturedB {
		if c == tokens.PlatformLight {
			t.Errorf("window B leaked window A's PlatformLight colour: %+v", capturedB)
		}
	}
}

// If New wrapped or transformed the argument, two windows built with one
// upstream observable would no longer share it, or two windows with different
// observables would share a transformed cache.
func TestThemeFieldIsTheArgument(t *testing.T) {
	want := rx.Of(lightTheme())
	w := window.New(nil, want)
	// rx.Observable is a function type, so the test compares emissions and
	// not identities.
	gotThemes, err := collect(w.Theme)
	if err != nil {
		t.Fatalf("collect Theme: %v", err)
	}
	wantThemes, err := collect(want)
	if err != nil {
		t.Fatalf("collect want: %v", err)
	}
	if len(gotThemes) != len(wantThemes) || len(gotThemes) != 1 {
		t.Fatalf("emission count mismatch: w.Theme=%d, want=%d", len(gotThemes), len(wantThemes))
	}
	gotColors, err := collect(gotThemes[0].Platform)
	if err != nil {
		t.Fatalf("collect Platform: %v", err)
	}
	if len(gotColors) != 1 || gotColors[0] != tokens.PlatformLight {
		t.Errorf("Theme passed through New differs from input: got %+v", gotColors)
	}
}

func TestEveryLayerLaysOutOnTheWindowBackground(t *testing.T) {
	for _, tc := range []struct {
		name string
		th   theme.Theme
		set  tokens.PlatformColors
	}{{"light", lightTheme(), tokens.PlatformLight}, {"dark", darkTheme(), tokens.PlatformDark}} {
		var got color.NRGBA
		var ok bool
		layer := rx.Of[layout.Widget](func(gtx layout.Context) layout.Dimensions {
			got, ok = typeset.Fill(gtx)
			return layout.Dimensions{}
		})
		draws, err := collect(window.OnWindowBackground(rx.Of(tc.th), layer)[0])
		if err != nil || len(draws) != 1 {
			t.Fatalf("%s: %d draws, err %v", tc.name, len(draws), err)
		}
		draws[0](layout.Context{Ops: new(op.Ops)})
		if !ok || got != tc.set.WindowBackground {
			t.Errorf("%s: the layer's fill is %v %v, want the window background %v", tc.name, got, ok, tc.set.WindowBackground)
		}
	}
}
