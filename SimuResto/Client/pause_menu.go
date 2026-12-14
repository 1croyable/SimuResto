package client

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	pausePanel     = centredRect(screenHeight/2-315, 480, 630)
	pauseSpeedY    = pausePanel.Y + 132 // Centre line of the speed stepper.
	pauseMinus     = widgetRect{X: pausePanel.centreX() - 140, Y: pauseSpeedY - 28, W: 56, H: 56}
	pausePlus      = widgetRect{X: pausePanel.centreX() + 84, Y: pauseSpeedY - 28, W: 56, H: 56}
	pauseSpeedBox  = widgetRect{X: pausePanel.centreX() - 70, Y: pauseSpeedY - 24, W: 140, H: 44}
	pauseVolumeY   = pausePanel.Y + 258 // Centre line of the volume stepper.
	pauseVolMinus  = widgetRect{X: pausePanel.centreX() - 140, Y: pauseVolumeY - 28, W: 56, H: 56}
	pauseVolPlus   = widgetRect{X: pausePanel.centreX() + 84, Y: pauseVolumeY - 28, W: 56, H: 56}
	pauseVolumeBox = widgetRect{X: pausePanel.centreX() - 70, Y: pauseVolumeY - 24, W: 140, H: 44}
	pauseResume    = centredRect(pausePanel.Y+340, 300, 60)
	pauseRestart   = centredRect(pauseResume.Y+76, 300, 60)
	pauseMainMenu  = centredRect(pauseRestart.Y+76, 300, 60)
)

var pauseSpeedChoices = [...]float64{0.5, 1, 2, 5, 10, 20, 50, 100}

func AdjustPauseSpeed(current float64, direction int) float64 {
	if direction == 0 {
		return current
	}

	if direction < 0 {
		for i := len(pauseSpeedChoices) - 1; i >= 0; i-- {
			if pauseSpeedChoices[i] < current-0.00001 {
				return pauseSpeedChoices[i]
			}
		}
		return pauseSpeedChoices[0]
	}

	for _, speed := range pauseSpeedChoices {
		if speed > current+0.00001 {
			return speed
		}
	}

	return pauseSpeedChoices[len(pauseSpeedChoices)-1]
}

func AdjustPauseVolume(current, direction int) int {
	return max(0, min(100, current+direction*10))
}

func PauseDecreaseHit(x, y int) bool       { return pauseMinus.contains(x, y) }
func PauseIncreaseHit(x, y int) bool       { return pausePlus.contains(x, y) }
func PauseVolumeDecreaseHit(x, y int) bool { return pauseVolMinus.contains(x, y) }
func PauseVolumeIncreaseHit(x, y int) bool { return pauseVolPlus.contains(x, y) }
func PauseResumeHit(x, y int) bool         { return pauseResume.contains(x, y) }
func PauseRestartHit(x, y int) bool        { return pauseRestart.contains(x, y) }
func PauseMainMenuHit(x, y int) bool       { return pauseMainMenu.contains(x, y) }

func DrawPauseMenu(screen *ebiten.Image, speed float64, volume int) {
	s := widgetSprites()
	vector.FillRect(screen, 0, 0, screenWidth, screenHeight, overlay, false)
	drawPanel(screen, pausePanel, "Paused", 64)

	drawTextCentred(screen, "Simulation speed", s.bodyFace, pausePanel.centreX(), pausePanel.Y+88, textDark)
	drawSquareButton(screen, pauseMinus, "-")
	drawSquareButton(screen, pausePlus, "+")
	drawInputBox(screen, pauseSpeedBox)
	drawTextCentred(screen, fmt.Sprintf("%g×", speed), s.valueFace, pauseSpeedBox.centreX(), pauseSpeedBox.Y+pauseSpeedBox.H/2, textDark)
	drawTextCentred(screen, "simulated seconds per real second", s.smallFace, pausePanel.centreX(), pauseSpeedY+46, textMuted)

	drawTextCentred(screen, "Volume", s.bodyFace, pausePanel.centreX(), pauseVolumeY-44, textDark)
	drawSquareButton(screen, pauseVolMinus, "-")
	drawSquareButton(screen, pauseVolPlus, "+")
	drawInputBox(screen, pauseVolumeBox)
	drawTextCentred(screen, fmt.Sprintf("%d%%", volume), s.valueFace, pauseVolumeBox.centreX(), pauseVolumeBox.Y+pauseVolumeBox.H/2, textDark)

	drawButton(screen, pauseResume, "Resume", greenButton)
	drawButton(screen, pauseRestart, "Restart", blueButton)
	drawButton(screen, pauseMainMenu, "Main Menu", lightButton)
}
