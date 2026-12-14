package engine

import (
	"time"

	agents "simuresto/SimuResto/Agents"
	environment "simuresto/SimuResto/Environment"
)

// CounterNames lists the counters in the order of MealSummary.AverageWait.
var CounterNames = [...]string{"Starter 1", "Starter 2", "Fruit", "Main", "Cashier"}

// MealSummary is the result of one meal, lunch or dinner.
type MealSummary struct {
	Name            string
	Arrived         int // students who came in during this meal
	Completed       int
	Abandoned       int
	Unfinished      int // still in the restaurant when the simulation stopped
	AbandonmentRate float64
	MealsServed     int // payments made
	AverageWait     [len(CounterNames)]time.Duration
}

func countersOf(s environment.Statistics) [len(CounterNames)]environment.CounterStatistics {
	return [...]environment.CounterStatistics{
		s.StarterCounters[0], s.StarterCounters[1], s.StarterCounters[environment.Starter3CounterIndex],
		s.MainCounter, s.CashierCounter,
	}
}

// mealSummaries splits the finished simulation into lunch and dinner. Students are told apart by the time
// they arrived. The counters only add up over the whole day, so the lunch share is the copy taken when
// dinner opened, and the dinner share is what was added after that.
func (g *Game) mealSummaries() [2]MealSummary {
	settings := g.snapshot.Settings
	meals := [2]MealSummary{{Name: "Lunch"}, {Name: "Dinner"}}

	for _, student := range g.snapshot.Students {
		if student.Status == agents.Scheduled {
			continue
		}
		meal := &meals[0]
		if settings.StartTime+student.Student.ArrivalTime >= settings.DinnerArrivals.Start {
			meal = &meals[1]
		}
		meal.Arrived++
		switch student.Status {
		case agents.Finished:
			meal.Completed++
		case agents.Abandoned:
			meal.Abandoned++
		default:
			meal.Unfinished++
		}
	}

	var lunch, dinner [len(CounterNames)]environment.CounterStatistics
	total := countersOf(g.snapshot.Statistics)
	switch {
	case g.markTaken:
		lunch = countersOf(g.lunchMark)
		for i := range total {
			dinner[i] = total[i]
			dinner[i].StudentsServed -= lunch[i].StudentsServed
			dinner[i].TotalWaitTime -= lunch[i].TotalWaitTime
		}
	case settings.StartTime >= settings.Dinner.Open:
		dinner = total // the run started after lunch
	default:
		lunch = total // the run stopped before dinner opened
	}

	for i, counters := range [2][len(CounterNames)]environment.CounterStatistics{lunch, dinner} {
		meal := &meals[i]
		meal.MealsServed = counters[len(counters)-1].StudentsServed
		for c, counter := range counters {
			if counter.StudentsServed > 0 {
				meal.AverageWait[c] = counter.TotalWaitTime / time.Duration(counter.StudentsServed)
			}
		}
		if meal.Arrived > 0 {
			meal.AbandonmentRate = float64(meal.Abandoned) / float64(meal.Arrived)
		}
	}
	return meals
}
