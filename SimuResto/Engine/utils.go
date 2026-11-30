package engine

import (
	"math"

	agents "simuresto/SimuResto/Agents"
)

// closestPointOnRoute finds the point on the route nearest to from.
func closestPointOnRoute(route []agents.Point, currPoint agents.Point) (nearestPoint agents.Point, distanceAlongRoute float64, routeDirection agents.Vector, segmentStartIndex int) {
	nearestDistance := math.Inf(1)
	walkedLength := 0.0

	for i := 0; i+1 < len(route); i++ {
		segmentStart, segmentEnd := route[i], route[i+1]
		dx, dy := segmentEnd.X-segmentStart.X, segmentEnd.Y-segmentStart.Y
		segmentLength := math.Hypot(dx, dy)
		if segmentLength == 0 {
			continue
		}

		fraction := max(0, min(1, ((currPoint.X-segmentStart.X)*dx+(currPoint.Y-segmentStart.Y)*dy)/(segmentLength*segmentLength)))
		x, y := segmentStart.X+fraction*dx, segmentStart.Y+fraction*dy

		if distance := math.Hypot(currPoint.X-x, currPoint.Y-y); distance < nearestDistance {
			nearestDistance = distance
			nearestPoint = agents.Point{X: x, Y: y}
			distanceAlongRoute = walkedLength + fraction*segmentLength
			routeDirection = agents.Vector{X: dx / segmentLength, Y: dy / segmentLength}
			segmentStartIndex = i
		}
		walkedLength += segmentLength
	}
	return nearestPoint, distanceAlongRoute, routeDirection, segmentStartIndex
}
