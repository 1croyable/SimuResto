package client

import (
	"image"
	"image/color"
	"math"
	"sync"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"
	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const tile = environment.Tile

var (
	counterWhite = color.RGBA{R: 242, G: 242, B: 240, A: 255}
	counterEdge  = color.RGBA{R: 178, G: 182, B: 188, A: 255}
	counterFront = color.RGBA{R: 214, G: 216, B: 220, A: 255}

	steel     = color.RGBA{R: 168, G: 175, B: 184, A: 255}
	steelDark = color.RGBA{R: 120, G: 128, B: 138, A: 255}

	glass     = color.NRGBA{R: 170, G: 215, B: 240, A: 90}
	glassEdge = color.NRGBA{R: 120, G: 170, B: 200, A: 220}

	tableSilver = color.RGBA{R: 220, G: 224, B: 229, A: 255}
	tableEdge   = color.RGBA{R: 150, G: 158, B: 168, A: 255}
	tableShine  = color.RGBA{R: 246, G: 248, B: 250, A: 255}

	chairBlack = color.RGBA{R: 30, G: 30, B: 34, A: 255}
	chairBack  = color.RGBA{R: 12, G: 12, B: 14, A: 255}
	chairShine = color.RGBA{R: 62, G: 62, B: 70, A: 255}

	wallDark = color.RGBA{R: 86, G: 58, B: 38, A: 255}

	doorWood = color.RGBA{R: 150, G: 100, B: 60, A: 255}

	streetLine = color.RGBA{R: 235, G: 235, B: 225, A: 255}

	curbColor = color.RGBA{R: 190, G: 190, B: 185, A: 255}

	grassBase  = color.RGBA{R: 96, G: 160, B: 78, A: 255}
	grassDark  = color.RGBA{R: 78, G: 138, B: 64, A: 255}
	grassLight = color.RGBA{R: 122, G: 182, B: 96, A: 255}

	binColor = color.RGBA{R: 92, G: 98, B: 106, A: 255}
	binLid   = color.RGBA{R: 128, G: 136, B: 146, A: 255}

	sauceStationColor = color.RGBA{R: 70, G: 113, B: 140, A: 255}
	waterStationColor = color.RGBA{R: 120, G: 190, B: 230, A: 255}

	kitchenWall      = color.RGBA{R: 196, G: 202, B: 210, A: 255}
	kitchenWallShine = color.RGBA{R: 224, G: 228, B: 234, A: 255}
	kitchenRoof      = color.RGBA{R: 88, G: 94, B: 104, A: 255}
	kitchenRoofSeam  = color.RGBA{R: 74, G: 80, B: 90, A: 255}
	kitchenRoofLip   = color.RGBA{R: 128, G: 134, B: 144, A: 255}
	fanBlade         = color.RGBA{R: 52, G: 56, B: 64, A: 255}
)

var (
	backgroundOnce         sync.Once
	emptyFruitBackground   *ebiten.Image
	stockedFruitBackground *ebiten.Image
)

func drawBackground(screen *ebiten.Image, layout engine.LayoutSnapshot, fruitOnDisplay bool) {
	backgroundOnce.Do(func() {
		emptyFruitBackground = buildStaticBackground(layout)
		stockedFruitBackground = ebiten.NewImage(environment.Width, environment.Height)
		stockedFruitBackground.DrawImage(emptyFruitBackground, nil)

		drawFruitBasket(emptyFruitBackground, layout.FruitRegion, false)
		drawFruitBasket(stockedFruitBackground, layout.FruitRegion, true)
	})
	background := emptyFruitBackground
	if fruitOnDisplay {
		background = stockedFruitBackground
	}
	screen.DrawImage(background, nil)
}

func buildStaticBackground(layout engine.LayoutSnapshot) *ebiten.Image {
	img := ebiten.NewImage(environment.Width, environment.Height)
	hall, inside := hallRegion(layout), insideRegion(layout)

	drawGrass(img)
	drawStreet(img, layout)
	drawFloors(img, layout, hall, inside)
	drawWalls(img, layout, hall, inside)
	drawKitchen(img, layout.KitchenRegion, layout.KitchenDoors)
	drawPlants(img, hall, inside, layout.KitchenRegion)
	drawStairs(img, layout.StairsRegion)

	drawCutlery(img, layout.CutleryRegion)

	for _, region := range layout.StarterRegions {
		drawServingCounter(img, region, 1)
	}
	drawServingCounter(img, layout.MainRegion, 2)
	drawFruitCounterExtension(img, layout.FruitRegion)

	drawFridge(img, layout.FridgeRegion)
	drawCashDesk(img, layout.Cashier1Region, false)
	drawCashDesk(img, layout.Cashier2Region, true)
	drawTrayReturn(img, layout.WasteRegion)
	for _, station := range layout.Stations {
		drawStation(img, station)
	}
	drawDiningFurniture(img, layout)
	drawExitSign(img, layout.ExitRoute)

	return img
}

// hallRegion is the space between door1 and door2
func hallRegion(layout engine.LayoutSnapshot) environment.Region {
	return layout.Roads[2]
}

func insideRegion(layout engine.LayoutSnapshot) environment.Region {
	street, hall, waste := layout.Roads[0], layout.Roads[2], layout.WasteRegion
	x, y := hall.X+hall.Width+tile, street.Y+street.Height
	return environment.Region{X: x, Y: y, Width: environment.Width - x, Height: waste.Y + waste.Height - y}
}

func tileFill(dst, src *ebiten.Image, x, y, w, h float32) {
	if w <= 0 || h <= 0 {
		return
	}
	origin := src.Bounds().Min // src may itself be a sub-image.
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	x0, y0, x1, y1 := int(x), int(y), int(x+w), int(y+h)
	for ty := (y0 / sh) * sh; ty < y1; ty += sh {
		for tx := (x0 / sw) * sw; tx < x1; tx += sw {
			clip := image.Rect(max(tx, x0), max(ty, y0), min(tx+sw, x1), min(ty+sh, y1))
			if clip.Empty() {
				continue
			}
			part := subImage(src, origin.X+clip.Min.X-tx, origin.Y+clip.Min.Y-ty, clip.Dx(), clip.Dy())
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(clip.Min.X), float64(clip.Min.Y))
			dst.DrawImage(part, op)
		}
	}
}

