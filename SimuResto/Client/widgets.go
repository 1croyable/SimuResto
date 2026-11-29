package client

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"sync"

	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	screenWidth  = environment.Width
	screenHeight = environment.Height
)

type widgetRect struct {
	X, Y, W, H int
}

func (r widgetRect) contains(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

func (r widgetRect) centreX() int { return r.X + r.W/2 }

func centredRect(y, w, h int) widgetRect {
	return widgetRect{X: (screenWidth - w) / 2, Y: y, W: w, H: h}
}

type buttonStyle int

const (
	blueButton buttonStyle = iota
	greenButton
	lightButton
)

// The parts of a widget image that keep their size when it is stretched.
type sliceInsets struct {
	left, top, right, bottom int
}

const buttonElevation = 4

var (
	raisedInsets = sliceInsets{left: 8, top: 8, right: 8, bottom: 8 + buttonElevation}
	flatInsets   = sliceInsets{left: 8, top: 8, right: 8, bottom: 8}
	inputInsets  = sliceInsets{left: 6, top: 6, right: 6, bottom: 4}
)

var (
	textDark  = color.RGBA{R: 58, G: 62, B: 82, A: 255}
	textMuted = color.RGBA{R: 112, G: 118, B: 140, A: 255}
	textError = color.RGBA{R: 214, G: 64, B: 64, A: 255}
	groupBand = color.RGBA{R: 196, G: 206, B: 228, A: 255}
	rowActive = color.RGBA{R: 160, G: 214, B: 245, A: 255}
	overlay   = color.RGBA{R: 14, G: 24, B: 40, A: 170}
)

type widgetSpriteSet struct {
	raised, pressed     map[buttonStyle]*ebiten.Image
	panel, panelHeader  *ebiten.Image
	input               *ebiten.Image
	settingsIcons       *ebiten.Image
	square, squareDown  *ebiten.Image
	headFace            text.Face
	buttonFace          text.Face
	bodyFace, smallFace text.Face
	valueFace           text.Face
}

var widgetSprites = sync.OnceValue(func() *widgetSpriteSet {
	future := loadFont("widgets/kenney_future.ttf")
	regular := fontSource(goregular.TTF)

	return &widgetSpriteSet{
		raised: map[buttonStyle]*ebiten.Image{
			blueButton:  loadSprite("widgets/button_blue.png"),
			greenButton: loadSprite("widgets/button_green.png"),
			lightButton: loadSprite("widgets/button_light.png"),
		},

		pressed: map[buttonStyle]*ebiten.Image{
			blueButton:  loadSprite("widgets/button_blue_pressed.png"),
			greenButton: loadSprite("widgets/button_green_pressed.png"),
			lightButton: loadSprite("widgets/button_light_pressed.png"),
		},

		panel:         loadSprite("widgets/panel.png"),
		panelHeader:   loadSprite("widgets/panel_header.png"),
		input:         loadSprite("widgets/input.png"),
		settingsIcons: loadSprite("widgets/settings_icons.png"),
		square:        loadSprite("widgets/square_blue.png"),
		squareDown:    loadSprite("widgets/square_blue_pressed.png"),

		headFace:   &text.GoTextFace{Source: future, Size: 22},
		buttonFace: &text.GoTextFace{Source: future, Size: 18},
		bodyFace:   &text.GoTextFace{Source: regular, Size: 16},
		smallFace:  &text.GoTextFace{Source: regular, Size: 14},
		valueFace:  &text.GoTextFace{Source: regular, Size: 22},
	}
})

func loadFont(name string) *text.GoTextFaceSource {
	data, err := assetFiles.ReadFile("assets/" + name)
	if err != nil {
		panic(err)
	}
	return fontSource(data)
}

func fontSource(data []byte) *text.GoTextFaceSource {
	source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return source
}

// Stretching a small button image whole would distort its rounded corners, so it is drawn in nine slices.
func drawNineSlice(dst, src *ebiten.Image, r widgetRect, in sliceInsets) {
	drawNineSliceBrightened(dst, src, r, in, 1)
}

func drawNineSliceBrightened(dst, src *ebiten.Image, r widgetRect, in sliceInsets, brightness float32) {
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()

	srcCols := [4]int{0, in.left, sw - in.right, sw}
	srcRows := [4]int{0, in.top, sh - in.bottom, sh}
	dstCols := [4]int{r.X, r.X + in.left, r.X + r.W - in.right, r.X + r.W}
	dstRows := [4]int{r.Y, r.Y + in.top, r.Y + r.H - in.bottom, r.Y + r.H}

	for row := range 3 {
		for col := range 3 {
			from := image.Rect(srcCols[col], srcRows[row], srcCols[col+1], srcRows[row+1])
			toW, toH := dstCols[col+1]-dstCols[col], dstRows[row+1]-dstRows[row]
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(float64(toW)/float64(from.Dx()), float64(toH)/float64(from.Dy()))
			op.GeoM.Translate(float64(dstCols[col]), float64(dstRows[row]))
			op.ColorScale.Scale(brightness, brightness, brightness, 1)
			dst.DrawImage(src.SubImage(from).(*ebiten.Image), op)
		}
	}
}

func drawButton(screen *ebiten.Image, r widgetRect, label string, style buttonStyle) {
	s := widgetSprites()
	hovered, pressed := buttonState(r)

	face := drawRaisedOrPressed(screen, r, s.raised[style], s.pressed[style], hovered, pressed)

	textColour := color.Color(color.White)
	if style == lightButton {
		textColour = textDark
	}
	drawTextCentred(screen, label, s.buttonFace, face.centreX(), face.Y+face.H/2, textColour)
}

func drawSquareButton(screen *ebiten.Image, r widgetRect, symbol string) {
	s := widgetSprites()
	hovered, pressed := buttonState(r)
	face := drawRaisedOrPressed(screen, r, s.square, s.squareDown, hovered, pressed)
	drawTextCentred(screen, symbol, s.headFace, face.centreX(), face.Y+face.H/2, color.White)
}

func buttonState(r widgetRect) (hovered, pressed bool) {
	hovered = r.contains(ebiten.CursorPosition())
	return hovered, hovered && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
}

const hoverBrightness = 1.12

const (
	pictureButtonSink = 3    // How far a pressed picture button moves down.
	pressedBrightness = 0.88 // A pressed picture button darkens a little.

	// The soft shadow under a picture button: how far below it falls, how far it spreads, how dark it is.
	shadowDrop    = 8
	shadowSpread  = 4
	shadowOpacity = 0.6
)

// drawPictureButton draws a button whose whole look, label included, is one picture, over a soft shadow:
// lighter under the cursor, and pushed down and darker while held. brightness scales the picture's colours.
func drawPictureButton(screen *ebiten.Image, r widgetRect, picture *ebiten.Image, brightness float32) {
	hovered, pressed := buttonState(r)
	drawSoftShadow(screen, picture, r.X, r.Y+shadowDrop)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(float64(r.X), float64(r.Y))
	switch {
	case pressed:
		op.GeoM.Translate(0, pictureButtonSink)
		brightness *= pressedBrightness
	case hovered:
		brightness *= hoverBrightness
	}
	op.ColorScale.Scale(brightness, brightness, brightness, 1)
	screen.DrawImage(picture, op)
}

// drawSoftShadow draws the picture's outline in black at (x, y), blurred by drawing it many times
// slightly apart, each faint, so the overlap is darkest in the middle and fades at the edges.
func drawSoftShadow(screen, picture *ebiten.Image, x, y int) {
	const steps = 5 // Copies across and down.
	each := float32(1 - math.Pow(1-shadowOpacity, 1.0/(steps*steps)))
	for i := range steps {
		for j := range steps {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+(i-steps/2)*shadowSpread/2), float64(y+(j-steps/2)*shadowSpread/2))
			op.ColorScale.Scale(0, 0, 0, each)
			screen.DrawImage(picture, op)
		}
	}
}

