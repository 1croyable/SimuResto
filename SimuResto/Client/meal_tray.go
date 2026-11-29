package client

import (
	"image"
	"image/color"
	"math"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"

	"github.com/hajimehoshi/ebiten/v2"
)

type bowlPixel int

const (
	transparent bowlPixel = iota // Outside the bowl
	rim                          // outline.
	emptyInside
	food
	foodShadow
	foodHighlight // for a heaped serving above the rim.
	sideIngredient
)

// draw the bowl manually
type bowlShape struct {
	pixels [][]bowlPixel

	// The y of the highest row of food in the bowl image
	topFoodPixelY int

	// Pixels on the rim of the bowl
	heapPixels []image.Point
}

var (
	starterBowl = bowlShape{
		pixels: [][]bowlPixel{
			{transparent, rim, rim, transparent},
			{rim, foodHighlight, food, rim},
			{rim, foodShadow, sideIngredient, rim},
			{transparent, rim, rim, transparent},
		},
		topFoodPixelY: 1,
		heapPixels:    []image.Point{{X: 1, Y: 0}},
	}

	mainBowl = bowlShape{
		pixels: [][]bowlPixel{
			{transparent, rim, rim, rim, rim, transparent},
			{rim, foodHighlight, food, sideIngredient, food, rim},
			{rim, sideIngredient, food, foodShadow, food, rim},
			{transparent, rim, rim, rim, rim, transparent},
		},
		topFoodPixelY: 1,
		heapPixels:    []image.Point{{X: 2, Y: 0}, {X: 3, Y: 0}},
	}
)

const (
	heapedBelow      = 0.4
	barelyFilledFrom = 0.75
)

var (
	bowlOutline    = color.NRGBA{R: 0x3a, G: 0x3a, B: 0x50, A: 255}
	emptyBowl      = color.NRGBA{R: 0xe4, G: 0xe4, B: 0xec, A: 255}
	dullFood       = color.NRGBA{R: 0xb0, G: 0xa4, B: 0x8a, A: 255}
	vegetableGreen = color.NRGBA{R: 0x6d, G: 0xb3, B: 0x3f, A: 255}
	carrotOrange   = color.NRGBA{R: 0xe8, G: 0x82, B: 0x3a, A: 255}
	roastBrown     = color.NRGBA{R: 0x9a, G: 0x5a, B: 0x3a, A: 255}
	tomatoRed      = color.NRGBA{R: 0xc8, G: 0x4a, B: 0x3a, A: 255}
	white          = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 255}
)

type fillLevel int

const (
	barelyFilled fillLevel = iota
	filled
	heaped
)

type bowlLook struct {
	course     agents.Course
	vegetarian bool
	colourStep int
	fill       fillLevel
}

var bowlSprites = map[bowlLook]*ebiten.Image{}

// from the tray's top-left corner: two starters side by side, the main below.
var (
	starterSlotsOnTray = []image.Point{{X: 2, Y: 1}, {X: 6, Y: 1}}
	mainSlotOnTray     = image.Point{X: 3, Y: 4}
)

const (
	// From the seat's centre to the tray's centre, towards the table.
	trayDistanceFromSeat = 13

	// From the feet to the tray's centre while carrying it.
	trayHeightInFront = 2
	trayHeightBehind  = 6
	trayHeightAside   = 5
	traySideReach     = 6
)

var seatFacings []agents.Vector

func seatFacingsOf(layout engine.LayoutSnapshot) []agents.Vector {
	if len(seatFacings) != len(layout.SeatPositions) {
		seatFacings = make([]agents.Vector, len(layout.SeatPositions))
		for i, seat := range layout.SeatPositions {
			seatFacings[i] = chairFacing(layout.Tabletops, seat)
		}
	}

	return seatFacings
}

func trayOnTableCentre(layout engine.LayoutSnapshot, student engine.StudentSnapshot) (trayPosition agents.Point, onTable bool) {
	facing, seated := agents.SeatedFacing(student.Status, student.SeatID, seatFacingsOf(layout))

	trayPosition = agents.Point{}
	onTable = false

	if !seated || !student.Meal.HasFood() {
		return trayPosition, onTable
	}

	seat := layout.SeatPositions[student.SeatID-1]
	trayPosition = agents.Point{X: seat.X + facing.X*trayDistanceFromSeat, Y: seat.Y + facing.Y*trayDistanceFromSeat}

	return trayPosition, true
}

