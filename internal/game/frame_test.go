package game

import (
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/ui"
)

func TestLayoutFrame(t *testing.T) {
	f := layoutFrame(1280, 720, 1)
	want := frame{
		top:     ui.Rect{X: 0, Y: 0, W: 1280, H: 28},
		nav:     ui.Rect{X: 0, Y: 28, W: 130, H: 582},
		main:    ui.Rect{X: 130, Y: 28, W: 850, H: 582},
		details: ui.Rect{X: 980, Y: 28, W: 300, H: 582},
		log:     ui.Rect{X: 0, Y: 610, W: 1280, H: 110},
	}
	if f != want {
		t.Errorf("1280×720:\n got %+v\nwant %+v", f, want)
	}

	f = layoutFrame(2560, 1440, 2) // HiDPI: same layout, twice the size
	if f.main != (ui.Rect{X: 260, Y: 56, W: 1700, H: 1164}) || f.overlay {
		t.Errorf("2560×1440 at scale 2: main %+v overlay %v", f.main, f.overlay)
	}

	f = layoutFrame(800, 600, 1) // 800-130-300 < 480: details overlay the main view
	if !f.overlay || f.main.W != 670 || f.details != (ui.Rect{X: 500, Y: 28, W: 300, H: 462}) {
		t.Errorf("narrow: %+v", f)
	}

	f = layoutFrame(300, 100, 1) // tiny: nothing negative
	for _, r := range []ui.Rect{f.top, f.nav, f.main, f.details, f.log} {
		if r.W < 0 || r.H < 0 {
			t.Errorf("tiny: negative rect %+v", r)
		}
	}
}
