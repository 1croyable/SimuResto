package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	agents "simuresto/SimuResto/Agents"
	randomness "simuresto/SimuResto/Agents/Randomness"
	engine "simuresto/SimuResto/Engine"
	environment "simuresto/SimuResto/Environment"
)

const (
	stepSize       = 100 * time.Millisecond // simulated time per Step
	checkEvery     = 100                    // steps between "all done" checks
	runsPerSetting = 3                      // repetitions for each parameter setting
	studentCount   = 1000                   // students per day (lunch and dinner together)
	maxCashiers    = 2                      // most cashiers a day can have
	leadIn         = 30 * time.Minute       // empty time simulated before a service opens
	outputFile     = "results.csv"          // CSV written by -batch
)

var (
	batchMode    = flag.Bool("batch", false, "run headless simulations and write a CSV")
	runsFlag     = flag.Int("runs", runsPerSetting, "repetitions per setting (with -batch)")
	studentsFlag = flag.String("students", strconv.Itoa(studentCount), "students per day, e.g. 1000 or 500,1000,2000 (with -batch)")
	stepFlag     = flag.Duration("step", stepSize, "simulated time per step (with -batch)")
	cashiersFlag = flag.String("cashiers", "1,2", "cashier counts to compare, e.g. 1,2 or 2 (with -batch)")
	mealFlag     = flag.String("meal", "both", "lunch, dinner or both (with -batch)")
	serviceFlag  = flag.String("service", "", "main course service times to compare, e.g. 1s,2s,3s (default: the simulation default, with -batch)")
	paymentFlag  = flag.String("payment", "", "payment times to compare, e.g. 2s,4s (default: the simulation default, with -batch)")
	restockFlag  = flag.String("restock", "", "cook restock times to compare, e.g. 5s,10s (default: the simulation default, with -batch)")
	priceFlag    = flag.String("price", "", "meal prices (EUR) to compare, e.g. 3.3,1 (default: the simulation default, with -batch)")
	outFlag      = flag.String("out", outputFile, "output CSV file (with -batch)")
)

func runBatchFromFlags() {
	if *runsFlag < 1 || *stepFlag <= 0 {
		log.Fatal("-runs must be at least 1, -step must be positive")
	}
	studentList, err := parseStudents(*studentsFlag)
	if err != nil {
		log.Fatal(err)
	}
	counts, err := parseCashiers(*cashiersFlag)
	if err != nil {
		log.Fatal(err)
	}
	meals, err := parseMeals(*mealFlag)
	if err != nil {
		log.Fatal(err)
	}
	defaults := environment.DefaultSettings()
	services, err := parseDurations(*serviceFlag, defaults.ServiceTime)
	if err != nil {
		log.Fatal(err)
	}
	payments, err := parseDurations(*paymentFlag, defaults.PaymentTime)
	if err != nil {
		log.Fatal(err)
	}
	restocks, err := parseDurations(*restockFlag, defaults.RestockDuration)
	if err != nil {
		log.Fatal(err)
	}
	prices, err := parsePrices(*priceFlag, defaults.MealPrice)
	if err != nil {
		log.Fatal(err)
	}
	runBatch(*runsFlag, studentList, counts, meals, services, payments, restocks, prices, *stepFlag, *outFlag)
}

func parseStudents(list string) ([]int, error) {
	var counts []int
	for _, part := range strings.Split(list, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 1 {
			return nil, fmt.Errorf("invalid student count %q (must be a whole number, at least 1)", part)
		}
		counts = append(counts, n)
	}
	return counts, nil
}

func parseCashiers(list string) ([]int, error) {
	var counts []int
	for _, part := range strings.Split(list, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 1 || n > maxCashiers {
			return nil, fmt.Errorf("invalid cashier count %q (must be 1 to %d)", part, maxCashiers)
		}
		counts = append(counts, n)
	}
	return counts, nil
}

func parseDurations(list string, def time.Duration) ([]time.Duration, error) {
	if strings.TrimSpace(list) == "" {
		return []time.Duration{def}, nil
	}
	var durations []time.Duration
	for _, part := range strings.Split(list, ",") {
		d, err := time.ParseDuration(strings.TrimSpace(part))
		if err != nil || d <= 0 {
			return nil, fmt.Errorf("invalid duration %q (use a positive value with a unit, e.g. 2s)", part)
		}
		durations = append(durations, d)
	}
	return durations, nil
}

func parsePrices(list string, def float64) ([]float64, error) {
	if strings.TrimSpace(list) == "" {
		return []float64{def}, nil
	}
	var prices []float64
	for _, part := range strings.Split(list, ",") {
		p, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || (math.Abs(p-randomness.ReducedMealPrice) > 1e-9 && math.Abs(p-randomness.ReferenceMealPrice) > 1e-9) {
			return nil, fmt.Errorf("invalid meal price %q (must be 1 or 3.3)", part)
		}
		prices = append(prices, p)
	}
	return prices, nil
}

func parseMeals(name string) ([]string, error) {
	switch name {
	case "lunch", "dinner":
		return []string{name}, nil
	case "both":
		return []string{"lunch", "dinner"}, nil
	}
	return nil, fmt.Errorf("invalid meal %q (must be lunch, dinner or both)", name)
}

