package environment

import (
	"time"

	agents "simuresto/SimuResto/Agents"
	model "simuresto/SimuResto/Shared/Model"
)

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

func (s *Station) Available() bool {
	return !s.Limited || s.Portions > 0
}

func (s *Station) PickupTime() time.Duration {
	if s.Kind == agents.Water {
		return WaterPickupTime
	}
	return SaucePickupTime
}

func (s *Station) Head() agents.Point {
	return agents.Point{X: float64(s.Region.X + s.Region.Width/2), Y: float64(s.Region.Y) - Tile/2}
}

func (s *Station) Slot(index int, spacing float64) agents.Point {
	head := s.Head()
	return agents.Point{
		X: head.X + float64(index)*spacing*s.QueueDir.X,
		Y: head.Y + float64(index)*spacing*s.QueueDir.Y,
	}
}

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

func (w *Environment) RefillStation(index int) {
	station := &w.Stations[index]
	station.Portions = w.Settings.SaucePortions
	station.Refilling = false
	station.FreeAt = w.TimePassed // The next pickup starts after the refill.
}
