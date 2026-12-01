package environment

import (
	"time"

	agents "simuresto/SimuResto/Agents"
	model "simuresto/SimuResto/Shared/Model"
)

// Station is a self-service point in the dining room: a water fountain or the sauce.
// Students queue in front of it and serve themselves one at a time.
//
// A station stands against a wall: the first student of the queue stands half a tile above
// the middle of its region, and the queue grows from there in the direction QueueDir.
type Station struct {
	Kind     agents.StationKind
	Region   Region
	QueueDir agents.Vector // Unit vector, e.g. {X: 1} to the right or {Y: -1} upwards.
	Queue    *model.Queue

	Limited  bool // Only a limited station uses Portions and can run out.
	Portions int

	FreeAt    time.Duration // Simulation time when the last pickup ended.
	Served    int           // Students served so far.
	VisitTime time.Duration // Total time from joining the queue to being served, over all served students.
	Refilling bool          // The cook is refilling it: students wait, the cook has priority.
}

// Available reports whether a student can still be served here.
func (s *Station) Available() bool {
	return !s.Limited || s.Portions > 0
}

// PickupTime is the time one student needs to serve themselves.
func (s *Station) PickupTime() time.Duration {
	if s.Kind == agents.Water {
		return WaterPickupTime
	}
	return SaucePickupTime
}

// Head is where the first student of the queue stands.
func (s *Station) Head() agents.Point {
	return agents.Point{X: float64(s.Region.X + s.Region.Width/2), Y: float64(s.Region.Y) - Tile/2}
}

// Slot is where the index-th student of the queue stands.
func (s *Station) Slot(index int, spacing float64) agents.Point {
	head := s.Head()
	return agents.Point{
		X: head.X + float64(index)*spacing*s.QueueDir.X,
		Y: head.Y + float64(index)*spacing*s.QueueDir.Y,
	}
}

// initStations creates the queue and the stock of each station placed in New.
func (w *Environment) initStations() {
	for i := range w.Stations {
		station := &w.Stations[i]
		station.Queue, _ = model.NewQueue(w.Settings.StationCapacity)
		if station.Kind == agents.Sauce {
			station.Limited = true
			station.Portions = w.Settings.SaucePortions
		}
	}
}

// stationRefillOptions lists the limited stations the cook should refill:
// at or below the threshold, and not already full (otherwise the cook would go there again and again).
func (w *Environment) stationRefillOptions() []agents.RestockOption {
	var options []agents.RestockOption
	for i := range w.Stations {
		station := &w.Stations[i]
		if station.Limited && station.Portions <= w.Settings.SauceRestockThreshold &&
			station.Portions < w.Settings.SaucePortions {
			options = append(options, agents.RestockOption{
				IsStation:    true,
				StationIndex: i,
				Duration:     w.Settings.SauceRefillTime,
			})
		}
	}
	return options
}

// RefillStation brings a limited station back to its full stock and lets students use it again.
func (w *Environment) RefillStation(index int) {
	station := &w.Stations[index]
	station.Portions = w.Settings.SaucePortions
	station.Refilling = false
	station.FreeAt = w.TimePassed // The next pickup starts after the refill.
}