func trayInHandCentre(feet agents.Point, facing faceDirection) agents.Point {
	switch facing {
	case faceUp:
		return agents.Point{X: feet.X, Y: feet.Y - trayHeightBehind}
	case faceLeft:
		return agents.Point{X: feet.X - traySideReach, Y: feet.Y - trayHeightAside}
	case faceRight:
		return agents.Point{X: feet.X + traySideReach, Y: feet.Y - trayHeightAside}
	}

	return agents.Point{X: feet.X, Y: feet.Y - trayHeightInFront}
}

func drawTray(screen *ebiten.Image, trayCentre agents.Point, meal agents.Meal) {
	tray := sprites().tray
	// Whole pixels keep the pixel art sharp.
	left := float32(math.Round(trayCentre.X - float64(tray.Bounds().Dx())/2))
	top := float32(math.Round(trayCentre.Y - float64(tray.Bounds().Dy())/2))
	drawSprite(screen, tray, left, top)

	for i, starter := range meal.Starters {
		if i >= len(starterSlotsOnTray) {
			break
		}
		slot := starterSlotsOnTray[i]
		drawSprite(screen, bowlSprite(starter), left+float32(slot.X), top+float32(slot.Y))
	}
	if meal.Main != nil {
		drawSprite(screen, bowlSprite(*meal.Main), left+float32(mainSlotOnTray.X), top+float32(mainSlotOnTray.Y))
	}
}

func bowlSprite(dish agents.Dish) *ebiten.Image {
	look := bowlLookOf(dish)
	if sprite, drawn := bowlSprites[look]; drawn {
		return sprite
	}
	sprite := ebiten.NewImageFromImage(paintBowl(look))
	bowlSprites[look] = sprite
	return sprite
}

func bowlLookOf(dish agents.Dish) bowlLook {
	fill := filled

	switch {
	case dish.SatietyScore < heapedBelow:
		fill = heaped
	case dish.SatietyScore >= barelyFilledFrom:
		fill = barelyFilled
	}

	scoreOnStepScale := dish.ColorScore * 10
	nearestColourStep := int(math.Round(scoreOnStepScale))

	return bowlLook{
		course:     dish.Course,
		vegetarian: dish.Vegetarian,
		colourStep: nearestColourStep,
		fill:       fill,
	}
}

func paintBowl(look bowlLook) *image.NRGBA {
	shape := starterBowl

	if look.course == agents.Main {
		shape = mainBowl
	}

	// Copy the rows so changing the fill below leaves the shared shape alone.
	pixels := make([][]bowlPixel, len(shape.pixels))
	for y, row := range shape.pixels {
		pixels[y] = append([]bowlPixel(nil), row...)
	}

	switch look.fill {
	case barelyFilled:
		emptyRow := pixels[shape.topFoodPixelY]
		for x := 1; x < len(emptyRow)-1; x++ {
			emptyRow[x] = emptyInside
		}
	case heaped:
		for _, pile := range shape.heapPixels {
			pixels[pile.Y][pile.X] = foodHighlight
		}
	}

	colours := bowlPixelColour(look)

	img := image.NewNRGBA(image.Rect(0, 0, len(pixels[0]), len(pixels)))

	for y, row := range pixels {
		for x, pixel := range row {
			if pixel != transparent {
				img.SetNRGBA(x, y, colours[pixel])
			}
		}
	}

	return img
}

func bowlPixelColour(look bowlLook) map[bowlPixel]color.NRGBA {
	foodColour, ingredient := vegetableGreen, carrotOrange

	if !look.vegetarian {
		foodColour, ingredient = roastBrown, tomatoRed
	}

	vividness := float64(look.colourStep) / 10
	foodColour = mixColours(dullFood, foodColour, vividness)
	ingredient = mixColours(dullFood, ingredient, vividness)

	return map[bowlPixel]color.NRGBA{
		rim:            bowlOutline,
		emptyInside:    emptyBowl,
		food:           foodColour,
		foodShadow:     mixColours(foodColour, bowlOutline, 0.35),
		foodHighlight:  mixColours(foodColour, white, 0.35),
		sideIngredient: ingredient,
	}
}

func mixColours(from, to color.NRGBA, share float64) color.NRGBA {
	mix := func(a uint8, b uint8) uint8 {
		return uint8(math.Round(float64(a) + (float64(b)-float64(a))*share))
	}

	return color.NRGBA{R: mix(from.R, to.R), G: mix(from.G, to.G), B: mix(from.B, to.B), A: 255}
}
