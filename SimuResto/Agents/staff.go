package agents

import (
	"math/rand/v2"
	"time"
)

type StaffData struct {
	ID          int
	Role        Role
	ServiceTime time.Duration // Time needed to serve one student.
}

// RestockOption is a refill job: a sold-out dish on a counter, or a station running low (the sauce).
type RestockOption struct {
	CounterIndex int
	DishID       string

	IsStation    bool
	StationIndex int

	Duration time.Duration // Time the job takes.
}

type RestockObservation struct {
	Active        bool
	Job           RestockOption // The job in progress when Active.
	RemainingTime time.Duration
	Duration      time.Duration // Time of one more dish batch.
	Options       []RestockOption
}

type StaffObservation struct {
	NextStudentID int // First waiting student; 0 if none.
	QueueLength   int
	Elapsed       time.Duration
	Open          bool
	Restock       *RestockObservation // when Restock != nil, we need to refill
}

type StaffDecision struct {
	AcceptedStudentID  int
	CompletedStudentID int
	BusyTime           time.Duration
	RemainingTime      time.Duration

	Restocking       bool
	RestockJob       RestockOption
	RestockCompleted bool
}

func (staff *StaffState) AdvanceService(dt time.Duration) time.Duration {
	busyTime := min(dt, staff.ServiceTimeLeft)
	staff.ServiceTimeLeft -= busyTime
	return busyTime
}

func (staff *StaffState) Decide(obs StaffObservation) StaffDecision {
	if obs.Restock != nil {
		return staff.decideRestock(*obs.Restock, obs.Elapsed)
	}
	decision := StaffDecision{
		RemainingTime: staff.ServiceTimeLeft,
	}

	studentID := staff.StudentID

	// Accept a new student only when idle and open.
	if studentID == 0 {
		if !obs.Open || obs.NextStudentID == 0 {
			return decision
		}

		studentID = obs.NextStudentID
		decision.AcceptedStudentID = studentID
		base := staff.Staff.ServiceTime
		variation := base / 4
		decision.RemainingTime = randomServiceTime(base-variation, base+variation)
	}

	elapsed := max(obs.Elapsed, 0)
	decision.BusyTime = min(elapsed, decision.RemainingTime)
	decision.RemainingTime -= decision.BusyTime

	if decision.RemainingTime <= 0 {
		decision.RemainingTime = 0
		decision.CompletedStudentID = studentID
	}

	return decision
}

func randomServiceTime(minimum, maximum time.Duration) time.Duration {
	return minimum + time.Duration(rand.Int64N(int64(maximum-minimum)+1))
}
