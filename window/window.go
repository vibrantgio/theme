package window

import (
	"image/color"

	"gioui.org/layout"

	"github.com/reactivego/rx"

	"github.com/vibrantgio/mvu"
	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
	"github.com/vibrantgio/theme/typeset"
)

type Window struct {
	*mvu.Window
	Theme rx.Observable[theme.Theme]
}

func New(w *mvu.Window, theme rx.Observable[theme.Theme]) *Window {
	return &Window{Window: w, Theme: theme}
}

// Render runs until the window is destroyed and cannot be restarted: a second
// Render call on the same window is not supported, so build a new window
// instead. Every layer lays out on the window background of the theme as its
// fill, [typeset.WithFill]. The embedded w.Window.Render takes plain layers,
// at the cost of the theme scoping and of that fill.
func (w *Window) Render(build func(theme rx.Observable[theme.Theme]) []rx.Observable[layout.Widget]) rx.Subscription {
	return w.Window.Render(OnWindowBackground(w.Theme, build(w.Theme)...)...)
}

func OnWindowBackground(th rx.Observable[theme.Theme], layers ...rx.Observable[layout.Widget]) []rx.Observable[layout.Widget] {
	fills := rx.Map(rx.SwitchMap(th, func(t theme.Theme) rx.Observable[tokens.PlatformColors] {
		return t.Platform
	}), func(p tokens.PlatformColors) color.NRGBA {
		return p.WindowBackground
	})
	out := make([]rx.Observable[layout.Widget], len(layers))
	for i, l := range layers {
		out[i] = rx.Map(rx.CombineLatest2(l, fills), func(n rx.Tuple2[layout.Widget, color.NRGBA]) layout.Widget {
			draw, fill := n.First, n.Second
			if draw == nil {
				return nil
			}
			return func(gtx layout.Context) layout.Dimensions {
				return draw(typeset.WithFill(gtx, fill))
			}
		})
	}
	return out
}
