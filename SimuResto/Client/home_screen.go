package client

import (
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type ScreenMode int

const (
	Home ScreenMode = iota
	Running
	Paused
	Configuring
)

var (
	homePanel  = centredRect(screenHeight/2-180, 460, 360)
	homeStart  = centredRect(homePanel.Y+160, 300, 60)
	homeQuit   = centredRect(homeStart.Y+80, 300, 60)
	homeHeader = 80
)

func HomeStartHit(x, y int) bool { return homeStart.contains(x, y) }
func HomeQuitHit(x, y int) bool  { return homeQuit.contains(x, y) }

func DrawHomeScreen(screen *ebiten.Image) {
	s := widgetSprites()
	drawCoverBackground(screen)

	drawPanel(screen, homePanel, "", homeHeader)
	drawTextCentred(screen, "SimuResto", s.titleFace, homePanel.centreX(), homePanel.Y+homeHeader/2, color.White)
	drawTextCentred(screen, "University canteen simulation", s.bodyFace, homePanel.centreX(), homePanel.Y+118, textMuted)

	drawButton(screen, homeStart, "Start", greenButton)
	drawButton(screen, homeQuit, "Quit", lightButton)
}

var (
	coverTop    = color.RGBA{R: 52, G: 120, B: 186, A: 255}
	coverBottom = color.RGBA{R: 20, G: 40, B: 74, A: 255}
	coverOnce   sync.Once
	cover       *ebiten.Image
)

func drawCoverBackground(screen *ebiten.Image) {
	coverOnce.Do(func() {
		cover = ebiten.NewImage(screenWidth, screenHeight)
		for y := range screenHeight {
			vector.FillRect(cover, 0, float32(y), screenWidth, 1, mixColours(nrgba(coverTop), nrgba(coverBottom), float64(y)/screenHeight), false)
		}
	})
	screen.DrawImage(cover, nil)
}

func nrgba(c color.RGBA) color.NRGBA {
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
