package environment

import (
	"time"

	agents "simuresto/SimuResto/Agents"
	model "simuresto/SimuResto/Shared/Model"
)

const (
	Tile = 16 // Every region, table and seat is aligned to this grid.

	BaseWidth     = 75 * Tile
	BaseHeight    = 44 * Tile
	MapX          = 11 * Tile
	BottomPadding = 7 * Tile

	Width  = BaseWidth + MapX
	Height = BaseHeight + BottomPadding

	Starter1DoorIndex           = 2
	Starter1QueueJumpLimitIndex = 3
)

const (
	hallLeft    = 3 * Tile
	hallRight   = 12 * Tile
	hallBottom  = Height - Tile
	roadLeft    = 5 * Tile
	roadTop     = 4 * Tile
	roadBottom  = 8 * Tile
	roadY       = (roadTop + roadBottom) / 2
	doorWidth   = 4 * Tile
	routeX      = roadLeft + doorWidth/2
	mainDoorY   = 9 * Tile
	door2Top    = 28 * Tile
	door2Bottom = 31 * Tile
	door2MidY   = (door2Top + door2Bottom) / 2
	zigzagLeft  = 17 * Tile
	zigzagWidth = 3 * Tile
	zigzagX     = zigzagLeft + zigzagWidth/2
)

type BeforeDoor2Walls struct {
	RoadLeft, RoadBottom float64 // the dining room's wall

	Door1Left, Door1Right float64
	Door1Y                float64

	HallLeft, HallRight float64

	Door2Top    float64
	Door2Bottom float64
}

type Region struct {
	X, Y, Width, Height float32
}

type SauceStation struct {
	Queue    *model.Queue
	Portions int
	FreeAt   time.Duration // Simulation time when the last pickup ended.
}

// the engine updates it and the client draws it.
type Environment struct {
	Settings       Settings
	TimePassed     time.Duration // Total simulated time since starting
	OperatingPhase OperatingPhase

	Roads               []Region
	StarterRegions      [2]Region
	MainRegion          Region
	CashierRegion       Region
	Cashier2Region      Region
	WasteRegion         Region
	WaterAndSauceRegion Region

	Doors         []Region // Main door, then door2 into the zigzag.
	CutleryRegion Region
	StairsRegion  Region
	BeforeDoor2   BeforeDoor2Walls

	SeatOwners []int        // Indexed by seat ID - 1. A zero owner == the seat is free.
	SeatQueue  *model.Queue // Students waiting for a seat, in request order.

	Starter1Route  []agents.Point
	Starter2Route  []agents.Point
	MainRoute      []agents.Point
	Checkout1Route []agents.Point
	ExitRoute      []agents.Point

	Checkout2Route []agents.Point

	StudentStates []agents.StudentState
	StudentsByID  map[int]*agents.StudentState
	Cook          agents.StaffState
	Cashiers      [MaxCashiers]agents.StaffState

	Menu     []agents.Dish
	Counters [3][]CounterStock // Starter 1, Starter 2, Main
	Restock  RestockState
	Sauce    SauceStation

	Queue *model.Queue

	Groups map[int]*agents.QueueGroup

	Statistics Statistics

	SimulationSpeed float64 // Simulated seconds per real second.
}

type OperatingPhase string

const (
	OperatingOpen    OperatingPhase = "OPEN"
	OperatingClosing OperatingPhase = "CLOSING"
	OperatingBreak   OperatingPhase = "BREAK"
)

