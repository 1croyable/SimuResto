package client

import (
	"fmt"
	"time"

	engine "simuresto/SimuResto/Engine"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	resultsPanel    = centredRect((screenHeight-640)/2, 820, 640)
	resultsRestart  = widgetRect{X: resultsPanel.centreX() - 310, Y: resultsPanel.Y + resultsPanel.H - 84, W: 300, H: 60}
	resultsMainMenu = widgetRect{X: resultsPanel.centreX() + 10, Y: resultsPanel.Y + resultsPanel.H - 84, W: 300, H: 60}
)

const (
	resultsRowH    = 30
	resultsNoValue = "-"
)

func ResultsRestartHit(x, y int) bool  { return resultsRestart.contains(x, y) }
func ResultsMainMenuHit(x, y int) bool { return resultsMainMenu.contains(x, y) }

func clockLabel(d time.Duration) string {
	minutes := int(d / time.Minute)
	return fmt.Sprintf("%02d:%02d", (minutes/60)%24, minutes%60)
}

// DrawResults shows the lunch and dinner results over the frozen restaurant.
func DrawResults(screen *ebiten.Image, snapshot engine.Snapshot) {
	s := widgetSprites()
	vector.FillRect(screen, 0, 0, screenWidth, screenHeight, overlay, false)
	drawPanel(screen, resultsPanel, "Simulation finished", 64)

	start := snapshot.Settings.StartTime
	drawTextCentred(screen, fmt.Sprintf("Simulated %s - %s", clockLabel(start), clockLabel(start+snapshot.Duration)),
		s.smallFace, resultsPanel.centreX(), resultsPanel.Y+88, textMuted)

	labelX := resultsPanel.X + 60
	columnX := [2]int{resultsPanel.X + resultsPanel.W*58/100, resultsPanel.X + resultsPanel.W*82/100}
	y := resultsPanel.Y + 116

	for i, meal := range snapshot.Meals {
		drawTextCentred(screen, meal.Name, s.buttonFace, columnX[i], y+resultsRowH/2, textDark)
	}
	y += resultsRowH
	vector.FillRect(screen, float32(resultsPanel.X+40), float32(y), float32(resultsPanel.W-80), 2, groupBand, false)
	y += 6

	row := func(label string, value func(engine.MealSummary) string) {
		drawTextLeft(screen, label, s.bodyFace, labelX, y+resultsRowH/2, textDark)
		for i, meal := range snapshot.Meals {
			text := resultsNoValue
			if meal.Arrived > 0 {
				text = value(meal)
			}
			drawTextCentred(screen, text, s.bodyFace, columnX[i], y+resultsRowH/2, textDark)
		}
		y += resultsRowH
	}

	row("Students arrived", func(m engine.MealSummary) string { return fmt.Sprint(m.Arrived) })
	row("Finished their meal", func(m engine.MealSummary) string { return fmt.Sprint(m.Completed) })
	row("Gave up waiting", func(m engine.MealSummary) string { return fmt.Sprint(m.Abandoned) })
	row("Still inside at the end", func(m engine.MealSummary) string { return fmt.Sprint(m.Unfinished) })
	row("Abandonment rate", func(m engine.MealSummary) string { return fmt.Sprintf("%.1f%%", m.AbandonmentRate*100) })
	row("Meals paid", func(m engine.MealSummary) string { return fmt.Sprint(m.MealsServed) })

	y += 8
	drawTextLeft(screen, "Average wait at each counter", s.smallFace, labelX, y+resultsRowH/2, textMuted)
	y += resultsRowH
	for c, name := range engine.CounterNames {
		row(name, func(m engine.MealSummary) string {
			if m.AverageWait[c] == 0 {
				return resultsNoValue
			}
			return fmt.Sprintf("%.1f s", m.AverageWait[c].Seconds())
		})
	}

	drawTextCentred(screen, fmt.Sprintf("Longest queue of the day: %d students", snapshot.Metrics.MaxQueueLength),
		s.smallFace, resultsPanel.centreX(), y+22, textMuted)

	drawButton(screen, resultsRestart, "Restart", blueButton)
	drawButton(screen, resultsMainMenu, "Main Menu", lightButton)
}
