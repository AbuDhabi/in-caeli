package game

import "testing"

func TestHaloImage(t *testing.T) {
	const w, h, m = 40.0, 20.0, 10.0
	img := haloImage(w, h, m)
	b := img.Bounds()
	if b.Dx() != int(w+2*m) || b.Dy() != int(h+2*m) {
		t.Fatalf("image is %dx%d, want %dx%d", b.Dx(), b.Dy(), int(w+2*m), int(h+2*m))
	}
	// Ebitengine reads *image.RGBA pixels as premultiplied alpha, so stored
	// white must satisfy r=g=b=a; RGB=255 with a lower alpha renders opaque.
	for y := range b.Dy() {
		for x := range b.Dx() {
			o := img.PixOffset(x, y)
			if r, g, bl, a := img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3]; r != a || g != a || bl != a {
				t.Fatalf("pixel (%d,%d) is r=%d g=%d b=%d a=%d, want premultiplied white r=g=b=a", x, y, r, g, bl, a)
			}
		}
	}
	px := func(x, y int) uint8 { return img.Pix[img.PixOffset(x, y)+3] }
	if a := px(b.Dx()/2, b.Dy()/2); a != 220 {
		t.Errorf("center alpha is %d, want 220", a)
	}
	if a := px(int(m/2), b.Dy()/2); a != 110 {
		t.Errorf("half-way alpha is %d, want 110 (smoothstep fades to clear)", a)
	}
	if a := px(0, 0); a != 0 {
		t.Errorf("corner alpha is %d, want 0", a)
	}
	// The glow fades monotonically from inside the box to the edge.
	cy := b.Dy() / 2
	for x := b.Dx() / 2; x < b.Dx()-1; x++ {
		if px(x+1, cy) > px(x, cy) {
			t.Fatalf("alpha rises from x=%d (%d) to x=%d (%d); the halo must fade outward", x, px(x, cy), x+1, px(x+1, cy))
		}
	}
}
