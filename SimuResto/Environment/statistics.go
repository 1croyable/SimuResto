package environment

import "time"

type CounterStatistics struct {
	StudentsServed   int
	DishesCollected  int
	TotalWaitTime    time.Duration
	TotalServiceTime time.Duration
	MaxWaitTime      time.Duration
}

// Global
type Statistics struct {
	StarterCounters [StarterCounterCount]CounterStatistics
	MainCounter     CounterStatistics
	CashierCounter  CounterStatistics

	MaxQueueLength int

	CookRestockTime time.Duration
	RestockBatches  int

	ErrandsGivenUp int // Water or sauce a student wanted but gave up on (out of stock or queues too long).

	SauceRestocks  int           // Times the cook refilled the sauce.
	OutOfStockTime time.Duration // Total time a limited station (the sauce) was empty.
}
