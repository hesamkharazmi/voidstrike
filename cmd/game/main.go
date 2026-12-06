// Command game runs VoidStrike natively (Linux/macOS/Windows) or in a browser
// when compiled with GOOS=js GOARCH=wasm.
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hesamkharazmi/voidstrike/internal/app"
)

func main() {
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("VoidStrike — Neon Dogfight Protocol")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(960, 540, -1, -1)
	ebiten.SetTPS(60)
	ebiten.SetScreenClearedEveryFrame(true)

	game := app.New()
	defer func() {
		_ = game.Close()
	}()

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