func drawSprite(img, sprite *ebiten.Image, x, y float32) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	img.DrawImage(sprite, op)
}

func drawGrass(img *ebiten.Image) {
	img.Fill(grassBase)
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	// A fixed hash keeps the tufts in place between runs.
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x += 2 {
			n := (x*73856093 ^ y*19349663) & 0xff
			switch {
			case n < 22:
				vector.FillRect(img, float32(x), float32(y), 1, 2, grassDark, false)
			case n > 240:
				vector.FillRect(img, float32(x), float32(y), 1, 1, grassLight, false)
			}
		}
	}
}

func drawStreet(img *ebiten.Image, layout engine.LayoutSnapshot) {
	s := sprites()
	width := float32(environment.Width)
	sidewalk := layout.Roads[0]
	tileFill(img, s.floorAsphalt, 0, 0, width, sidewalk.Y)
	for x := float32(0); x < width; x += 2 * tile {
		vector.FillRect(img, x+4, sidewalk.Y/2-1, tile, 2, streetLine, false)
	}
	vector.FillRect(img, 0, sidewalk.Y-3, width, 3, curbColor, false)
	tileFill(img, s.floorSidewalk, sidewalk.X, sidewalk.Y, sidewalk.Width, sidewalk.Height)
}

func drawFloors(img *ebiten.Image, layout engine.LayoutSnapshot, hall, inside environment.Region) {
	floor := sprites().floorYellow
	tileFill(img, floor, hall.X, hall.Y, hall.Width, hall.Height)
	tileFill(img, floor, hall.X+hall.Width, hall.Y, tile, hall.Height) // Under the dividing wall and door2.
	tileFill(img, floor, inside.X, inside.Y, inside.Width, inside.Height)

	kitchen, back := layout.KitchenRegion, inside.Y+inside.Height
	tileFill(img, floor, kitchen.X, back, kitchen.Width, kitchen.Y-back)
	for _, door := range layout.Doors {
		tileFill(img, floor, door.X, door.Y, door.Width, door.Height)
	}
}

