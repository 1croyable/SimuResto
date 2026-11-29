package agents

import "time"

type Point struct {
	X, Y float64
}

type Vector = Point

// StudentState holds properties that change during a simulation.
type StudentState struct {
	Student  StudentData
	Position Point

	NextWaypoint int
	Target       StudentTarget

	Status            StudentStatus
	Meal              Meal
	DiningTime        time.Duration
	RemainingDining   time.Duration
	SeatID            int // Zero until a seat is assigned.
	DiningNode        int // Node at the end of the current approach or waiting segment.
	DiningRoute       []Point
	CounterReleasedAt time.Duration // Simulated time when the student last left a service counter.

	// PositionAlongRoute is measured along the student's route from its start, in pixels
	PositionAlongRoute float64
	QueueWait          time.Duration
	OrderedDishID      string

	RemainingStarterPickup time.Duration

	PlannedStarterIDs []string

	CashierIndex int // 0 lower cahier, 1 upper

	RetrySauce           bool
	RemainingSaucePickup time.Duration

	AbandonRoute []Point

	MemberBody *MemberBody
}

func (studentStatus *StudentState) DrawPosition() Point {
	if studentStatus.MemberBody != nil {
		return studentStatus.MemberBody.Position
	}
	return studentStatus.Position
}

type StaffState struct {
	StudentID       int
	Staff           StaffData
	Position        Point
	ServiceTimeLeft time.Duration
	ServiceDuration time.Duration
}

func CarriesTray(status StudentStatus, target StudentTarget, meal Meal) bool {
	switch {
	case !meal.HasFood():
		return false
	case status == Dining, status == Abandoned:
		return false
	case status == Walking && target == TargetExit:
		return false
	}
	return true
}

func SeatedFacing(status StudentStatus, seatID int, seatFacings []Vector) (facing Vector, seated bool) {
	facing = Vector{}
	seated = false

	if status != Dining || seatID <= 0 || seatID > len(seatFacings) {
		return facing, seated
	}

	facing = seatFacings[seatID-1]

	return facing, true
}