func drawRaisedOrPressed(screen *ebiten.Image, r widgetRect, raised, pressedImage *ebiten.Image, hovered, pressed bool) widgetRect {
	if pressed {
		face := widgetRect{X: r.X, Y: r.Y + buttonElevation, W: r.W, H: r.H - buttonElevation}
		drawNineSlice(screen, pressedImage, face, flatInsets)
		return face
	}
	brightness := float32(1)
	if hovered {
		brightness = hoverBrightness
	}
	drawNineSliceBrightened(screen, raised, r, raisedInsets, brightness)
	return widgetRect{X: r.X, Y: r.Y, W: r.W, H: r.H - buttonElevation}
}

func drawPanel(screen *ebiten.Image, r widgetRect, title string, headerH int) {
	s := widgetSprites()
	drawNineSlice(screen, s.panel, r, raisedInsets)
	header := widgetRect{X: r.X, Y: r.Y, W: r.W, H: headerH}
	drawNineSlice(screen, s.panelHeader, header, flatInsets)
	drawTextCentred(screen, title, s.headFace, header.centreX(), header.Y+header.H/2, color.White)
}

func drawInputBox(screen *ebiten.Image, r widgetRect) {
	drawNineSlice(screen, widgetSprites().input, r, inputInsets)
}

func drawTextCentred(screen *ebiten.Image, label string, face text.Face, cx, cy int, clr color.Color) {
	drawText(screen, label, face, cx, cy, text.AlignCenter, clr)
}

func drawTextLeft(screen *ebiten.Image, label string, face text.Face, x, cy int, clr color.Color) {
	drawText(screen, label, face, x, cy, text.AlignStart, clr)
}

func drawText(screen *ebiten.Image, label string, face text.Face, x, cy int, align text.Align, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(cy))
	op.LayoutOptions.PrimaryAlign = align
	op.LayoutOptions.SecondaryAlign = text.AlignCenter
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(screen, label, face, op)
}
