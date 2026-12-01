package engine

import (
	"math"
	"time"

	agents "simuresto/SimuResto/Agents"
	environment "simuresto/SimuResto/Environment"
)

const (
	distanceLookahead      = 5 * environment.Tile
	diningAisleTolerance   = 2
	aisleAvoidanceDistance = bodyRadius + 1
	diningPassingGap       = 2 * bodyRadius
)

// tracks one student avoiding oncoming traffic or returning to the route
type aisleAvoidanceStateTracker struct {
	partnerID int
	heading   agents.Vector
	offset    agents.Vector
}

// student who walks in he cantinee is a candidate of avoidance
type aisleAvoidanceCandidate struct {
	id                       int
	position                 agents.Point
	heading                  agents.Vector
	nearestWalker            int
	distanceToNearestStudent float64
}

func diningWalkHeading(world *environment.Environment, student *agents.StudentState) agents.Vector {
	// calculate the direction of the student when avoiding
	if student == nil || student.Status != agents.Walking {
		return agents.Vector{}
	}

	var route []agents.Point

	switch student.Target {
	case agents.TargetDining, agents.TargetSeatWait, agents.TargetStation, agents.TargetTrash:
		route = student.DiningRoute
	case agents.TargetExit:
		route = world.ExitRoute
	default:
		return agents.Vector{}
	}

	for _, point := range route[min(student.NextWaypoint, len(route)):] {
		dx, dy := point.X-student.Position.X, point.Y-student.Position.Y
		if distance := math.Hypot(dx, dy); distance > 0.001 {
			return agents.Vector{X: dx / distance, Y: dy / distance}
		}
	}

	return agents.Vector{}
}

func (e *engine) matchDiningWalkers(world *environment.Environment) {
	var walkers []aisleAvoidanceCandidate

	// collect the candidates
	for i := range world.StudentStates {
		student := &world.StudentStates[i]
		id := student.Student.ID

		if e.aisleAvoidanceByStudentID[id].partnerID != 0 {
			// he has the partner
			continue
		}

		if heading := diningWalkHeading(world, student); heading != (agents.Vector{}) {
			walkers = append(walkers, aisleAvoidanceCandidate{
				id:                       id,
				position:                 student.Position,
				heading:                  heading,
				nearestWalker:            -1,
				distanceToNearestStudent: distanceLookahead,
			})
		}
	}

	for i := range walkers {
		walkerA := &walkers[i]
		for j := i + 1; j < len(walkers); j++ {
			walkerB := &walkers[j]

			if walkerA.heading.X != -walkerB.heading.X || walkerA.heading.Y != -walkerB.heading.Y {
				continue
			}

			dx := walkerB.position.X - walkerA.position.X
			dy := walkerB.position.Y - walkerA.position.Y

			ahead := dx*walkerA.heading.X + dy*walkerA.heading.Y
			lateral := dx*walkerA.heading.Y - dy*walkerA.heading.X

			distance := max(walkerA.distanceToNearestStudent, walkerB.distanceToNearestStudent)

			if ahead < 0 || ahead >= distance ||
				math.Abs(lateral) > diningAisleTolerance ||
				!e.dining.pathHasNotObstacle(walkerA.position, walkerB.position, bodyRadius) {
				continue
			}

			if ahead < walkerA.distanceToNearestStudent {
				walkerA.nearestWalker, walkerA.distanceToNearestStudent = j, ahead
			}

			if ahead < walkerB.distanceToNearestStudent {
				walkerB.nearestWalker, walkerB.distanceToNearestStudent = i, ahead
			}
		}
	}

	// Both students must see each other as their nearest oncoming walker.
	for i, walker := range walkers {
		if j := walker.nearestWalker; j > i && walkers[j].nearestWalker == i {
			other := walkers[j]
			e.startAisleAvoidance(walker, other.id)
			e.startAisleAvoidance(other, walker.id)
		}
	}
}

func (e *engine) startAisleAvoidance(walker aisleAvoidanceCandidate, partnerID int) {
	state := e.aisleAvoidanceByStudentID[walker.id]
	state.partnerID = partnerID
	state.heading = walker.heading
	e.aisleAvoidanceByStudentID[walker.id] = state
}

func (e *engine) advanceAisleAvoidance(world *environment.Environment, dt time.Duration) {
	maxStep := world.Settings.WalkingSpeed * dt.Seconds() / 2

	for id, state := range e.aisleAvoidanceByStudentID {
		student := world.StudentsByID[id]
		heading := diningWalkHeading(world, student)

		if heading == (agents.Vector{}) {
			delete(e.aisleAvoidanceByStudentID, id)
			continue
		}

		var target agents.Vector
		if other := world.StudentsByID[state.partnerID]; other != nil {
			otherHeading := diningWalkHeading(world, other)

			dx := other.Position.X - student.Position.X
			dy := other.Position.Y - student.Position.Y

			ahead := dx*state.heading.X + dy*state.heading.Y
			lateral := dx*state.heading.Y - dy*state.heading.X

			if ahead >= -diningPassingGap && math.Abs(lateral) <= diningAisleTolerance &&
				heading.X*state.heading.X+heading.Y*state.heading.Y > 0.98 &&
				otherHeading.X*state.heading.X+otherHeading.Y*state.heading.Y < -0.98 {

				target = agents.Vector{X: state.heading.Y * aisleAvoidanceDistance, Y: -state.heading.X * aisleAvoidanceDistance}
			} else {
				state.partnerID = 0
			}
		} else {
			state.partnerID = 0
		}

		dx := target.X - state.offset.X
		dy := target.Y - state.offset.Y

		if distance := math.Hypot(dx, dy); distance > maxStep {
			scale := maxStep / distance
			state.offset.X += dx * scale
			state.offset.Y += dy * scale
		} else {
			state.offset = target
		}

		if state.partnerID == 0 && state.offset == (agents.Vector{}) {
			delete(e.aisleAvoidanceByStudentID, id)
		} else {
			e.aisleAvoidanceByStudentID[id] = state
		}
	}
}

func (e *engine) getStudentRenderPosition(student *agents.StudentState) agents.Point {
	position := student.DrawPosition()
	offset := e.aisleAvoidanceByStudentID[student.Student.ID].offset

	return agents.Point{X: position.X + offset.X, Y: position.Y + offset.Y}
}
