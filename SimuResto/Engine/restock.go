package engine

import (
	"math"
	"slices"
	"time"

	agents "simuresto/SimuResto/Agents"
	environment "simuresto/SimuResto/Environment"
)

// Engine applies the decision to Environment. Return true means the cook was restocking, so it may not begin serving a main course until the next tick.
//
// A refill job is a trip. The agent decides the job and counts the time spent working,
// and the engine walks the cook.
// For a dish, the cook prepares each batch at the kitchen door, brings it to the counter,
// then goes back for the next batch or returns to the pans.
// For a station, the cook refills it on site while students wait, then returns to the pans.
func (e *engine) advanceRestocking(world *environment.Environment, dt time.Duration) bool {
	// Finish current main service
	if world.Cook.StudentID != 0 {
		return false
	}

	// Walking: the engine moves the cook, no decision is needed.
	switch world.Restock.Phase {
	case environment.RestockGoing:
		e.walkCook(world, dt)
		if world.Cook.Arrived() {
			world.Restock.Phase = environment.RestockWorking
			if job := world.Restock.Job; job.IsStation {
				// The cook takes over the station: students wait until the refill is done.
				world.Stations[job.StationIndex].Refilling = true
			}
		}
		return true
	case environment.RestockDelivering:
		e.walkCook(world, dt)
		if world.Cook.Arrived() {
			e.deliverDishBatch(world)
		}
		return true
	case environment.RestockReturning:
		e.walkCook(world, dt)
		if world.Cook.Arrived() {
			world.Restock = environment.RestockState{} // Back at the pans.
		}
		return true
	}

	// create decision
	obs := agents.RestockObservation{Duration: world.Settings.RestockDuration}
	if world.Restock.Active {
		obs.Active = true
		obs.Job = world.Restock.Job
		obs.RemainingTime = world.Restock.Remaining
	} else {
		obs.Options = world.RefillOptions()
	}

	decision := e.requestStaffDecision(&world.Cook, agents.StaffObservation{
		Elapsed: dt,
		Restock: &obs,
	})

	// Record the time actually spent restocking.
	world.Statistics.CookRestockTime += decision.BusyTime

	if !decision.Restocking {
		return false
	}

	job := decision.RestockJob
	world.Restock = environment.RestockState{
		Active:    true,
		Job:       job,
		Remaining: decision.RemainingTime,
	}

	switch {
	case !obs.Active && job.IsStation:
		// New station job: walk to the station.
		world.Restock.Phase = environment.RestockGoing
		e.startCookRoute(world, e.cookRouteToStation(world, job.StationIndex))
	case !obs.Active:
		// New dish job: walk to the kitchen door to prepare the first batch.
		world.Restock.Phase = environment.RestockGoing
		e.startCookRoute(world, backRoute(world, world.Cook.Position, kitchenDoorFor(world, job.CounterIndex)))
	case decision.RestockCompleted && job.IsStation:
		// The sauce is refilled in one go, then the cook walks back the same way.
		world.RefillStation(job.StationIndex)
		world.Statistics.SauceRestocks++
		world.Restock.Phase = environment.RestockReturning
		back := slices.Clone(world.Cook.Route)
		slices.Reverse(back)
		e.startCookRoute(world, back)
	case decision.RestockCompleted:
		// The batch is ready: bring it to the counter.
		world.Restock.Phase = environment.RestockDelivering
		e.startCookRoute(world, backRoute(world, world.Cook.Position, counterSpot(world, job.CounterIndex)))
	}
	return true
}

// deliverDishBatch puts the batch on the counter, then sends the cook for the next batch or back to the pans.
func (e *engine) deliverDishBatch(world *environment.Environment) {
	job := world.Restock.Job
	if !world.RefillDish(job.CounterIndex, job.DishID) {
		panic("refill inventory invariant violated")
	}
	world.Statistics.RestockBatches++

	if world.AtMaxStock(job.DishID) {
		// All batches delivered. The cook goes back to main service.
		world.Restock.Phase = environment.RestockReturning
		e.startCookRoute(world, backRoute(world, world.Cook.Position, world.CookHome))
		return
	}
	// Keep the same job: go back to the kitchen for the next batch.
	world.Restock.Phase = environment.RestockGoing
	world.Restock.Remaining = 0
	e.startCookRoute(world, backRoute(world, world.Cook.Position, kitchenDoorFor(world, job.CounterIndex)))
}

// cookRouteToStation goes from the cook's place to the spot one tile above the station's queue head.
func (e *engine) cookRouteToStation(world *environment.Environment, stationIndex int) []agents.Point {
	route := slices.Clone(world.CookToDiningRoute)
	route = e.dining.AppendRoute(route, e.dining.Search(e.dining.CookEntrance), e.dining.StationExits[stationIndex])
	spot := world.Stations[stationIndex].Head()
	spot.Y -= tile
	return append(route, spot)
}

// backRoute walks behind the counters: down to the back corridor, along it, then to the target.
func backRoute(world *environment.Environment, from, to agents.Point) []agents.Point {
	y := world.BackCorridorY
	return []agents.Point{{X: from.X, Y: y}, {X: to.X, Y: y}, to}
}

// kitchenDoorFor returns the middle of the kitchen door closest to the counter.
func kitchenDoorFor(world *environment.Environment, counterIndex int) agents.Point {
	x := counterSpot(world, counterIndex).X
	var best agents.Point
	for i, door := range world.KitchenDoors {
		middle := agents.Point{X: float64(door.X + door.Width/2), Y: float64(door.Y + door.Height/2)}
		if i == 0 || math.Abs(middle.X-x) < math.Abs(best.X-x) {
			best = middle
		}
	}
	return best
}

// counterSpot is where the cook stands behind a counter to put a batch on it.
func counterSpot(world *environment.Environment, counterIndex int) agents.Point {
	region := world.CounterRegion(counterIndex)
	return agents.Point{X: float64(region.X + region.Width/2), Y: world.BackCorridorY}
}

func (e *engine) startCookRoute(world *environment.Environment, route []agents.Point) {
	world.Cook.Route = route
	world.Cook.NextWaypoint = 0
}

// walkCook moves the cook along their route; walking counts as restocking time.
func (e *engine) walkCook(world *environment.Environment, dt time.Duration) {
	unused := world.Cook.Walk(world.Settings.WalkingSpeed, dt)
	world.Statistics.CookRestockTime += dt - unused
}
