package agents

import "time"

func (staff *StaffState) decideRestock(obs RestockObservation, elapsed time.Duration) StaffDecision {
	decision := StaffDecision{}
	if !obs.Active && staff.StudentID != 0 {
		return decision // Finish serving the main course before taking a refill job.
	}

	// New job: choose it. The cook first walks to the kitchen or the station,
	// so the job time only starts on a later decision, once there.
	if !obs.Active {
		if len(obs.Options) == 0 {
			return decision
		}
		decision.RestockJob = chooseRestockJob(obs.Options)
		if decision.RestockJob.Duration <= 0 {
			return StaffDecision{}
		}
		decision.Restocking = true
		decision.RemainingTime = decision.RestockJob.Duration
		return decision
	}

	// Job in progress: count the time spent on it.
	decision.RestockJob = obs.Job
	remaining := obs.RemainingTime
	if remaining <= 0 {
		remaining = obs.Duration // The previous dish batch was delivered; prepare another one.
	}
	decision.Restocking = true

	if elapsed < 0 {
		elapsed = 0
	}
	decision.BusyTime = min(elapsed, remaining)
	decision.RemainingTime = remaining - decision.BusyTime
	decision.RestockCompleted = decision.RemainingTime <= 0
	return decision
}

// chooseRestockJob refills sold-out dishes first (ordered by counter and menu), then the sauce.
func chooseRestockJob(options []RestockOption) RestockOption {
	for _, option := range options {
		if !option.IsStation {
			return option
		}
	}
	return options[0]
}
