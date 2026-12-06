package agents

import "math"

type StationView struct {
	Kind     StationKind
	Head     Point // Where the first student of the queue stands.
	QueueLen int
	Open     bool // False when the station is out of stock or its queue is full.
}

func (data StudentData) NewErrands() []StationKind {
	var errands []StationKind
	if data.WantsWater {
		errands = append(errands, Water)
	}
	if data.WantsSauce {
		errands = append(errands, Sauce)
	}
	return errands
}

func (studentStatus *StudentState) chooseStation(stations []StationView, maxQueue int) int {
	best := -1
	bestDistance := math.Inf(1)
	for i, station := range stations {
		if !station.Open || station.QueueLen > maxQueue || !studentStatus.HasErrand(station.Kind) {
			continue
		}
		distance := math.Hypot(station.Head.X-studentStatus.Position.X, station.Head.Y-studentStatus.Position.Y)
		if best == -1 || station.QueueLen < stations[best].QueueLen ||
			(station.QueueLen == stations[best].QueueLen && distance < bestDistance) {
			best = i
			bestDistance = distance
		}
	}
	return best
}

func (studentStatus *StudentState) HasErrand(kind StationKind) bool {
	for _, errand := range studentStatus.Errands {
		if errand == kind {
			return true
		}
	}
	return false
}

func (studentStatus *StudentState) FinishErrand(kind StationKind) {
	for i, errand := range studentStatus.Errands {
		if errand == kind {
			studentStatus.Errands = append(studentStatus.Errands[:i], studentStatus.Errands[i+1:]...)
			return
		}
	}
}
