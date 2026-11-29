package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"runtime"
	"sync"
	"time"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"
	environment "simuresto/SimuResto/Environment"
)

const (
	stepSize       = 100 * time.Millisecond // simulated time per Step
	checkEvery     = 100                    // steps between "all done" checks
	runsPerSetting = 3                      // repetitions for each parameter setting
	studentCount   = 1000                   // students per day (lunch and dinner together)
	leadIn         = 30 * time.Minute       // empty time simulated before a service opens
	outputFile     = "results.csv"          // CSV written by -batch
)

// meals are simulated separately, so the empty afternoon is skipped.
var meals = []string{"lunch", "dinner"}

// configure restricts the settings to one meal and returns the clock time
// at which that meal closes.
func configure(settings *environment.Settings, meal string) time.Duration {
	dinnerStudents := int(math.Round(float64(studentCount) * settings.DinnerShare))
	if meal == "lunch" {
		settings.StudentCount = studentCount - dinnerStudents
		settings.DinnerShare = 0
		settings.StartTime = settings.Lunch.Open - leadIn
		return settings.Lunch.Close
	}
	settings.StudentCount = dinnerStudents
	settings.DinnerShare = 1
	settings.StartTime = settings.Dinner.Open - leadIn
	return settings.Dinner.Close
}

// runOne runs one headless simulation and returns the final snapshot and the simulated time elapsed.
func runOne(settings environment.Settings, closeClock time.Duration) (engine.Snapshot, time.Duration) {
	world := environment.New(settings)
	game := engine.NewGame(world)
	defer game.Close()

	closeAt := closeClock - settings.StartTime
	limit := closeAt + time.Hour // safety cap: stop even if a student never finishes

	for step := 0; world.TimePassed < limit; step++ {
		game.Step(stepSize)
		// check only after closing: students are created when they arrive, so earlier the list can look finished
		if world.TimePassed >= closeAt && step%checkEvery == 0 && allDone(game) {
			break
		}
	}
	if !allDone(game) {
		fmt.Fprintln(os.Stderr, "warning: run hit the safety cap with unfinished students")
	}
	return game.Snapshot(), world.TimePassed
}

// allDone reports whether every student has finished or abandoned.
func allDone(game *engine.Game) bool {
	students := game.Snapshot().Students
	if len(students) == 0 {
		return false
	}
	for i := range students {
		s := students[i].Status
		if s != agents.Finished && s != agents.Abandoned {
			return false
		}
	}
	return true
}

// job is one simulation run: a meal, a parameter setting and the repetition number.
type job struct {
	meal     string
	cashiers int
	run      int
}

// result keeps the outcome of one job so it can be written to the CSV later.
type result struct {
	job     job
	snap    engine.Snapshot
	elapsed time.Duration
}

// runBatch runs every job in parallel (at most one per CPU core)
// and writes one CSV row per run.
func runBatch() {
	var jobs []job
	for _, meal := range meals {
		for _, cashiers := range []int{1, 2} {
			for run := 1; run <= runsPerSetting; run++ {
				jobs = append(jobs, job{meal: meal, cashiers: cashiers, run: run})
			}
		}
	}

	results := make([]result, len(jobs))
	slots := make(chan struct{}, runtime.NumCPU()) // limits how many runs execute at once
	var wg sync.WaitGroup

	for i, j := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}        // take a free slot, wait if all are busy
			defer func() { <-slots }() // give the slot back when finished

			settings := environment.DefaultSettings()
			settings.Cashiers = j.cashiers
			closeClock := configure(&settings, j.meal)

			snap, elapsed := runOne(settings, closeClock)
			// each goroutine writes only its own index, so no lock is needed
			results[i] = result{job: j, snap: snap, elapsed: elapsed}
			fmt.Printf("%s cashiers=%d run=%d done\n", j.meal, j.cashiers, j.run)
		}()
	}
	wg.Wait() // block until every run has finished

	file, err := os.Create(outputFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()

	w := csv.NewWriter(file)
	defer w.Flush()
	w.Write([]string{
		"meal", "cashiers", "run", "students", "duration_min", "completed", "abandoned",
		"abandon_rate", "avg_wait_s", "max_wait_main_s", "max_wait_cashier_s",
		"max_queue", "meals_per_min", "util_cook_pct", "util_cashier_pct",
	})

	for _, r := range results {
		m := r.snap.Metrics
		w.Write([]string{
			r.job.meal,
			fmt.Sprint(r.job.cashiers),
			fmt.Sprint(r.job.run),
			fmt.Sprint(m.TotalStudents),
			fmt.Sprintf("%.1f", r.elapsed.Minutes()),
			fmt.Sprint(m.Completed),
			fmt.Sprint(m.Abandoned),
			fmt.Sprintf("%.3f", m.AbandonmentRate),
			fmt.Sprintf("%.1f", m.AverageServiceWait.Seconds()),
			fmt.Sprintf("%.1f", m.MaxWaitByCounter["Main"].Seconds()),
			fmt.Sprintf("%.1f", m.MaxWaitByCounter["Cashier"].Seconds()),
			fmt.Sprint(m.MaxQueueLength),
			fmt.Sprintf("%.2f", m.MealsPerMinute),
			fmt.Sprintf("%.1f", m.StaffUtilization[agents.Server]),
			fmt.Sprintf("%.1f", m.StaffUtilization[agents.Cashier]/float64(r.job.cashiers)),
		})
	}
}
