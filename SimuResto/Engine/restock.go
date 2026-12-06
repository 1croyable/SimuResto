package engine

import (
	"math"
	"slices"
	"time"

	agents "simuresto/SimuResto/Agents"
	environment "simuresto/SimuResto/Environment"
)

// Returns true while the cook is unavailable for main-course service.
func (e *engine) advanceRestocking(world *environment.Environment, dt time.Duration) bool {
	// Finish current main service
	if world.Cook.StudentID != 0 {
		return false
	}

	switch world.Restock.Phase {
	case environment.RestockGoing:
		e.walkCook(world, dt)
		if world.Cook.Arrived() {
			world.Restock.Phase = environment.RestockWorking
			if job := world.Restock.Job; job.IsStation {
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
		world.Restock.Phase = environment.RestockGoing
		e.startCookRoute(world, e.cookRouteToStation(world, job.StationIndex))
	case !obs.Active:
		world.Restock.Phase = environment.RestockGoing
		e.startCookRoute(world, backRoute(world, world.Cook.Position, kitchenDoorFor(world, job.CounterIndex)))
	case decision.RestockCompleted && job.IsStation:
		world.RefillStation(job.StationIndex)
		world.Statistics.SauceRestocks++
		world.Restock.Phase = environment.RestockReturning
		back := slices.Clone(world.Cook.Route)
		slices.Reverse(back)
		e.startCookRoute(world, back)
	case decision.RestockCompleted:
		world.Restock.Phase = environment.RestockDelivering
		e.startCookRoute(world, backRoute(world, world.Cook.Position, counterSpot(world, job.CounterIndex)))
	}
	return true
}

func (e *engine) deliverDishBatch(world *environment.Environment) {
	job := world.Restock.Job
	if !world.RefillDish(job.CounterIndex, job.DishID) {
		panic("refill inventory invariant violated")
	}
	world.Statistics.RestockBatches++

	if world.AtMaxStock(job.DishID) {
		world.Restock.Phase = environment.RestockReturning
		e.startCookRoute(world, backRoute(world, world.Cook.Position, world.CookHome))
		return
	}
	world.Restock.Phase = environment.RestockGoing
	world.Restock.Remaining = 0
	e.startCookRoute(world, backRoute(world, world.Cook.Position, kitchenDoorFor(world, job.CounterIndex)))
}

func (e *engine) cookRouteToStation(world *environment.Environment, stationIndex int) []agents.Point {
	route := slices.Clone(world.CookToDiningRoute)
	route = e.dining.AppendRoute(route, e.dining.Search(e.dining.CookEntrance), e.dining.StationExits[stationIndex])
	spot := world.Stations[stationIndex].Head()
	spot.Y -= tile
	return append(route, spot)
}

func backRoute(world *environment.Environment, from, to agents.Point) []agents.Point {
	y := world.BackCorridorY
	return []agents.Point{{X: from.X, Y: y}, {X: to.X, Y: y}, to}
}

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
