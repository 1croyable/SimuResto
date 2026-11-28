package environment

import (
	"time"

	agents "simuresto/SimuResto/Agents"
	model "simuresto/SimuResto/Shared/Model"
)

const (
	BaseWidth     = 1200
	BaseHeight    = 700
	MapX          = 180
	BottomPadding = 110

	Width  = BaseWidth + MapX
	Height = BaseHeight + BottomPadding

	Starter1DoorIndex           = 2
	Starter1QueueJumpLimitIndex = 3
)

const (
	hallLeft    = MapX - 135
	hallRight   = MapX + 15
	hallBottom  = Height - 20
	roadLeft    = MapX - 105
	doorWidth   = 60
	routeX      = roadLeft + doorWidth/2
	mainDoorY   = 140
	door2Top    = 440
	door2Bottom = 487
	door2MidY   = (door2Top + door2Bottom) / 2
	zigzagLeft  = MapX + 95
	zigzagWidth = 47
	zigzagX     = zigzagLeft + zigzagWidth/2.0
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
		laneY          = BaseHeight - 108
		laneTop        = laneY - 30
		laneBottom     = laneY + 30
		lowerPickupY   = laneBottom - 10
		upperPaymentY  = laneTop + 10
		deskHeight     = 60
		upperDeskY     = laneTop - deskHeight
		lowerZoneDepth = BaseHeight - laneBottom - 12
	)

	world := &Environment{
		Settings:       settings,
		OperatingPhase: OperatingBreak,

		Roads: []Region{
			{roadLeft, 60, Width - roadLeft, 60},                                                // Outdoor road
			{roadLeft, 120, doorWidth, mainDoorY - 120},                                         // Main door
			{hallLeft, mainDoorY, hallRight - hallLeft, hallBottom - mainDoorY},                 // Hall down to the stairs
			{hallRight, door2Top, zigzagLeft + zigzagWidth - hallRight, door2Bottom - door2Top}, // Corridor after door2
			{zigzagLeft, door2Top, zigzagWidth, laneBottom - door2Top},                          // Down leg past the cutlery
			{zigzagLeft, laneTop, Width - zigzagLeft, laneBottom - laneTop},                     // Service lane
		},
		Doors: []Region{
			{roadLeft, mainDoorY - 4, doorWidth, 8},
			{hallRight - 4, door2Top, 8, door2Bottom - door2Top},
		},
		CutleryRegion: Region{zigzagLeft - 50, door2Bottom + 14, 46, laneBottom - 10 - (door2Bottom + 14)},
		BeforeDoor2: BeforeDoor2Walls{
			RoadLeft: roadLeft, RoadBottom: 120,
			Door1Left: roadLeft, Door1Right: roadLeft + doorWidth, Door1Y: mainDoorY,
			HallLeft: hallLeft, HallRight: hallRight,
			Door2Top: door2Top, Door2Bottom: door2Bottom,
		},
		StairsRegion: Region{hallLeft + 15, hallBottom - 80, hallRight - hallLeft - 30, 70},
		StarterRegions: [2]Region{
			{MapX + 138, laneBottom, 74, 34},
			{MapX + 238, laneBottom, 74, 34},
		},
		MainRegion:          Region{MapX + 344, laneBottom, 207, lowerZoneDepth},
		CashierRegion:       Region{MapX + 620, laneBottom, 105, deskHeight},
		Cashier2Region:      Region{MapX + 620, upperDeskY, 105, deskHeight},
		WasteRegion:         Region{MapX + 805, laneBottom, 270, lowerZoneDepth},
		WaterAndSauceRegion: Region{MapX + 468, upperDeskY, 50, 36},

		// Entrance → hall → door2 → zigzag → Starter 1
		Starter1Route: []agents.Point{
			{X: Width - 20, Y: 90},
			{X: routeX, Y: 90},
			{X: routeX, Y: mainDoorY}, // door
			{X: routeX, Y: door2MidY}, // queue-jump limit, in front of door2
			{X: zigzagX, Y: door2MidY},
			{X: zigzagX, Y: lowerPickupY}, // cutlery
			{X: MapX + 175, Y: lowerPickupY},
		},

		Checkout2Route: []agents.Point{
			{X: MapX + 540, Y: lowerPickupY},
			{X: MapX + 560, Y: lowerPickupY - 2},
			{X: MapX + 578, Y: lowerPickupY - 10},
			{X: MapX + 602, Y: upperPaymentY + 8},
			{X: MapX + 620, Y: upperPaymentY},
			{X: MapX + 670, Y: upperPaymentY},
		},

		// Starter 1 → Starter 2
		Starter2Route: []agents.Point{{X: MapX + 275, Y: lowerPickupY}},

		// Starter 2 → Main course
		MainRoute: []agents.Point{{X: MapX + 447.5, Y: lowerPickupY}},

		// Main course → Cashier
		Checkout1Route: []agents.Point{{X: MapX + 670, Y: lowerPickupY}},

		ExitRoute: []agents.Point{{X: MapX + 930, Y: laneY}, {X: Width, Y: laneY}},

		Cook: agents.StaffState{
			Staff:    agents.StaffData{ID: 1, Role: agents.Server, ServiceTime: settings.ServiceTime},
			Position: agents.Point{X: MapX + 447.5, Y: laneBottom + lowerZoneDepth/2},
		},

		Cashiers: [MaxCashiers]agents.StaffState{
			{
				Staff: agents.StaffData{
					ID:          2,
					Role:        agents.Cashier,
					ServiceTime: settings.PaymentTime,
				},
				Position: agents.Point{X: MapX + 645, Y: laneBottom + deskHeight/2},
			},
			{
				Staff: agents.StaffData{
					ID:          3,
					Role:        agents.Cashier,
					ServiceTime: settings.PaymentTime,
				},
				Position: agents.Point{X: MapX + 645, Y: upperDeskY + deskHeight/2},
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