func drawWalls(img *ebiten.Image, layout engine.LayoutSnapshot, hall, inside environment.Region) {
	s := sprites()
	door1, door2 := layout.Doors[0], layout.Doors[1]
	wallTop := hall.Y - tile

	// One-tile walls use the plank row of the wall texture, without its top edge.
	planks := subImage(s.wallWood, 0, tile, s.wallWood.Bounds().Dx(), tile)
	band := func(x, y, w, h float32) {
		tileFill(img, planks, x, y, w, h)
		vector.StrokeRect(img, x, y, w, h, 1, wallDark, false)
	}
	// Hall
	band(hall.X-tile, wallTop, door1.X-(hall.X-tile), tile)
	band(door1.X+door1.Width, wallTop, hall.X+hall.Width+tile-(door1.X+door1.Width), tile)
	band(hall.X-tile, wallTop, tile, hall.Height+2*tile)
	band(hall.X-tile, hall.Y+hall.Height, hall.Width+2*tile, tile)
	divider := hall.X + hall.Width
	band(divider, inside.Y+2*tile, 2*tile, door2.Y-(inside.Y+2*tile))
	band(divider, door2.Y+door2.Height, 2*tile, hall.Y+hall.Height-(door2.Y+door2.Height))

	// a two-tile wall with windows along the street, and the back wall.
	front := environment.Region{X: inside.X - tile, Y: inside.Y, Width: inside.Width + tile, Height: 2 * tile}
	tileFill(img, s.wallWood, front.X, front.Y, front.Width, front.Height)
	vector.StrokeRect(img, front.X, front.Y, front.Width, front.Height, 1, wallDark, false)
	for x := front.X + 3*tile; x+2*tile < front.X+front.Width; x += 4 * tile {
		vector.FillRect(img, x, front.Y+4, 2*tile, 14, glass, false)
		vector.StrokeRect(img, x, front.Y+4, 2*tile, 14, 1, wallDark, false)
		vector.StrokeLine(img, x+tile, front.Y+4, x+tile, front.Y+18, 1, wallDark, false)
	}

	back := inside.Y + inside.Height
	kitchenRight := layout.KitchenRegion.X + layout.KitchenRegion.Width

	band(kitchenRight, back, environment.Width-kitchenRight, tile)

	for _, wall := range layout.Walls {
		band(wall.X, wall.Y, wall.Width, wall.Height)
	}
}

func drawPlants(img *ebiten.Image, hall, inside, kitchen environment.Region) {
	s := sprites()

	for y := hall.Y; y+2*tile <= hall.Y+hall.Height; y += 6 * tile {
		drawSprite(img, s.bush, 0, y)
	}

	for x := kitchen.X + kitchen.Width + tile; x+2*tile <= inside.X+inside.Width; x += 8 * tile {
		drawSprite(img, s.bush, x, inside.Y+inside.Height+3*tile)
		drawSprite(img, s.plant, x+5*tile, inside.Y+inside.Height+4*tile)
	}
}

func drawKitchen(img *ebiten.Image, kitchen environment.Region, doors []environment.Region) {
	s := sprites()

	front := environment.Region{X: kitchen.X, Y: kitchen.Y, Width: kitchen.Width, Height: 2 * tile}

	vector.FillRect(img, front.X, front.Y, front.Width, front.Height, kitchenWall, false)
	vector.FillRect(img, front.X, front.Y, front.Width, 2, kitchenWallShine, false)
	vector.FillRect(img, front.X, front.Y+front.Height/2, front.Width, 1, kitchenWallShine, false)

	for x := front.X + tile; x < front.X+front.Width; x += tile {
		vector.StrokeLine(img, x, front.Y, x, front.Y+front.Height, 1, steel, false)
	}

	vector.FillRect(img, front.X, front.Y+front.Height-3, front.Width, 3, steelDark, false)
	vector.StrokeRect(img, front.X, front.Y, front.Width, front.Height, 1, steelDark, false)

	for _, door := range doors {
		drawSprite(img, s.kitchenDoor, door.X, door.Y)
	}

	roof := environment.Region{X: kitchen.X, Y: front.Y + front.Height, Width: kitchen.Width, Height: kitchen.Height - front.Height}
	vector.FillRect(img, roof.X, roof.Y, roof.Width, roof.Height, kitchenRoof, false)
	for x := roof.X + 2*tile; x < roof.X+roof.Width; x += 2 * tile {
		vector.StrokeLine(img, x, roof.Y, x, roof.Y+roof.Height, 1, kitchenRoofSeam, false)
	}
	vector.FillRect(img, roof.X, roof.Y, roof.Width, 3, kitchenRoofLip, false)

	for _, door := range doors {
		drawExtractorFan(img, door.X+door.Width/2, roof.Y+tile+tile/2)
	}
	ebitenutil.DebugPrintAt(img, "Kitchen", int(roof.X)+8, int(roof.Y)+tile)
}