func configure(settings *environment.Settings, meal string, students int) time.Duration {
	settings.EndTime = 24 * time.Hour
	dinnerStudents := int(math.Round(float64(students) * settings.DinnerShare))
	if meal == "lunch" {
		settings.StudentCount = students - dinnerStudents
		settings.DinnerShare = 0
		settings.StartTime = settings.Lunch.Open - leadIn
		return settings.Lunch.Close
	}
	settings.StudentCount = dinnerStudents
	settings.DinnerShare = 1
	settings.StartTime = settings.Dinner.Open - leadIn
	return settings.Dinner.Close
}

func runOne(settings environment.Settings, closeClock, dt time.Duration) (engine.Snapshot, time.Duration) {
	world := environment.New(settings)
	game := engine.NewGame(world)
	defer game.Close()

	closeAt := closeClock - settings.StartTime
	limit := closeAt + time.Hour // safety cap: stop even if a student never finishes

	for step := 0; world.TimePassed < limit; step++ {
		game.Step(dt)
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

type job struct {
	students int // students per day (lunch and dinner together)
	meal     string
	cashiers int
	service  time.Duration // main course service time
	payment  time.Duration // payment time at the cashier
	restock  time.Duration // time the cook needs to refill one dish
	price    float64       // meal price in EUR (1 or 3.3)
	run      int
}

type result struct {
	job     job
	snap    engine.Snapshot
	elapsed time.Duration
}

func runBatch(runs int, studentCounts []int, cashierCounts []int, meals []string, services, payments, restocks []time.Duration, prices []float64, dt time.Duration, out string) {
	var jobs []job
	for _, students := range studentCounts {
		for _, meal := range meals {
			for _, cashiers := range cashierCounts {
				for _, service := range services {
					for _, payment := range payments {
						for _, restock := range restocks {
							for _, price := range prices {
								for run := 1; run <= runs; run++ {
									jobs = append(jobs, job{students: students, meal: meal, cashiers: cashiers, service: service, payment: payment, restock: restock, price: price, run: run})
								}
							}
						}
					}
				}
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
			settings.Lunch.SecondCashier = j.cashiers == 2
			settings.Dinner.SecondCashier = j.cashiers == 2
			settings.ServiceTime = j.service
			settings.PaymentTime = j.payment
			settings.RestockDuration = j.restock
			settings.MealPrice = j.price
			closeClock := configure(&settings, j.meal, j.students)

			snap, elapsed := runOne(settings, closeClock, dt)
			// each goroutine writes only its own index, so no lock is needed
			results[i] = result{job: j, snap: snap, elapsed: elapsed}
			fmt.Printf("students=%d %s cashiers=%d service=%s payment=%s restock=%s price=%.1f run=%d done\n", j.students, j.meal, j.cashiers, j.service, j.payment, j.restock, j.price, j.run)
		}()
	}
	wg.Wait() // block until every run has finished

	file, err := os.Create(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()

	w := csv.NewWriter(file)
	defer w.Flush()
	w.Write([]string{
		"day_students", "meal", "cashiers", "service_s", "payment_s", "restock_s", "price_eur", "run", "students", "duration_min", "completed", "abandoned",
		"abandon_rate", "avg_wait_s", "avg_wait_starter1_s", "avg_wait_starter2_s",
		"avg_wait_main_s", "avg_wait_cashier_s", "max_wait_main_s", "max_wait_cashier_s",
		"max_queue", "meals_per_min", "util_cook_pct", "util_cashier_pct",
	})

	for _, r := range results {
		m := r.snap.Metrics
		w.Write([]string{
			fmt.Sprint(r.job.students),
			r.job.meal,
			fmt.Sprint(r.job.cashiers),
			fmt.Sprintf("%.1f", r.job.service.Seconds()),
			fmt.Sprintf("%.1f", r.job.payment.Seconds()),
			fmt.Sprintf("%.1f", r.job.restock.Seconds()),
			fmt.Sprintf("%.2f", r.job.price),
			fmt.Sprint(r.job.run),
			fmt.Sprint(m.TotalStudents),
			fmt.Sprintf("%.1f", r.elapsed.Minutes()),
			fmt.Sprint(m.Completed),
			fmt.Sprint(m.Abandoned),
			fmt.Sprintf("%.3f", m.AbandonmentRate),
			fmt.Sprintf("%.1f", m.AverageServiceWait.Seconds()),
			fmt.Sprintf("%.1f", m.AverageWaitByCounter["Starter 1"].Seconds()),
			fmt.Sprintf("%.1f", m.AverageWaitByCounter["Starter 2"].Seconds()),
			fmt.Sprintf("%.1f", m.AverageWaitByCounter["Main"].Seconds()),
			fmt.Sprintf("%.1f", m.AverageWaitByCounter["Cashier"].Seconds()),
			fmt.Sprintf("%.1f", m.MaxWaitByCounter["Main"].Seconds()),
			fmt.Sprintf("%.1f", m.MaxWaitByCounter["Cashier"].Seconds()),
			fmt.Sprint(m.MaxQueueLength),
			fmt.Sprintf("%.2f", m.MealsPerMinute),
			fmt.Sprintf("%.1f", m.StaffUtilization[agents.Server]),
			fmt.Sprintf("%.1f", m.StaffUtilization[agents.Cashier]/float64(r.job.cashiers)),
		})
	}
}
