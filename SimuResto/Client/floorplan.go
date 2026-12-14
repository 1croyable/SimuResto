package client

import (
	"image"
	"math"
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
	layout := snapshot.Layout
	drawBackground(screen, layout, snapshot.FruitOnDisplay)
	drawDoors(screen, layout, snapshot.OperatingPhase == environment.OperatingOpen)
	drawStarterBaskets(screen, layout.StarterRegions, snapshot.Stock)

	for i, station := range layout.Stations {
		if station.Limited {
			drawStationPortions(screen, station.Region, snapshot.Stations[i].Portions)
		}
	}
	drawWorkers(screen, snapshot.Staff)
}

func drawStarterBaskets(screen *ebiten.Image, regions [2]environment.Region, stock []engine.StockSnapshot) {
	for i, region := range regions {
		drawCounterStarterBaskets(screen, i, region, stock)
	}
}

func drawCounterStarterBaskets(screen *ebiten.Image, counterIndex int, region environment.Region, stock []engine.StockSnapshot) {
	var displayed [environment.StarterBasketCount]bool
	for _, item := range stock {
		dish := item.Dish
		if dish.Course != agents.Starter || dish.StarterCounter != counterIndex+1 {
			continue
		}

		basket := dish.StarterBasket - 1
		if basket < 0 || basket >= len(displayed) || displayed[basket] {
			continue
		}

		displayed[basket] = true

		if dish.Portions > 0 {
			pan := servingPanRegion(region, basket, 0)
			drawSprite(screen, starterBasketFood(dish, int(pan.Width)-4, int(pan.Height)-4), pan.X+2, pan.Y+2)
		}
	}
}

var starterBasketSprites = map[bowlLook]*ebiten.Image{}

func starterBasketFood(dish agents.Dish, width, height int) *ebiten.Image {
	look := bowlLookOf(dish)
	if sprite := starterBasketSprites[look]; sprite != nil {
		return sprite
	}

	palette := bowlPixelColour(look)

	for pixel, colour := range palette {
		palette[pixel] = mixColours(colour, glass, float64(glass.A)/255)
	}

	pixels := [...]bowlPixel{food, food, foodHighlight, food, foodShadow, sideIngredient, food}

	img := image.NewNRGBA(image.Rect(0, 0, width, height))

	for y := range height {
		for x := range width {
			if (y == 0 || y == height-1) && (x < 2 || x >= width-2) {
				continue
			}
			pixel := pixels[(x+3*y+(x/3)*(y/2))%len(pixels)]
			img.SetNRGBA(x, y, palette[pixel])
		}
	}

	sprite := ebiten.NewImageFromImage(img)
	starterBasketSprites[look] = sprite

	return sprite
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

func drawStationPortions(screen *ebiten.Image, station environment.Region, portions int) {
	text := strconv.Itoa(portions)
	ebitenutil.DebugPrintAt(screen, text, int(station.X+station.Width/2)-3*len(text), int(station.Y+station.Height/2)-8)
}

var cookMotion = struct {
	last   agents.Point
	facing faceDirection
}{facing: faceUp}

func drawWorkers(screen *ebiten.Image, staff []engine.WorkerSnapshot) {
	for _, worker := range staff {
		if worker.Staff.Role != agents.Cashier {
			dx, dy := worker.Position.X-cookMotion.last.X, worker.Position.Y-cookMotion.last.Y
			if math.Hypot(dx, dy) > 0.05 && cookMotion.last != (agents.Point{}) {
				cookMotion.facing = directionOf(dx, dy)
			}
			cookMotion.last = worker.Position
			drawStaff(screen, 0, cookMotion.facing, worker.Position)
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
