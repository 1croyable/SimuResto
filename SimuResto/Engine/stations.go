package engine

import (
	"slices"
	"time"

	agents "simuresto/SimuResto/Agents"
	environment "simuresto/SimuResto/Environment"
)

func (e *engine) tryNextErrand(world *environment.Environment, student *agents.StudentState, from int, approach []agents.Point, retry bool) bool {
	if len(student.Errands) == 0 {
		return false
	}

	views := make([]agents.StationView, len(world.Stations))
	for i := range world.Stations {
		station := &world.Stations[i]
		views[i] = agents.StationView{
			Kind:     station.Kind,
			Head:     station.Head(),
			QueueLen: station.Queue.Len(),
			Open:     station.Available() && station.Queue.Len() < station.Queue.Capacity(),
		}
	}
	maxQueue := world.Settings.StationCapacity
	if retry {
		maxQueue /= 2
	}

	decision := e.requestStudentDecision(student, agents.StudentObservation{
		DecisionType: agents.DecideStation,
		Stations:     views,
		MaxQueue:     maxQueue,
	})
	if !decision.JoinStation {
		return false
	}
	return e.joinStationQueue(world, student, decision.StationIndex, from, approach)
}

func (e *engine) joinStationQueue(world *environment.Environment, student *agents.StudentState, stationIndex, from int, approach []agents.Point) bool {
	station := &world.Stations[stationIndex]
	index := station.Queue.Len()
	if !station.Available() || !station.Queue.Enqueue(student.Student.ID) {
		return false
	}
	slot := station.Slot(index, world.Settings.QueueSpacing)
	route := e.dining.AppendRoute(approach, e.dining.Search(from), e.dining.StationEntrances[stationIndex])
	student.DiningRoute = append(route, slot)
	student.Target = agents.TargetStation
	student.Status = agents.Walking
	student.NextWaypoint = 0
	student.StationIndex = stationIndex
	student.StationJoinedAt = world.TimePassed
	student.RemainingPickup = station.PickupTime()
	return true
}

func (e *engine) advanceStationPickup(world *environment.Environment, student *agents.StudentState, dt time.Duration) time.Duration {
	station := &world.Stations[student.StationIndex]
	index := slices.Index(station.Queue.IDs(), student.Student.ID)
	last := len(student.DiningRoute) - 1
	slot := station.Slot(index, world.Settings.QueueSpacing)
	if student.DiningRoute[last] != slot {
		student.DiningRoute[last] = slot
		student.NextWaypoint = min(student.NextWaypoint, last)
		student.Status = agents.Walking
	}

	dt = student.Walk(student.DiningRoute, world.Settings.WalkingSpeed, dt)
	if student.NextWaypoint < len(student.DiningRoute) {
		return 0
	}
	student.Status = agents.WaitingAtStation
	if index != 0 || station.Refilling {
		return 0 // Not first in line, or the cook is refilling the station: wait.
	}

	// If the station turns over within a tick, start from the previous pickup's end.
	dt = min(dt, max(0, world.TimePassed-station.FreeAt))
	used := min(dt, student.RemainingPickup)
	student.RemainingPickup -= used
	if student.RemainingPickup > 0 {
		return 0
	}

	station.FreeAt = world.TimePassed - (dt - used)
	station.Queue.Dequeue()
	station.Served++
	station.VisitTime += station.FreeAt - student.StationJoinedAt
	if station.Limited {
		station.Portions--
	}
	student.FinishErrand(station.Kind)
	e.leaveStationQueue(world, student)
	if !station.Available() {
		// Out of stock: everyone still queuing leaves, keeping this errand for later.
		for _, id := range station.Queue.IDs() {
			station.Queue.Dequeue()
			e.leaveStationQueue(world, world.StudentsByID[id])
		}
	}
	return dt - used
}

func (e *engine) leaveStationQueue(world *environment.Environment, student *agents.StudentState) {
	stationIndex := student.StationIndex
	last := len(student.DiningRoute) - 1
	var approach []agents.Point
	var from int
	if student.NextWaypoint < last {
		from = e.dining.StationEntrances[stationIndex]
		approach = student.DiningRoute[student.NextWaypoint:last]
	} else {
		from = e.dining.StationExits[stationIndex]
		exit := e.dining.Point(from)
		head := world.Stations[stationIndex].Head()
		approach = []agents.Point{{X: student.Position.X, Y: head.Y - tile}, exit}
	}
	student.RemainingPickup = 0

	if e.tryNextErrand(world, student, from, approach, false) {
		return
	}
	if student.SeatID == 0 {
		e.requestSeat(world, student, from, approach)
		return
	}
	student.Status = agents.Walking
	student.NextWaypoint = 0
	student.DiningRoute = approach
	e.routeToSeat(student, e.dining.Search(from))
}

func (e *engine) seatApproach(student *agents.StudentState) (int, []agents.Point) {
	seat := e.dining.Seats[student.SeatID-1]
	return seat.Node, []agents.Point{seat.Access, e.dining.Point(seat.Node)}
}

func recordOutOfStockTime(world *environment.Environment, dt time.Duration) {
	for i := range world.Stations {
		if !world.Stations[i].Available() {
			world.Statistics.OutOfStockTime += dt
		}
	}
}