func drawExtractorFan(img *ebiten.Image, cx, cy float32) {
	const half = tile - 2
	vector.FillRect(img, cx-half, cy-half, 2*half, 2*half, steel, false)
	vector.StrokeRect(img, cx-half, cy-half, 2*half, 2*half, 1, steelDark, false)
	vector.FillCircle(img, cx, cy, half-3, steelDark, false)
	for i := range 4 {
		angle := float64(i)*math.Pi/2 + math.Pi/8
		dx, dy := float32(math.Cos(angle))*(half-4), float32(math.Sin(angle))*(half-4)
		vector.StrokeLine(img, cx, cy, cx+dx, cy+dy, 3, fanBlade, false)
	}
	vector.FillCircle(img, cx, cy, 2, steel, false)
}

func drawStairs(img *ebiten.Image, region environment.Region) {
	stairs := sprites().stairs
	drawSprite(img, stairs, region.X+(region.Width-float32(stairs.Bounds().Dx()))/2, region.Y)
	ebitenutil.DebugPrintAt(img, "Stairs to 2F", int(region.X)+12, int(region.Y)-18)
}

func drawServingCounter(img *ebiten.Image, region environment.Region, rows int) {
	drawCounterBase(img, region)
	// Steel pans set into the counter, one every two tiles, under a glass cover.
	for row := range rows {
		for column := range int(region.Width / (2 * tile)) {
			pan := servingPanRegion(region, column, row)
			vector.FillRect(img, pan.X, pan.Y, pan.Width, pan.Height, steel, false)
			vector.FillRect(img, pan.X+2, pan.Y+2, pan.Width-4, pan.Height-4, steelDark, false)
		}
	}
	// Glass cover over the pans, open towards the kitchen side.
	cover := float32(rows)*(tile+4) + 4
	vector.FillRect(img, region.X+3, region.Y+2, region.Width-6, cover, glass, false)
	vector.StrokeRect(img, region.X+3, region.Y+2, region.Width-6, cover, 1, glassEdge, false)
	vector.StrokeLine(img, region.X+5, region.Y+4, region.X+region.Width-5, region.Y+4, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 160}, false)
}

func servingPanRegion(counter environment.Region, column, row int) environment.Region {
	return environment.Region{
		X:     counter.X + 3 + float32(column)*2*tile,
		Y:     counter.Y + 6 + float32(row)*(tile+4),
		Width: 2*tile - 6, Height: tile - 2,
	}
}

func drawCounterBase(img *ebiten.Image, region environment.Region) {
	vector.FillRect(img, region.X, region.Y, region.Width, region.Height, counterWhite, false)
	vector.FillRect(img, region.X, region.Y+region.Height-4, region.Width, 4, counterFront, false)
	vector.StrokeRect(img, region.X, region.Y, region.Width, region.Height, 1, counterEdge, false)
}

