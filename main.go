package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Game struct{}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, "In Caeli")
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	// Outside size is in device-independent pixels; scale for sharp HiDPI output.
	s := ebiten.Monitor().DeviceScaleFactor()
	return int(float64(outsideWidth) * s), int(float64(outsideHeight) * s)
}

func main() {
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("In Caeli")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
