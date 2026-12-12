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
	Finished
)

const homeTitleY = 56

const coverBrightness = 0.9

var (
	homeStart = centredRect(476, 341, 71)
	homeQuit  = centredRect(homeStart.Y+homeStart.H+30, 343, 67)
)

func HomeStartHit(x, y int) bool { return homeStart.contains(x, y) }
func HomeQuitHit(x, y int) bool  { return homeQuit.contains(x, y) }

func DrawHomeScreen(screen *ebiten.Image) {
	drawCoverBackground(screen)

	title := sprites().coverTitle
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64((screenWidth-title.Bounds().Dx())/2), homeTitleY)
	op.ColorScale.Scale(coverBrightness, coverBrightness, coverBrightness, 1)
	screen.DrawImage(title, op)

	drawPictureButton(screen, homeStart, sprites().startButton, coverBrightness)
	drawPictureButton(screen, homeQuit, sprites().quitButton, coverBrightness)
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