func drawCashDesk(img *ebiten.Image, region environment.Region, setInWall bool) {
	desk := environment.Region{X: region.X, Y: region.Y, Width: region.Width - tile, Height: 2 * tile}

	breadX, breadY := desk.X+desk.Width-2*tile-8, desk.Y+tile/2-2

	if setInWall {
		// one wall tile, the chair, then the two-tile desk; the table fills the rest.
		desk = environment.Region{X: region.X + region.Width - 4*tile, Y: region.Y + tile, Width: 2 * tile, Height: 2 * tile}
		table := environment.Region{X: region.X, Y: region.Y + 2*tile, Width: desk.X - region.X, Height: tile}
		drawCounterBase(img, table)
		drawCounterBase(img, desk)
		vector.FillRect(img, desk.X-2, table.Y+1, 4, table.Height-5, counterWhite, false)
		breadX, breadY = table.X+table.Width-tile, table.Y
	} else {
		drawCounterBase(img, desk)
	}

	registerX := desk.X + desk.Width - 12
	chairY := desk.Y + tile + 2
	if setInWall {
		chairY = desk.Y + tile/2 + 4
	}

	drawChair(img, agents.Point{X: float64(desk.X + desk.Width + tile/2), Y: float64(chairY)}, agents.Vector{X: -1})
	drawCashRegister(img, registerX, desk.Y+desk.Height/2-1)
	drawSprite(img, sprites().bread, breadX, breadY)
}

func drawFruitCounterExtension(img *ebiten.Image, region environment.Region) {
	drawCounterBase(img, region)

	// Join the short fruit table to the main counter along their shared edge.
	edge := region.X + region.Width
	vector.FillRect(img, edge-1, region.Y+1, 2, region.Height-5, counterWhite, false)
	vector.FillRect(img, edge-1, region.Y+region.Height-4, 2, 3, counterFront, false)
}

func drawFruitBasket(img *ebiten.Image, region environment.Region, stocked bool) {
	var options ebiten.DrawImageOptions
	options.GeoM.Scale(30.0/tile, 2)
	options.GeoM.Translate(float64(region.X+1), float64(region.Y+1))
	img.DrawImage(sprites().fruitBasket, &options)

	if stocked {
		fruit := subImage(sprites().fruit, 2*tile, 0, tile, tile)
		options.GeoM.Translate(0, -8)
		img.DrawImage(fruit, &options)
	}
}

func drawCashRegister(img *ebiten.Image, cx, cy float32) {
	body := color.RGBA{R: 64, G: 68, B: 78, A: 255}
	keys := color.RGBA{R: 150, G: 156, B: 166, A: 255}
	display := color.RGBA{R: 120, G: 210, B: 160, A: 255}
	x, y := cx-8, cy-9
	vector.FillRect(img, x, y, 16, 18, body, false)
	vector.StrokeRect(img, x, y, 16, 18, 1, color.RGBA{R: 30, G: 32, B: 38, A: 255}, false)
	vector.FillRect(img, x+10, y+3, 4, 12, display, false)

	for i := range 2 {
		for j := range 4 {
			vector.FillRect(img, x+2+float32(i)*4, y+3+float32(j)*3, 2, 2, keys, false)
		}
	}
}

func drawFridge(img *ebiten.Image, region environment.Region) {
	if region.Width == 0 {
		return
	}
	drawSprite(img, sprites().fridge, region.X, region.Y)
}

func drawCutlery(img *ebiten.Image, region environment.Region) {
	if region.Width == 0 {
		return
	}
	drawCounterBase(img, region)
	silver := color.RGBA{R: 150, G: 155, B: 162, A: 255}

	// Two cutlery trays and a stack of food trays.
	for i, y := range []float32{region.Y + 8, region.Y + 40} {
		vector.FillRect(img, region.X+6, y, region.Width-12, 24, steel, false)
		for dx := float32(10); dx < region.Width-12; dx += 6 {
			vector.StrokeLine(img, region.X+dx, y+4, region.X+dx, y+20, 1.5, silver, false)
			if i == 1 {
				vector.FillCircle(img, region.X+dx, y+6, 1.5, silver, false)
			}
		}
	}
	for i := range 4 {
		vector.FillRect(img, region.X+8, region.Y+72+float32(i)*4, region.Width-16, 3, color.RGBA{R: 196, G: 160, B: 120, A: 255}, false)
	}
	ebitenutil.DebugPrintAt(img, "Cutlery", int(region.X)-2, int(region.Y)-16)
}

