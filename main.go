package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/game"
)

func main() {
	g, err := game.New()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle("In Caeli")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
