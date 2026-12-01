package engine

import (
	"slices"

	agents "simuresto/SimuResto/Agents"
	environment "simuresto/SimuResto/Environment"
)

const (
	tile       = environment.Tile
	tableWidth = 2 * tile
	SeatSize   = 8
	seatOffset = tableWidth/2 + tile/2
	rowStride  = 5 * tile

	longTablesBottom = 28 * tile // The long tables stop above the strip along the serving line wall.
)

type DiningSeat struct {
	Position  agents.Point
	Table     int
	Neighbors []int // Neighbors contains eat indexes. At a table already in use, seat selection prefers seats whose neighbors are all free.
	Node      int
	Access    agents.Point // Access is the turning point between the aisle node and the seat, set by connectSeat.
}

type DiningLayout struct {
	Tabletops []environment.Region
	Seats     []DiningSeat

	tableCount int
	obstacles  []environment.Region
	nodes      []agents.Point
	edges      [][]int
	waiting    []int

	CheckoutNodes [2]int
	TrayReturn    int

	// Indexed like Environment.Stations: where a student joins the station's queue, and where they leave it.
	StationEntrances []int
	StationExits     []int

	CookEntrance int // Dining node at the end of Environment.CookToDiningRoute.
}

func newDiningLayout(world *environment.Environment) DiningLayout {
	var layout DiningLayout
	const aisleX, diningTop = environment.MapX + 47*tile + tile/2, 13 * tile
	window := environment.Region{X: environment.MapX + 11*tile, Y: 8 * tile, Width: 60 * tile, Height: 3 * tile}
	left := environment.Region{X: environment.MapX + 9*tile, Y: diningTop, Width: 36 * tile, Height: 20 * tile}
	right := environment.Region{X: environment.MapX + 50*tile, Y: diningTop, Width: 24 * tile, Height: 20 * tile}

	rowY := func(row int) float32 { return diningTop + 2*tile + float32(row)*rowStride }

	type seatEntry struct {
		index     int
		direction agents.Vector
	}

	var entries []seatEntry

	addTable := func(bounds environment.Region, parts ...environment.Region) int {
		layout.obstacles = append(layout.obstacles, bounds)
		if len(parts) == 0 {
			parts = []environment.Region{bounds}
		}
		layout.Tabletops = append(layout.Tabletops, parts...)
		table := layout.tableCount
		layout.tableCount++
		return table
	}

	addSeat := func(table int, x, y, dx, dy float64) int {
		index := len(layout.Seats)
		entries = append(entries, seatEntry{index, agents.Vector{X: dx, Y: dy}})
		layout.Seats = append(layout.Seats, DiningSeat{Table: table, Position: agents.Point{X: x, Y: y}})
		return index
	}

	joinSeats := func(first, second int) {
		layout.Seats[first].Neighbors = append(layout.Seats[first].Neighbors, second)
		layout.Seats[second].Neighbors = append(layout.Seats[second].Neighbors, first)
	}

	table := addTable(environment.Region{X: window.X, Y: window.Y, Width: window.Width, Height: 2 * tile})

	const windowSeats = 30

	for i := range windowSeats {
		x := float64(window.X + tile + float32(i)*2*tile)
		index := addSeat(table, x, float64(window.Y+2*tile+tile/2), 0, 1)
		if i > 0 {
			joinSeats(index-1, index)
		}
	}

	const rows, rightColumns = 4, 4
	leftCounts := [...]int{7, 7, 7, 7, 6}
	leftStride := left.Width / float32(len(leftCounts)+1)
	firstX := left.X + leftStride/2
	// The square tables have a seat on each side, with adjacent seats around their perimeter.
	for row := range rows {
		y := rowY(row)
		table := addTable(environment.Region{
			X: firstX - tableWidth/2, Y: y - tableWidth/2, Width: tableWidth, Height: tableWidth,
		})
		x, cy := float64(firstX), float64(y)
		indices := [4]int{
			addSeat(table, x-seatOffset, cy, -1, 0),
			addSeat(table, x, cy-seatOffset, 0, -1),
			addSeat(table, x+seatOffset, cy, 1, 0),
			addSeat(table, x, cy+seatOffset, 0, 1),
		}
		for i, index := range indices {
			joinSeats(index, indices[(i+1)%len(indices)])
		}
	}

	longHeight := longTablesBottom - left.Y
	for col, count := range leftCounts {
		x := firstX + float32(col+1)*leftStride
		table := addTable(environment.Region{X: x - tableWidth/2, Y: left.Y, Width: tableWidth, Height: longHeight})
		for _, side := range [...]float64{-1, 1} {
			first := left.Y + (longHeight-float32(count)*2*tile)/2 + tile/2
			for row := range count {
				y := float64(first + float32(row)*2*tile)
				index := addSeat(table, float64(x)+side*seatOffset, y, side, 0)
				if row > 0 {
					joinSeats(index-1, index)
				}
			}
		}
	}

	rightStride := right.Width / rightColumns
	for row := range rows {
		y := rowY(row)
		for col := range rightColumns {
			x := right.X + (float32(col)+0.5)*rightStride
			bounds := environment.Region{
				X: x - tableWidth, Y: y - tableWidth/2, Width: 2 * tableWidth, Height: tableWidth,
			}
			first := environment.Region{X: bounds.X, Y: bounds.Y, Width: tableWidth, Height: tableWidth}
			second := first
			second.X += tableWidth
			table := addTable(bounds, first, second)
			for _, side := range [...]float64{-1, 1} {
				seatY := float64(y) + side*seatOffset
				left := addSeat(table, float64(x)-tableWidth/2, seatY, 0, side)
				right := addSeat(table, float64(x)+tableWidth/2, seatY, 0, side)
				joinSeats(left, right)
			}
		}
	}

	for _, station := range world.Stations {
		layout.obstacles = append(layout.obstacles, station.Region)
	}
	layout.obstacles = append(layout.obstacles, world.Cashier2Region, world.CashierRegion)
	layout.obstacles = append(layout.obstacles, world.Walls...)

	xs := make([]float64, 0, len(leftCounts)+rightColumns+3)
	for i := range len(leftCounts) + 1 {
		xs = append(xs, float64(left.X+float32(i)*leftStride))
	}

	xs = append(xs, aisleX)
	leftColumns := len(xs)
	for i := range rightColumns + 1 {
		xs = append(xs, float64(right.X+float32(i)*rightStride))
	}

	top := float64(window.Y + window.Height + tile/2)
	bottom := float64(right.Y + right.Height - tile/2)

	ys := []float64{top}
	for i := 1; i < rows; i++ {
		ys = append(ys, float64(rowY(i)-rowStride/2))
	}

	// An aisle runs through the head of each station's queue, and another one tile above to leave.
	leftYs := append(slices.Clone(ys), bottom)
	for i := range world.Stations {
		head := world.Stations[i].Head()
		leftYs = append(leftYs, head.Y-tile, head.Y)
	}
	slices.Sort(leftYs)
	leftYs = slices.Compact(leftYs)

	grid := make(map[agents.Point]int)

	layout.addAisles(grid, xs[:leftColumns], leftYs)
	layout.addAisles(grid, xs[leftColumns-1:], append(ys, bottom))

	for _, entry := range entries {
		layout.connectSeat(entry.index, entry.direction)
	}

	// Students join a queue behind its last place, and leave it one tile above its head.
	for i := range world.Stations {
		station := &world.Stations[i]
		tail := station.Slot(world.Settings.StationCapacity-1, world.Settings.QueueSpacing)
		exit := station.Head()
		exit.Y -= tile
		layout.StationEntrances = append(layout.StationEntrances, layout.alignedNode(tail, station.QueueDir))
		layout.StationExits = append(layout.StationExits, layout.alignedNode(exit, agents.Vector{}))
	}

	lower := world.Checkout1Route[len(world.Checkout1Route)-1]
	upper := world.Checkout2Route[len(world.Checkout2Route)-1]

	exit := world.ExitRoute[0]

	tray := agents.Point{X: exit.X, Y: float64(world.WasteRegion.Y + world.WasteRegion.Height/2)}

	bottomLeft := grid[agents.Point{X: aisleX, Y: bottom}]

	// After paying, students walk straight up the passage right of the lower desk.
	passageX := float64(world.CashierRegion.X + world.CashierRegion.Width + tile)
	passage, ok := grid[agents.Point{X: passageX, Y: bottom}]
	if !ok {
		panic("no dining aisle above the passage from the cash desks")
	}

	upperTurn := layout.addNode(agents.Point{X: passageX, Y: upper.Y})
	lowerTurn := layout.addNode(agents.Point{X: passageX, Y: lower.Y})
	layout.CheckoutNodes[0] = layout.addNode(lower)
	layout.CheckoutNodes[1] = layout.addNode(upper)
	layout.link(passage, upperTurn)
	layout.link(upperTurn, layout.CheckoutNodes[1])
	layout.link(upperTurn, lowerTurn)
	layout.link(lowerTurn, layout.CheckoutNodes[0])

	// The tray return is reached from the dining room, right of the wall beside the desks.
	exitX := float64(right.X)
	exitTurn := layout.addNode(agents.Point{X: exitX, Y: exit.Y})
	wasteTurn := layout.addNode(exit)

	layout.TrayReturn = layout.addNode(tray)
	layout.link(grid[agents.Point{X: exitX, Y: bottom}], exitTurn)
	layout.link(exitTurn, wasteTurn)
	layout.link(wasteTurn, layout.TrayReturn)

	rightEdge := float64(right.X + right.Width)

	layout.buildWaitingLoop(
		bottomLeft,
		grid[agents.Point{X: rightEdge, Y: bottom}],
		grid[agents.Point{X: rightEdge, Y: top}],
		grid[agents.Point{X: aisleX, Y: top}],
	)

	// The cook enters the dining aisles at the end of their hand-written route.
	layout.CookEntrance = layout.alignedNode(world.CookToDiningRoute[len(world.CookToDiningRoute)-1], agents.Vector{})

	return layout
}
