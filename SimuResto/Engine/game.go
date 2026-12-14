package engine

import (
	"time"

	environment "simuresto/SimuResto/Environment"
)

type Game struct {
	engine    *engine
	World     *environment.Environment
	snapshot  Snapshot
	done      bool
	err       error
	lunchMark environment.Statistics // counters when dinner opened
	markTaken bool
}

func NewGame(world *environment.Environment) *Game {
	g := &Game{
		World:  world,
		engine: newEngine(),
	}

	g.engine.UpdateOperatingPhase(world)

	if err := g.engine.initArrivals(world); err != nil {
		panic(err)
	}

	g.engine.marks = buildRouteMarks(world)
	g.engine.abandonLane = buildAbandonLane(world)
	g.engine.dining = newDiningLayout(world)
	world.SeatOwners = make([]int, len(g.engine.dining.Seats))
	g.snapshot = g.engine.buildSnapshot(world, false, Snapshot{})

	return g
}

func (g *Game) Step(dt time.Duration) {
	world := g.World
	engine := g.engine
	setting := world.Settings

	if dt <= 0 || g.done {
		return
	}

	// Current restaurant clock before this tick.
	from := world.Settings.StartTime + world.TimePassed

	world.TimePassed += dt
	engine.UpdateOperatingPhase(world)

	// Current restaurant clock after this tick.
	to := world.Settings.StartTime + world.TimePassed

	newcomers := engine.spawnArrivals(world, from, to)
	engine.admitStudents(world, newcomers)

	lunchClosed := from < setting.Lunch.Close && to >= setting.Lunch.Close
	dinnerClosed := from < setting.Dinner.Close && to >= setting.Dinner.Close

	if from < setting.Dinner.Open && to >= setting.Dinner.Open {
		g.lunchMark = world.Statistics
		g.markTaken = true
	}

	if lunchClosed || dinnerClosed {
		engine.removeOutsideStudents(world)
	}

	if n := len(world.Queue.IDs()); n > world.Statistics.MaxQueueLength {
		world.Statistics.MaxQueueLength = n
	}

	engine.matchDiningWalkers(world)

	for studentIndex := range world.StudentStates {
		student := &world.StudentStates[studentIndex]
		engine.advanceStudentOutsideQueue(world, student, dt)
	}

	cookRestocking := engine.advanceRestocking(world, dt)
	recordOutOfStockTime(world, dt)

	// logic position update: move each student's PositionAlongRoute
	g.engine.advanceQueue(world, dt, cookRestocking)

	// cluster by group => walk in two lines => in single file. Update the student.MemberBody.Position, which is used to draw in DrawPosition()
	g.engine.updateMemberBodies(world, dt)

	engine.advanceAisleAvoidance(world, dt)

	g.snapshot = engine.buildSnapshot(world, g.done, g.snapshot)

	if to >= setting.EndTime {
		g.finish(nil)
	}
}

func (g *Game) finish(err error) (bool, error) {
	if g.done {
		return true, g.err
	}

	g.done = true
	g.err = err
	g.engine.closeAgents()

	g.snapshot = g.engine.buildSnapshot(g.World, true, g.snapshot)
	g.snapshot.Meals = g.mealSummaries()
	return true, err
}

func (g *Game) Finished() bool { return g.done }

func (g *Game) Close() {
	g.finish(nil)
}

func (g *Game) Report() Report {
	return g.Snapshot().Report
}

func (g *Game) SetSimulationSpeed(speed float64, world *environment.Environment) {
	if speed > 0 {
		world.SimulationSpeed = speed
	}
}
