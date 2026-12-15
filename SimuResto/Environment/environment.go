package environment

import (
	"time"

	agents "simuresto/SimuResto/Agents"
	model "simuresto/SimuResto/Shared/Model"
)

const (
	Tile = 16 // the width and height of each square of the grid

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

// the engine updates it and the client draws it.
type Environment struct {
	Settings       Settings
	TimePassed     time.Duration // Total simulated time since starting
	OperatingPhase OperatingPhase

	Roads          []Region
	StarterRegions [2]Region
	MainRegion     Region
	CashierRegion  Region
	Cashier2Region Region
	WasteRegion    Region

	Doors         []Region // Main door, then door2 into the zigzag.
	CutleryRegion Region
	StairsRegion  Region
	FridgeRegion  Region
	FruitRegion   Region
	Walls         []Region
	BeforeDoor2   BeforeDoor2Walls

	KitchenRegion Region
	KitchenDoors  []Region

	SeatOwners []int        // Indexed by seat ID - 1. A zero owner == the seat is free.
	SeatQueue  *model.Queue // Students waiting for a seat, in request order.

	Starter1Route  []agents.Point
	Starter2Route  []agents.Point
	FruitPickup    agents.Point
	MainRoute      []agents.Point
	Checkout1Route []agents.Point
	ExitRoute      []agents.Point

	CookToDiningRoute []agents.Point
	CookHome          agents.Point // The cook's place, behind the main course.
	BackCorridorY     float64      // Walkway behind the counters, in front of the kitchen doors.

	Checkout2Route []agents.Point

	StudentStates []agents.StudentState
	StudentsByID  map[int]*agents.StudentState
	Cook          agents.StaffState
	Cashiers      [2]agents.StaffState

	Menu     []agents.Dish
	Counters [CounterCount][]CounterStock
	Restock  RestockState

	Stations []Station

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

func (world *Environment) GetCurrentPeriod() MealPeriod {
	if world.Settings.StartTime+world.TimePassed >= world.Settings.Dinner.Open {
		return world.Settings.Dinner
	}
	return world.Settings.Lunch
}

func (world *Environment) ActiveCashiers() int {
	if world.GetCurrentPeriod().SecondCashier {
		return 2
	}
	return 1
}

func New(settings Settings) *Environment {
	const (
		laneTop        = 35 * Tile
		laneBottom     = 39 * Tile
		laneY          = (laneTop + laneBottom) / 2
		lowerPickupY   = laneBottom - Tile/2
		upperPaymentY  = laneTop + Tile + Tile/2 // Below the tile the upper desk sticks out into the lane.
		lowerZoneDepth = 4 * Tile
		dividerTop     = laneTop - 2*Tile // Two-tile wall between the serving line and the dining room.

		// Serving line, left to right: Starter 1, Starter 2, fruit, main course, fridge, lower desk.
		starterWidth   = StarterBasketCount * 2 * Tile
		starter1Left   = MapX + 9*Tile
		starter2Left   = starter1Left + starterWidth
		fruitLeft      = starter2Left + starterWidth
		mainLeft       = fruitLeft + 2*Tile
		fridgeLeft     = mainLeft + 8*Tile
		lowerDeskLeft  = fridgeLeft + 3*Tile
		lowerChairLeft = lowerDeskLeft + 3*Tile // The cashier sits right of the register.
		passageLeft    = lowerChairLeft + Tile  // Students walk up from the desks to the dining room here.
		trayWallLeft   = passageLeft + 2*Tile   // Separates the desks from the tray return.

		kitchenLeft  = hallRight + 2*Tile // Right of the two-tile wall beside the hall.
		kitchenRight = trayWallLeft + 2*Tile
		kitchenTop   = laneBottom + lowerZoneDepth + 2*Tile

		upperDeskLeft  = fridgeLeft - 2*Tile
		upperTableLeft = starter2Left + 4*Tile // Out to Starter 2's third pan.
		upperChairLeft = upperDeskLeft + 2*Tile
		upperWallEnd   = upperChairLeft + 2*Tile

		// Students pay in front of the registers.
		lowerCashierX = lowerChairLeft - 12
		upperCashierX = upperDeskLeft + Tile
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
			{hallRight, door2Top, 2 * Tile, door2Bottom - door2Top}, // Through the two-tile wall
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
			{starter1Left, laneBottom, starterWidth, 2 * Tile},
			{starter2Left, laneBottom, starterWidth, 2 * Tile},
		},
		FruitRegion:  Region{fruitLeft, laneBottom, 2 * Tile, 2 * Tile},
		MainRegion:   Region{mainLeft, laneBottom, 8 * Tile, lowerZoneDepth},
		FridgeRegion: Region{fridgeLeft, laneBottom, 3 * Tile, 2 * Tile},
		// Each cash desk ends with the cashier's chair.
		CashierRegion: Region{lowerDeskLeft, laneBottom, 4 * Tile, 2 * Tile},
		// Bounds of the table, the desk, the cashier's chair and the wall above them.
		Cashier2Region: Region{upperTableLeft, dividerTop, upperWallEnd - upperTableLeft, 3 * Tile},
		Walls: []Region{
			{hallRight + 2*Tile, door2Bottom, zigzagLeft - (hallRight + 2*Tile), Tile},
			{zigzagLeft + zigzagWidth, dividerTop, upperDeskLeft - (zigzagLeft + zigzagWidth), 2 * Tile},
			{upperDeskLeft, dividerTop, upperWallEnd - upperDeskLeft, Tile},
			{upperWallEnd - Tile, dividerTop + Tile, Tile, Tile},
			{trayWallLeft, dividerTop, 2 * Tile, kitchenTop - dividerTop},
		},
		WasteRegion: Region{MapX + 51*Tile, laneBottom, 17 * Tile, lowerZoneDepth},

		Stations: []Station{
			{Kind: agents.Water, Region: Region{MapX + 14*Tile, laneTop - 4*Tile, 2 * Tile, 2 * Tile}, QueueDir: agents.Vector{Y: -1}},
			{Kind: agents.Sauce, Region: Region{MapX + 17*Tile, laneTop - 4*Tile, 3 * Tile, 2 * Tile}, QueueDir: agents.Vector{X: 1}},
		},

		KitchenRegion: Region{kitchenLeft, kitchenTop, kitchenRight - kitchenLeft, Height - kitchenTop},
		KitchenDoors: []Region{
			{starter2Left - Tile, kitchenTop, 2 * Tile, 2 * Tile}, // Between the two starter counters
			{mainLeft + 3*Tile, kitchenTop, 2 * Tile, 2 * Tile},   // Behind the middle of the main course
		},

		// Entrance → hall → door2 → zigzag → Starter 1
		Starter1Route: []agents.Point{
			{X: Width - Tile, Y: roadY},
			{X: routeX, Y: roadY},
			{X: routeX, Y: mainDoorY}, // door
			{X: routeX, Y: door2MidY}, // queue-jump limit, in front of door2
			{X: zigzagX, Y: door2MidY},
			{X: zigzagX, Y: lowerPickupY}, // cutlery, then Starter 1
		},

		Checkout2Route: []agents.Point{
			{X: upperCashierX - 3*Tile/2, Y: lowerPickupY}, // Fork after the main course
			{X: upperCashierX - Tile, Y: lowerPickupY - 4},
			{X: upperCashierX - 12, Y: lowerPickupY - 12},
			{X: upperCashierX - 6, Y: upperPaymentY + 8},
			{X: upperCashierX, Y: upperPaymentY},
		},

		FruitPickup: agents.Point{X: fruitLeft + Tile, Y: lowerPickupY},

		MainRoute: []agents.Point{{X: mainLeft + 4*Tile, Y: lowerPickupY}},

		// Main course → Cashier
		Checkout1Route: []agents.Point{{X: lowerCashierX, Y: lowerPickupY}},

		ExitRoute: []agents.Point{{X: MapX + 58*Tile + Tile/2, Y: laneY}, {X: Width, Y: laneY}},

		Cook: agents.StaffState{
			Staff:    agents.StaffData{ID: 1, Role: agents.Server, ServiceTime: settings.ServiceTime},
			Position: agents.Point{X: mainLeft + 4*Tile, Y: laneBottom + lowerZoneDepth - 6}, // Behind the pans
		},
		CookHome:      agents.Point{X: mainLeft + 4*Tile, Y: laneBottom + lowerZoneDepth - 6},
		BackCorridorY: kitchenTop - Tile,
		CookToDiningRoute: []agents.Point{
			{X: mainLeft + 4*Tile, Y: laneBottom + lowerZoneDepth - 6}, // The cook's place
			{X: mainLeft + 4*Tile, Y: kitchenTop + Tile},               // Kitchen door, to fetch the sauce
			{X: mainLeft + 4*Tile, Y: kitchenTop - Tile},               // Behind the counters
			{X: passageLeft + Tile, Y: kitchenTop - Tile},              // Below the passage
			{X: passageLeft + Tile, Y: laneBottom - Tile/2},            // Up the passage, to the dining aisle
		},

		Cashiers: [2]agents.StaffState{
			{
				Staff: agents.StaffData{
					ID:          2,
					Role:        agents.Cashier,
					ServiceTime: settings.PaymentTime,
				},
				Position: agents.Point{X: lowerChairLeft + Tile/2, Y: laneBottom + 2*Tile - 4}, // On the chair
			},
			{
				Staff: agents.StaffData{
					ID:          3,
					Role:        agents.Cashier,
					ServiceTime: settings.PaymentTime,
				},
				Position: agents.Point{X: upperChairLeft + Tile/2, Y: laneTop - 4}, // On the chair, in the wall row
			},
		},

		Menu: []agents.Dish{
			{
				ID:             "tabbouleh",
				Name:           "Taboulé",
				Course:         agents.Starter,
				Vegetarian:     true,
				Portions:       0,
				RefillBatch:    10,
				ColorScore:     0.9,
				TasteScore:     0.65,
				SatietyScore:   0.3,
				StarterCounter: 1,
				MaxPortions:    40,
			},
			{
				ID:             "carrot-salad",
				Name:           "Carrot salad",
				Course:         agents.Starter,
				Vegetarian:     true,
				RefillBatch:    10,
				MaxPortions:    40,
				StarterCounter: 1,
				ColorScore:     0.7,
				TasteScore:     0.8,
				SatietyScore:   0.4,
			},
			{
				ID:             "beet-salad",
				Name:           "Beet salad",
				Course:         agents.Starter,
				Vegetarian:     true,
				RefillBatch:    10,
				MaxPortions:    40,
				StarterCounter: 1,
				ColorScore:     0.3,
				TasteScore:     0.6,
				SatietyScore:   0.5,
			},
			{
				ID:             "red-cabbage",
				Name:           "Chou rouge",
				Course:         agents.Starter,
				Vegetarian:     true,
				RefillBatch:    10,
				MaxPortions:    40,
				StarterCounter: 1,
				ColorScore:     0.8,
				TasteScore:     0.40,
				SatietyScore:   0.2,
			},
			{
				ID:             "tuna-rice-salad",
				Name:           "Salade de riz au thon",
				Course:         agents.Starter,
				Vegetarian:     false,
				Portions:       0,
				RefillBatch:    10,
				ColorScore:     0.6,
				TasteScore:     0.75,
				SatietyScore:   0.7,
				StarterCounter: 2,
				MaxPortions:    40,
			},
			{
				ID:             "lentil-salad",
				Name:           "Lentil salad",
				Course:         agents.Starter,
				Vegetarian:     true,
				RefillBatch:    10,
				MaxPortions:    40,
				StarterCounter: 2,
				ColorScore:     0.4,
				TasteScore:     0.8,
				SatietyScore:   0.8,
			},
			{
				ID: FruitDishID, Name: "Fruit",
				Course: agents.Starter, Vegetarian: true,
				RefillBatch: 10, MaxPortions: 40, StarterCounter: Starter3CounterIndex + 1,
				ColorScore: 0.8, TasteScore: 0.7, SatietyScore: 0.3,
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
				ID:           "meat-stew-pasta",
				Name:         "Pâtes au ragoût de viande",
				Course:       agents.Main,
				Vegetarian:   false,
				RefillBatch:  10,
				ColorScore:   0.8,
				TasteScore:   0.9,
				SatietyScore: 0.9,
				MaxPortions:  30,
			},
			{
				ID:           "chicken-leg",
				Name:         "Cuisse de poulet",
				Course:       agents.Main,
				Vegetarian:   false,
				RefillBatch:  10,
				ColorScore:   0.9,
				TasteScore:   0.9,
				SatietyScore: 0.85,
				MaxPortions:  40,
			},
			{
				ID:           "sausage-and-mash",
				Name:         "Saucisse et purée de pommes de terre",
				Course:       agents.Main,
				Vegetarian:   false,
				RefillBatch:  10,
				ColorScore:   0.7,
				TasteScore:   0.85,
				SatietyScore: 0.9,
				MaxPortions:  30,
			},
			{
				ID:           "legume-patty",
				Name:         "Galette de légumineuses",
				Course:       agents.Main,
				Vegetarian:   true,
				RefillBatch:  10,
				ColorScore:   0.7,
				TasteScore:   0.45,
				SatietyScore: 0.85,
				MaxPortions:  30,
			},
			{
				ID:           "plant-based-balls",
				Name:         "Boulettes végétales",
				Course:       agents.Main,
				Vegetarian:   true,
				RefillBatch:  10,
				ColorScore:   0.75,
				TasteScore:   0.60,
				SatietyScore: 0.85,
				MaxPortions:  30,
			},
		},

		SimulationSpeed: 10.0,
	}

	starterRoutes := [2]*[]agents.Point{&world.Starter1Route, &world.Starter2Route}

	for i, region := range world.StarterRegions {
		route := starterRoutes[i]

		for basket := range StarterBasketCount {
			x := float64(region.X) + float64((2*basket+1)*Tile)
			*route = append(*route, agents.Point{X: x, Y: lowerPickupY})
		}
	}

	effectiveStudents := settings.EffectiveStudentCount()

	world.SeatQueue, _ = model.NewQueue(max(1, effectiveStudents))

	world.InitCounters()

	world.Queue, _ = model.NewQueue(effectiveStudents)
	world.initStations()

	world.StudentStates = make([]agents.StudentState, 0, effectiveStudents)

	world.StudentsByID = make(map[int]*agents.StudentState, effectiveStudents)
	world.Groups = make(map[int]*agents.QueueGroup)

	return world
}
