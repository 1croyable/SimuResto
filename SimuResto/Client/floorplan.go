package client

import (
	"image/color"
	"strconv"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	tableColor = color.RGBA{R: 207, G: 224, B: 214, A: 255}
	seatColor  = color.RGBA{R: 112, G: 151, B: 130, A: 255}
)

// DrawFloorplan draws the furniture and counters over the existing simulation layout.
func DrawFloorplan(screen *ebiten.Image, snapshot engine.Snapshot) {
	layout := snapshot.Layout
	roadColor := color.RGBA{R: 96, G: 96, B: 96, A: 255}
	foodColor := color.RGBA{R: 224, G: 224, B: 224, A: 255}
	starterColor := color.RGBA{R: 180, G: 220, B: 180, A: 255}

	for _, road := range layout.Roads {
		vector.FillRect(screen, road.X, road.Y, road.Width, road.Height, roadColor, false)
	}
	drawEntrance(screen, layout)

	for _, region := range layout.StarterRegions {
		vector.FillRect(screen, region.X, region.Y, region.Width, region.Height, starterColor, false)
	}
	main := layout.MainRegion
	vector.FillRect(screen, main.X, main.Y, main.Width, main.Height, foodColor, false)
	drawDiningFurniture(screen, layout)

	// The pickup side faces the dining aisle, across from the checkout corridor.
	station := layout.WaterAndSauceRegion
	centerX := station.X + station.Width/2
	vector.FillRect(screen, station.X, station.Y, station.Width, station.Height, color.RGBA{R: 70, G: 113, B: 140, A: 255}, false)
	portions := strconv.Itoa(snapshot.SaucePortions)
	ebitenutil.DebugPrintAt(screen, portions, int(centerX)-3*len(portions), int(station.Y+station.Height/2)-8)

	waste := layout.WasteRegion
	vector.FillRect(screen, waste.X, waste.Y, waste.Width, waste.Height, color.RGBA{R: 237, G: 225, B: 210, A: 255}, false)
	if len(layout.ExitRoute) > 0 {
		exit := layout.ExitRoute[len(layout.ExitRoute)-1]
		ebitenutil.DebugPrintAt(screen, "Exit >", int(exit.X)-58, int(exit.Y)-8)
	}

	for _, worker := range snapshot.Staff {
		fill := color.RGBA{R: 225, G: 140, B: 45, A: 255}
		x, y := float32(worker.Position.X), float32(worker.Position.Y)
		if worker.Staff.Role == agents.Cashier {
			register := layout.Cashier1Region
			if y < register.Y {
				register = layout.Cashier2Region
			}
			vector.FillRect(screen, register.X, register.Y, register.Width, register.Height, foodColor, false)
			if worker.StudentID == 0 {
				fill = color.RGBA{R: 120, G: 120, B: 120, A: 255}
			}
		}
		vector.FillCircle(screen, x, y, 15, fill, true)
	}
}

func drawEntrance(screen *ebiten.Image, layout engine.LayoutSnapshot) {
	doorColor := color.RGBA{R: 214, G: 172, B: 110, A: 255}
	for _, door := range layout.Doors {
		vector.FillRect(screen, door.X, door.Y, door.Width, door.Height, doorColor, false)
	}

	stairs := layout.StairsRegion
	if stairs.Width > 0 {
		vector.FillRect(screen, stairs.X, stairs.Y, stairs.Width, stairs.Height, color.RGBA{R: 150, G: 150, B: 150, A: 255}, false)
		const steps = 7
		for i := 1; i < steps; i++ {
			y := stairs.Y + float32(i)*stairs.Height/steps
			vector.StrokeLine(screen, stairs.X, y, stairs.X+stairs.Width, y, 2, color.RGBA{R: 110, G: 110, B: 110, A: 255}, false)
		}
		ebitenutil.DebugPrintAt(screen, "Stairs to 2F", int(stairs.X), int(stairs.Y)-20)
	}

	cutlery := layout.CutleryRegion
	if cutlery.Width > 0 {
		vector.FillRect(screen, cutlery.X, cutlery.Y, cutlery.Width, cutlery.Height, color.RGBA{R: 132, G: 104, B: 78, A: 255}, false)

		silver := color.RGBA{R: 225, G: 225, B: 225, A: 255}

		cx, top := cutlery.X+cutlery.Width/2, cutlery.Y+22
		for _, dx := range [...]float32{-10, -7, -4} {
			vector.StrokeLine(screen, cx+dx, top, cx+dx, top+10, 1.5, silver, true)
		}
		vector.StrokeLine(screen, cx-7, top+10, cx-7, top+34, 2, silver, true)
		vector.FillRect(screen, cx+5, top, 4, 16, silver, false)
		vector.StrokeLine(screen, cx+6, top+16, cx+6, top+34, 2, silver, true)
		ebitenutil.DebugPrintAt(screen, "Cutlery", int(cx)-21, int(cutlery.Y)+2)
	}
}

func drawDiningFurniture(screen *ebiten.Image, layout engine.LayoutSnapshot) {
	for _, tabletop := range layout.Tabletops {
		vector.FillRect(screen, tabletop.X, tabletop.Y, tabletop.Width, tabletop.Height, tableColor, false)
	}
	for _, seat := range layout.SeatPositions {
		x, y := float32(seat.X), float32(seat.Y)
		const size = engine.SeatSize
		vector.FillRect(screen, x-size/2, y-size/2, size, size, seatColor, false)
	}
}