func drawTrayReturn(img *ebiten.Image, region environment.Region) {
	drawCounterBase(img, region)
	silver := color.RGBA{R: 150, G: 155, B: 162, A: 255}

	// racks on the left, like the cutlery rack at the entrance (nobody walks there)
	for _, y := range []float32{region.Y + 8, region.Y + 34} {
		vector.FillRect(img, region.X+6, y, 96, 22, steel, false)
		for dx := float32(10); dx < 96; dx += 6 {
			vector.StrokeLine(img, region.X+dx, y+4, region.X+dx, y+18, 1.5, silver, false)
		}
	}

	// four bins in front of the belt
	for i := float32(0); i < 4; i++ {
		x := region.X + 140 + i*30
		vector.FillRect(img, x, region.Y+10, tile, 26, binColor, false)
		vector.FillRect(img, x-1, region.Y+8, tile+2, 4, binLid, false)
	}
	ebitenutil.DebugPrintAt(img, "Tray return", int(region.X)-2, int(region.Y)-16)
}

func drawStation(img *ebiten.Image, station engine.StationLayout) {
	region := station.Region
	fill := sauceStationColor
	if station.Kind == agents.Water {
		fill = waterStationColor
	}
	vector.FillRect(img, region.X, region.Y, region.Width, region.Height, fill, false)
	vector.StrokeRect(img, region.X, region.Y, region.Width, region.Height, 1, steelDark, false)
}

func drawDiningFurniture(img *ebiten.Image, layout engine.LayoutSnapshot) {
	for _, seat := range layout.SeatPositions {
		drawChair(img, seat, chairFacing(layout.Tabletops, seat))
	}
	for _, top := range layout.Tabletops {
		if top.Y < layout.Roads[0].Y+layout.Roads[0].Height+tile {
			// The window table is a bar along the front wall.
			vector.FillRect(img, top.X, top.Y+top.Height-8, top.Width, 8, tableSilver, false)
			vector.StrokeRect(img, top.X, top.Y+top.Height-8, top.Width, 8, 1, tableEdge, false)
			continue
		}
		vector.FillRect(img, top.X, top.Y, top.Width, top.Height, tableSilver, false)
		vector.FillRect(img, top.X+1, top.Y+1, top.Width-2, 2, tableShine, false)
		vector.StrokeRect(img, top.X, top.Y, top.Width, top.Height, 1, tableEdge, false)
	}
}

func chairFacing(tops []environment.Region, seat agents.Point) agents.Vector {
	best, facing := math.Inf(1), agents.Vector{Y: -1}
	for _, top := range tops {
		cx := math.Max(float64(top.X), math.Min(seat.X, float64(top.X+top.Width)))
		cy := math.Max(float64(top.Y), math.Min(seat.Y, float64(top.Y+top.Height)))
		dx, dy := cx-seat.X, cy-seat.Y
		if d := math.Hypot(dx, dy); d < best {
			best = d
			if math.Abs(dx) > math.Abs(dy) {
				facing = agents.Vector{X: math.Copysign(1, dx)}
			} else {
				facing = agents.Vector{Y: math.Copysign(1, dy)}
			}
		}
	}
	return facing
}

func drawChair(img *ebiten.Image, seat agents.Point, facing agents.Vector) {
	const size = 12
	x, y := float32(seat.X)-size/2, float32(seat.Y)-size/2
	vector.FillRect(img, x, y, size, size, chairBlack, false)
	vector.FillRect(img, x+1, y+1, size-2, 1, chairShine, false)

	switch {
	case facing.X > 0:
		vector.FillRect(img, x-1, y-1, 3, size+2, chairBack, false)
	case facing.X < 0:
		vector.FillRect(img, x+size-2, y-1, 3, size+2, chairBack, false)
	case facing.Y > 0:
		vector.FillRect(img, x-1, y-1, size+2, 3, chairBack, false)
	default:
		vector.FillRect(img, x-1, y+size-2, size+2, 3, chairBack, false)
	}
}

func drawExitSign(img *ebiten.Image, exitRoute []agents.Point) {
	if len(exitRoute) == 0 {
		return
	}
	exit := exitRoute[len(exitRoute)-1]
	ebitenutil.DebugPrintAt(img, "Exit >", int(exit.X)-50, int(exit.Y)-8)
}