func New(settings Settings) *Environment {
	const (
		laneTop        = 35 * Tile
		laneBottom     = 39 * Tile
		laneY          = (laneTop + laneBottom) / 2
		lowerPickupY   = laneBottom - Tile/2
		upperPaymentY  = laneTop + Tile/2
		deskHeight     = 4 * Tile
		upperDeskY     = laneTop - deskHeight
		lowerZoneDepth = 4 * Tile
	)

	world := &Environment{
		Settings:       settings,
		OperatingPhase: OperatingBreak,

		Roads: []Region{
			{roadLeft, roadTop, Width - roadLeft, roadBottom - roadTop},                         // Outdoor road
			{roadLeft, roadBottom, doorWidth, mainDoorY - roadBottom},                           // Main door
			{hallLeft, mainDoorY, hallRight - hallLeft, hallBottom - mainDoorY},                 // Hall down to the stairs
			{hallRight, door2Top, zigzagLeft + zigzagWidth - hallRight, door2Bottom - door2Top}, // Corridor after door2
			{zigzagLeft, door2Top, zigzagWidth, laneBottom - door2Top},                          // Down leg past the cutlery
			{zigzagLeft, laneTop, Width - zigzagLeft, laneBottom - laneTop},                     // Service lane
		},
		Doors: []Region{
			{roadLeft, roadBottom, doorWidth, mainDoorY - roadBottom},
			{hallRight, door2Top, Tile, door2Bottom - door2Top},
		},
		CutleryRegion: Region{zigzagLeft - 3*Tile, door2Bottom + Tile, 3 * Tile, laneBottom - Tile - (door2Bottom + Tile)},
		BeforeDoor2: BeforeDoor2Walls{
			RoadLeft: roadLeft, RoadBottom: roadBottom,
			Door1Left: roadLeft, Door1Right: roadLeft + doorWidth, Door1Y: mainDoorY,
			HallLeft: hallLeft, HallRight: hallRight,
			Door2Top: door2Top, Door2Bottom: door2Bottom,
		},
		StairsRegion: Region{hallLeft + Tile, hallBottom - 5*Tile, hallRight - hallLeft - 2*Tile, 4 * Tile},
		StarterRegions: [2]Region{
			{MapX + 9*Tile, laneBottom, 5 * Tile, 2 * Tile},
			{MapX + 15*Tile, laneBottom, 5 * Tile, 2 * Tile},
		},
		MainRegion:          Region{MapX + 22*Tile, laneBottom, 13 * Tile, lowerZoneDepth},
		CashierRegion:       Region{MapX + 39*Tile, laneBottom, 7 * Tile, deskHeight},
		Cashier2Region:      Region{MapX + 39*Tile, upperDeskY, 7 * Tile, deskHeight},
		WasteRegion:         Region{MapX + 51*Tile, laneBottom, 17 * Tile, lowerZoneDepth},
		WaterAndSauceRegion: Region{MapX + 30*Tile, upperDeskY, 3 * Tile, 2 * Tile},

		// Entrance → hall → door2 → zigzag → Starter 1
		Starter1Route: []agents.Point{
			{X: Width - Tile, Y: roadY},
			{X: routeX, Y: roadY},
			{X: routeX, Y: mainDoorY}, // door
			{X: routeX, Y: door2MidY}, // queue-jump limit, in front of door2
			{X: zigzagX, Y: door2MidY},
			{X: zigzagX, Y: lowerPickupY},                 // cutlery
			{X: MapX + 11*Tile + Tile/2, Y: lowerPickupY}, // Starter 1 counter centre
		},

		Checkout2Route: []agents.Point{
			{X: MapX + 34*Tile, Y: lowerPickupY},
			{X: MapX + 35*Tile + 4, Y: lowerPickupY - 2},
			{X: MapX + 36*Tile + 6, Y: lowerPickupY - 10},
			{X: MapX + 37*Tile + 14, Y: upperPaymentY + 16},
			{X: MapX + 39*Tile, Y: upperPaymentY},
			{X: MapX + 42*Tile + Tile/2, Y: upperPaymentY},
		},

		// Starter 1 → Starter 2
		Starter2Route: []agents.Point{{X: MapX + 17*Tile + Tile/2, Y: lowerPickupY}},

		// Starter 2 → Main course
		MainRoute: []agents.Point{{X: MapX + 28*Tile + Tile/2, Y: lowerPickupY}},

		// Main course → Cashier
		Checkout1Route: []agents.Point{{X: MapX + 42*Tile + Tile/2, Y: lowerPickupY}},

		ExitRoute: []agents.Point{{X: MapX + 58*Tile + Tile/2, Y: laneY}, {X: Width, Y: laneY}},

		Cook: agents.StaffState{
			Staff:    agents.StaffData{ID: 1, Role: agents.Server, ServiceTime: settings.ServiceTime},
			Position: agents.Point{X: MapX + 28*Tile + Tile/2, Y: laneBottom + lowerZoneDepth/2},
		},

		Cashiers: [MaxCashiers]agents.StaffState{
			{
				Staff: agents.StaffData{
					ID:          2,
					Role:        agents.Cashier,
					ServiceTime: settings.PaymentTime,
				},
				Position: agents.Point{X: MapX + 40*Tile + Tile/2, Y: laneBottom + deskHeight/2},
			},
			{
				Staff: agents.StaffData{
					ID:          3,
					Role:        agents.Cashier,
					ServiceTime: settings.PaymentTime,
				},
				Position: agents.Point{X: MapX + 40*Tile + Tile/2, Y: upperDeskY + deskHeight/2},
			},
		},

		Menu: []agents.Dish{
			{
				ID: "salad", Name: "Green salad",
				Course:     agents.Starter,
				Vegetarian: true,
				Portions:   0,

				RefillBatch:    10,
				ColorScore:     0.9,
				TasteScore:     0.7,
				SatietyScore:   0.3,
				StarterCounter: 1,
				MaxPortions:    40,
			},
			{
				ID:         "soup",
				Name:       "Vegetable soup",
				Course:     agents.Starter,
				Vegetarian: true,
				Portions:   0,

				RefillBatch:    10,
				ColorScore:     0.6,
				TasteScore:     0.9,
				SatietyScore:   0.7,
				StarterCounter: 2,
				MaxPortions:    40,
			},
			{
				ID:         "vegetable",
				Name:       "Vegetable dish",
				Course:     agents.Main,
				Vegetarian: true,
				Portions:   0,

				RefillBatch:  10,
				ColorScore:   0.7,
				TasteScore:   0.8,
				SatietyScore: 0.7,
				MaxPortions:  30,
			},
			{
				ID:         "pasta",
				Name:       "Pasta",
				Course:     agents.Main,
				Vegetarian: true,
				Portions:   0,

				RefillBatch:  10,
				ColorScore:   0.8,
				TasteScore:   0.9,
				SatietyScore: 0.9,
				MaxPortions:  30,
			},
		},

		SimulationSpeed: 10.0,
	}

	world.SeatQueue, _ = model.NewQueue(max(1, settings.StudentCount))

	world.InitCounters()

	world.Queue, _ = model.NewQueue(settings.StudentCount)
	world.Sauce.Queue, _ = model.NewQueue(settings.SauceCapacity)
	world.Sauce.Portions = settings.SaucePortions

	world.StudentStates = make([]agents.StudentState, 0, settings.StudentCount)

	world.StudentsByID = make(map[int]*agents.StudentState, settings.StudentCount)
	world.Groups = make(map[int]*agents.QueueGroup)

	return world
}
