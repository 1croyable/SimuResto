package client

import (
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	blackoutFade = 700 * time.Millisecond // fading to black, and back
	blackoutHold = 1200 * time.Millisecond
)

type blackoutPhase int

const (
	blackoutIdle blackoutPhase = iota
	blackoutFadingOut
	blackoutHolding
	blackoutFadingIn
)

// Blackout fades the screen to black, stays black for a moment, then fades back in.
// The caller changes the scene while the screen is black.
type Blackout struct {
	phase   blackoutPhase
	started time.Time
	label   string
}

func (b *Blackout) Active() bool { return b.phase != blackoutIdle }

func (b *Blackout) Start(label string) {
	b.phase = blackoutFadingOut
	b.started = time.Now()
	b.label = label
}

func (b *Blackout) Reset() { *b = Blackout{} }

// Update moves the fade along. It returns true once, when the screen has just turned fully black.
func (b *Blackout) Update() bool {
	elapsed := time.Since(b.started)
	switch b.phase {
	case blackoutFadingOut:
		if elapsed >= blackoutFade {
			b.phase, b.started = blackoutHolding, time.Now()
			return true
		}
	case blackoutHolding:
		if elapsed >= blackoutHold {
			b.phase, b.started = blackoutFadingIn, time.Now()
		}
	case blackoutFadingIn:
		if elapsed >= blackoutFade {
			b.phase = blackoutIdle
		}
	}
	return false
}

func (b *Blackout) Draw(screen *ebiten.Image) {
	if b.phase == blackoutIdle {
		return
	}
	progress := min(1, float64(time.Since(b.started))/float64(blackoutFade))
	alpha := 1.0
	switch b.phase {
	case blackoutFadingOut:
		alpha = progress
	case blackoutFadingIn:
		alpha = 1 - progress
	}

	vector.FillRect(screen, 0, 0, screenWidth, screenHeight, color.NRGBA{A: uint8(alpha * 255)}, false)
	if b.label != "" {
		textColour := color.NRGBA{R: 255, G: 255, B: 255, A: uint8(alpha * 255)}
		drawTextCentred(screen, b.label, widgetSprites().headFace, screenWidth/2, screenHeight/2, textColour)
	}
}
