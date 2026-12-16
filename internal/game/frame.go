package game

import "github.com/AbuDhabi/in-caeli/internal/ui"

// frame is the layout of the in-game screen frame (see docs/interface.md#screen-layout).
type frame struct {
	top, nav, main, details, log ui.Rect
	overlay                      bool // the details panel overlays the main view
}

// Frame sizes before scale, px.
const (
	topBarHeight = 28
	navWidth     = 130
	detailsWidth = 300
	logHeight    = 110
	minMainWidth = 480 // below this the details panel overlays the main view
)

// layoutFrame returns the frame for a w×h screen at the given scale.
func layoutFrame(w, h, scale float64) frame {
	var f frame
	all := ui.Rect{W: w, H: h}
	f.top, all = all.SplitTop(topBarHeight * scale)
	body, logArea := all.SplitTop(max(0, all.H-logHeight*scale))
	f.log = logArea
	f.nav, body = body.SplitLeft(navWidth * scale)
	dw := detailsWidth * scale
	if body.W-dw >= minMainWidth*scale {
		f.main, f.details = body.SplitLeft(body.W - dw)
	} else {
		f.main, f.overlay = body, true
		dw = min(dw, body.W)
		f.details = ui.Rect{X: body.X + body.W - dw, Y: body.Y, W: dw, H: body.H}
	}
	return f
}
