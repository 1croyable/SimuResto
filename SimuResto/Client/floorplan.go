package client

import (
	"strconv"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"
	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// prerendered background
func DrawFloorplan(screen *ebiten.Image, snapshot engine.Snapshot) {
	backgroundOnce.Do(func() { background = buildStaticBackground(snapshot.Layout) })
	screen.DrawImage(background, nil)

	layout := snapshot.Layout
	drawDoors(screen, layout, snapshot.OperatingPhase == environment.OperatingOpen)
	drawSaucePortions(screen, layout.WaterAndSauceRegion, snapshot.SaucePortions)
	drawWorkers(screen, snapshot.Staff)
}

func drawDoors(screen *ebiten.Image, layout engine.LayoutSnapshot, open bool) {
	if len(layout.Doors) < 2 {
		return
	}
	door1, door2 := layout.Doors[0], layout.Doors[1]
	// Door1 is a double door that slides apart when the canteen opens.
	leaf := door1.Width / 2
	if open {
		leaf = 4
	}
	vector.FillRect(screen, door1.X, door1.Y+4, leaf, door1.Height-8, doorWood, false)
	vector.FillRect(screen, door1.X+door1.Width-leaf, door1.Y+4, leaf, door1.Height-8, doorWood, false)
	vector.StrokeRect(screen, door1.X, door1.Y, door1.Width, door1.Height, 2, wallDark, false)
	// Door2 stays open; only its frame is drawn.
	vector.FillRect(screen, door2.X, door2.Y, door2.Width, 3, wallDark, false)
	vector.FillRect(screen, door2.X, door2.Y+door2.Height-3, door2.Width, 3, wallDark, false)
}

func drawSaucePortions(screen *ebiten.Image, station environment.Region, portions int) {
	text := strconv.Itoa(portions)
	ebitenutil.DebugPrintAt(screen, text, int(station.X+station.Width/2)-3*len(text), int(station.Y+station.Height/2)-8)
}

func drawWorkers(screen *ebiten.Image, staff []engine.WorkerSnapshot) {
	for _, worker := range staff {
		if worker.Staff.Role != agents.Cashier {
			drawStaff(screen, 0, faceUp, worker.Position)
			continue
		}
		drawSeatedStaff(screen, 1, faceLeft, worker.Position)
		drawChairBack(screen, worker.Position, agents.Vector{X: -1})
	}
}

func drawChairBack(screen *ebiten.Image, position agents.Point, facing agents.Vector) {
	x, y := float32(position.X), float32(position.Y)
	if facing.Y < 0 {
		vector.FillRect(screen, x-7, y-5, 14, 4, chairBack, false)
		return
	}
	vector.FillRect(screen, x+4, y-14, 3, 12, chairBack, false)
}
