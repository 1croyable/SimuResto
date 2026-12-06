package engine

import (
	"math"

	agents "simuresto/SimuResto/Agents"
	environment "simuresto/SimuResto/Environment"
)

func buildAbandonLane(world *environment.Environment) []agents.Point {
	path := append([]agents.Point(nil), world.Starter1Route...)
	path = append(path, world.Starter2Route...)
	path = append(path, world.MainRoute...)

	if len(world.Checkout2Route) > 0 {
		path = append(path, world.Checkout2Route[0])
	}
	if len(path) < 2 {
		return nil
	}

	gap := world.Settings.QueueSpacing
	normals := make([]agents.Vector, len(path)-1)

	for i := range normals {
		dx := path[i+1].X - path[i].X
		dy := path[i+1].Y - path[i].Y
		length := math.Hypot(dx, dy)
		if length == 0 {
			return nil
		}
		normals[i] = agents.Vector{X: dy / length, Y: -dx / length}
	}

	lane := make([]agents.Point, 0, len(path)+1)
	for i := len(path) - 1; i >= 0; i-- {
		n := normals[min(i, len(normals)-1)]

		if i > 0 && i < len(path)-1 {
			a, b := normals[i-1], normals[i]
			d := 1 + a.X*b.X + a.Y*b.Y
			if d > 0.0001 {
				n = agents.Vector{
					X: (a.X + b.X) / d,
					Y: (a.Y + b.Y) / d,
				}
			}
		}

		lane = append(lane, agents.Point{
			X: path[i].X + gap*n.X,
			Y: path[i].Y + gap*n.Y,
		})
	}

	// Leave the visible screen along the street.
	return append(lane, agents.Point{
		X: float64(environment.Width) + 20,
		Y: lane[len(lane)-1].Y,
	})
}

func (e *engine) exitRouteViaAbandonLane(position agents.Point) []agents.Point {
	if len(e.abandonLane) < 2 {
		return nil
	}

	start, _, _, segmentStartIndex := closestPointOnRoute(e.abandonLane, position)
	return append([]agents.Point{start}, e.abandonLane[segmentStartIndex+1:]...)
}

func (e *engine) abandonStudent(world *environment.Environment, student *agents.StudentState) {
	restoreReservedStarters(world, student)

	student.AbandonRoute = e.exitRouteViaAbandonLane(student.Position)
	student.NextWaypoint = 0
	student.Status = agents.Abandoned

	world.Queue.Remove(student.Student.ID)
}
