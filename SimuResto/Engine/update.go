package engine

import (
	"math"
	"time"

	agents "simuresto/SimuResto/Agents"
	environment "simuresto/SimuResto/Environment"
)

// stores temporary information needed during one simulation step
type queueTick struct {
	route []agents.Point

	mainEnd int

	starterPositions     [environment.StarterCounterCount][environment.StarterBasketCount]float64
	starterQueuePosition float64
	mainPosition         float64
	checkoutForkPosition float64
	doorPosition         float64

	foodCounterFreeAt    time.Duration
	cookRestocking       bool
	paymentCounterFreeAt [2]time.Duration

	dt time.Duration
}

func (engine *engine) advanceQueue(world *environment.Environment, dt time.Duration, cookRestocking bool) {
	if world.Queue == nil || dt <= 0 {
		return
	}

	// The common FIFO line ends at the first point of the upper checkout branch.
	if len(world.Checkout2Route) == 0 {
		return
	}
	fork := world.Checkout2Route[0]
	route := append([]agents.Point(nil), world.Starter1Route...)
	route = append(route, world.Starter2Route...)
	route = append(route, world.FruitPickup)
	route = append(route, world.MainRoute...)
	route = append(route, fork)

	q := queueTick{
		route: route,
		dt:    dt,
	}

	q.cookRestocking = cookRestocking
	q.doorPosition = routeLength(world.Starter1Route[:environment.Starter1DoorIndex+1])

	starter1End := len(world.Starter1Route)
	starter2End := starter1End + len(world.Starter2Route)
	q.starterQueuePosition = routeLength(route[:starter1End-environment.StarterBasketCount])

	for basket := range environment.StarterBasketCount {
		basketsAfter := environment.StarterBasketCount - 1 - basket
		q.starterPositions[0][basket] = routeLength(route[:starter1End-basketsAfter])
		q.starterPositions[1][basket] = routeLength(route[:starter2End-basketsAfter])
	}

	q.starterPositions[environment.Starter3CounterIndex][0] = routeLength(route[:starter2End+1])
	q.mainEnd = starter2End + 1 + len(world.MainRoute)
	q.mainPosition = routeLength(route[:q.mainEnd])
	q.checkoutForkPosition = routeLength(route)

	personAheadPosition := q.checkoutForkPosition + world.Settings.QueueSpacing

	var personAhead *agents.StudentState

	peopleAhead := 0

	engine.countGroupMember(world)

	queueTimeLeft := engine.advanceCompanionWalkers(world, dt, queueJumpLimitDistance(world))

	// calculate one by one from the front
	for _, id := range world.Queue.IDs() {
		student := world.StudentsByID[id]
		remainingTime := min(dt, world.TimePassed-student.Student.ArrivalTime)
		if timeLeft, ok := queueTimeLeft[id]; ok {
			remainingTime = timeLeft
		}
		leftQueue := false

		for remainingTime > 0 {
			switch student.Status {

			case agents.Walking, agents.WaitingForFood, agents.WaitingForPayment:
				if student.Target == agents.TargetQueueSlot {
					remainingTime = walkIntoQueueSlot(world, student, remainingTime)
				} else if student.Target == agents.TargetCashier && student.CashierIndex >= 0 {
					leftQueue = engine.advanceAssignedCashier(world, student, id, &q, &remainingTime)
				} else {
					gap := world.Settings.QueueSpacing

					if personAhead != nil {
						gap = engine.queueGap(world, personAhead, student)
					}

					leftQueue = engine.advanceTowardCounter(world, student, id, &q, &remainingTime, personAheadPosition-gap, peopleAhead)
				}

			case agents.Serving:
				advanceFoodService(world, student, &q, &remainingTime)

			case agents.Paying:
				leftQueue = engine.advancePayment(world, student, id, &q, &remainingTime)

			default:
				remainingTime = 0
			}
		}

		if !leftQueue {
			// A dispatched student leaves the common waiting line, but still
			// blocks the fork until sufficiently far along their branch.
			if student.Target == agents.TargetCashier && student.CashierIndex >= 0 {
				if student.PositionAlongRoute < q.checkoutForkPosition+world.Settings.QueueSpacing {
					personAheadPosition = student.PositionAlongRoute
					personAhead = student
					peopleAhead++
				}
			} else {
				personAheadPosition = student.PositionAlongRoute
				personAhead = student
				peopleAhead++
			}
		}
	}
}

func findAvailableCashier(world *environment.Environment, tickInfo *queueTick) (int, time.Duration) {
	selected := -1
	var freeAt time.Duration

	for i := range world.ActiveCashiers() {
		if world.Cashiers[i].StudentID != 0 || isThisCashierReserved(world, i) {
			continue
		}

		if selected == -1 || tickInfo.paymentCounterFreeAt[i] < freeAt {
			selected = i
			freeAt = tickInfo.paymentCounterFreeAt[i]
		}
	}

	return selected, freeAt
}

func isThisCashierReserved(world *environment.Environment, cashierIndex int) bool {
	for _, id := range world.Queue.IDs() {
		student := world.StudentsByID[id]
		if student.Target == agents.TargetCashier && student.CashierIndex == cashierIndex {
			return true
		}
	}
	return false
}

// Follow the selected checkout branch, then start payment only after arrival.
func (engine *engine) advanceAssignedCashier(
	world *environment.Environment,
	student *agents.StudentState,
	id int,
	tickInfo *queueTick,
	remainingTime *time.Duration,
) bool {
	i := student.CashierIndex
	if i < 0 || i >= len(world.Cashiers) {
		*remainingTime = 0
		return false
	}

	branch := world.Checkout1Route // Cashier 1: original lower route.
	if i == 1 {
		branch = world.Checkout2Route // Cashier 2: curved upper route.
	}
	if len(branch) == 0 {
		*remainingTime = 0
		return false
	}

	if student.NextWaypoint < len(branch) {
		before := *remainingTime
		*remainingTime = student.Walk(branch, world.Settings.WalkingSpeed, *remainingTime)
		walked := before - *remainingTime
		student.PositionAlongRoute += world.Settings.WalkingSpeed * walked.Seconds()

		if student.NextWaypoint < len(branch) {
			return false // Still walking towards the assigned counter.
		}
	}

	student.Status = agents.WaitingForPayment
	cashier := &world.Cashiers[i]

	// A cashier may become available partway through this tick.
	used := tickInfo.dt - *remainingTime
	if freeAt := tickInfo.paymentCounterFreeAt[i]; freeAt > used {
		wait := min(*remainingTime, freeAt-used)
		student.QueueWait += wait
		*remainingTime -= wait
		if tickInfo.dt-*remainingTime < freeAt {
			return false
		}
	}
	if cashier.StudentID != 0 && cashier.StudentID != id {
		student.QueueWait += *remainingTime
		*remainingTime = 0
		return false
	}

	if cashier.StudentID == 0 && !engine.startCounterService(cashier, id, world.Queue.Len()) {
		student.QueueWait += *remainingTime
		*remainingTime = 0
		return false
	}

	student.Status = agents.Paying
	return false // advanceQueue will call advancePayment in the same tick if time remains.
}

// Handle walking, queue spacing, waiting, and starting a service.
func (engine *engine) advanceTowardCounter(
	world *environment.Environment,
	student *agents.StudentState,
	id int,
	tickInfo *queueTick,
	remainingTime *time.Duration,
	stopBehindAhead float64, // Furthest position allowed by the student ahead and the gap to keep.
	peopleAhead int,
) bool {

	beforeFood := student.Target == agents.TargetMain
	starterIndex := starterCounterIndex(student.Target)
	pickingStarter := starterIndex >= 0

	var counter *agents.StaffState
	var starter *agents.Dish
	counterPosition := tickInfo.checkoutForkPosition
	counterFreeAt := time.Duration(0)
	cashierIndex := -1

	switch student.Target {
	case agents.TargetMain:
		counter = &world.Cook
		counterPosition = tickInfo.mainPosition
		counterFreeAt = tickInfo.foodCounterFreeAt

	case agents.TargetStarter1, agents.TargetStarter2, agents.TargetStarter3:
		_, starter = nextStarter(world, student, starterIndex)
		// go to the corrisponding basket of the starter chosen
		basket := 0
		if starter != nil {
			basket = starter.StarterBasket - 1
		}
		counterPosition = tickInfo.starterPositions[starterIndex][basket]
	}

	// Move while maintaining spacing from the student ahead.
	stoppingPosition := min(counterPosition, stopBehindAhead)

	waitingForOpening := world.OperatingPhase != environment.OperatingOpen

	if waitingForOpening &&
		student.PositionAlongRoute <= tickInfo.doorPosition+0.0001 {

		radius := groupRadiusOf(engine.findStudentsGroup(world, student).Size)

		stoppingPosition = min(stoppingPosition, tickInfo.doorPosition-radius)
	}
	stoppingPosition = max(stoppingPosition, min(student.PositionAlongRoute, counterPosition))

	distance := max(0, stoppingPosition-student.PositionAlongRoute)

	timeToStop := time.Duration(math.Round(
		distance / world.Settings.WalkingSpeed * float64(time.Second),
	))

	walkingTime := min(*remainingTime, timeToStop)

	student.Walk(tickInfo.route, world.Settings.WalkingSpeed, walkingTime)
	student.PositionAlongRoute = min(
		stoppingPosition,
		student.PositionAlongRoute+world.Settings.WalkingSpeed*walkingTime.Seconds(),
	)

	*remainingTime -= walkingTime

	if waitingForOpening &&
		student.PositionAlongRoute <= tickInfo.doorPosition+0.0001 {

		// Waiting before opening is not counted as service queue waiting
		student.QueueWait = 0
		*remainingTime = 0
		return false
	}

	atCounter := student.PositionAlongRoute >= counterPosition-0.0001

	if atCounter && pickingStarter {
		if student.Target == agents.TargetStarter1 && student.PlannedStarterIDs == nil {
			menu := world.Menu

			if !world.GetCurrentPeriod().Fruit {
				menu = make([]agents.Dish, 0, len(world.Menu))
				for _, dish := range world.Menu {
					if dish.ID != environment.FruitDishID {
						menu = append(menu, dish)
					}
				}
			}

			decision := engine.requestStudentDecision(student, agents.StudentObservation{
				DecisionType: agents.DecideStarters,
				Dishes:       menu,
				Temperature:  world.Settings.ChoiceTemperature,
			})

			student.PlannedStarterIDs = decision.StarterIDs
			student.Status = agents.Walking

			return false
		}

		// Skip a starter counter if nothing was selected there.
		if starter == nil {
			advanceStarterCounterTarget(world, student)
			student.QueueWait = 0
			return false
		}
	}

	var dishes []agents.Dish
	canStartService := false

	switch {
	case pickingStarter:
		canStartService = atCounter && starter != nil && world.HasStock(starter.ID, 1)

	case beforeFood:
		if atCounter && student.OrderedDishID == "" {
			for _, dish := range world.Menu {
				if dish.Course != agents.Main || (student.Student.Vegetarian && !dish.Vegetarian) {
					continue
				}
				dishes = append(dishes, dish)
			}
			if len(dishes) > 0 {
				choice := engine.requestStudentDecision(student, agents.StudentObservation{
					DecisionType: agents.DecideMainCourse,
					Dishes:       dishes,
					Temperature:  world.Settings.ChoiceTemperature,
				})
				student.OrderedDishID = choice.DishID
			}
		}
		canStartService = atCounter && !tickInfo.cookRestocking &&
			counter.StudentID == 0 && student.OrderedDishID != "" &&
			world.HasStock(student.OrderedDishID, 1)

	default:
		// Select an available cashier for payment.
		if atCounter {
			cashierIndex, counterFreeAt = findAvailableCashier(world, tickInfo)
			canStartService = cashierIndex >= 0
		}
	}

	waitingTime := *remainingTime

	if canStartService {
		timeAlreadyUsed := tickInfo.dt - *remainingTime

		if counterFreeAt > timeAlreadyUsed {
			waitingTime = min(*remainingTime, counterFreeAt-timeAlreadyUsed)
		} else {
			waitingTime = 0
		}
	}

	student.QueueWait += waitingTime
	*remainingTime -= waitingTime

	// Ask the student's goroutine whether to abandon the queue.
	decision := engine.requestStudentDecision(
		student,
		agents.StudentObservation{
			DecisionType: agents.DecideLeaveQueue,
			CanLeave: student.Target == agents.TargetStarter1 &&
				student.PositionAlongRoute < tickInfo.starterQueuePosition-0.0001,
			PeopleAhead: peopleAhead,
			Waiting:     student.QueueWait,
			Elapsed:     waitingTime,
		},
	)

	if decision.Leave {
		engine.abandonStudent(world, student)
		*remainingTime = 0
		return true
	}

	if !canStartService || (*remainingTime == 0 && student.Target != agents.TargetCashier) {
		switch {
		case student.Target == agents.TargetCashier:
			student.Status = agents.WaitingForPayment
		case pickingStarter && !atCounter && waitingTime == 0:
			student.Status = agents.Walking
		case beforeFood, pickingStarter:
			student.Status = agents.WaitingForFood
		}

		*remainingTime = 0
		return false
	}

	// Begin the appropriate service.
	student.PositionAlongRoute = counterPosition

	switch {
	case pickingStarter:
		student.Status = agents.Serving
		student.RemainingStarterPickup = world.Settings.ServiceTime

	case beforeFood:
		// Main course has already been chosen; stock was checked before service.
		if !engine.startCounterService(counter, id, world.Queue.Len()) {
			student.Status = agents.WaitingForFood
			*remainingTime = 0
			return false
		}
		student.Position = world.MainRoute[len(world.MainRoute)-1]
		student.NextWaypoint = tickInfo.mainEnd
		student.Status = agents.Serving

	default:
		student.CashierIndex = cashierIndex
		student.NextWaypoint = 0 // Waypoint index is now local to the branch.
		student.Status = agents.Walking
	}

	return false
}

// Handle starter collection and main-course service.
func advanceFoodService(world *environment.Environment, student *agents.StudentState, tickInfo *queueTick, remainingTime *time.Duration) {
	counterIndex := starterCounterIndex(student.Target)

	if counterIndex >= 0 {
		pickupTime := min(*remainingTime, student.RemainingStarterPickup)

		*remainingTime -= pickupTime
		student.RemainingStarterPickup -= pickupTime

		if student.RemainingStarterPickup > 0 {
			*remainingTime = 0
			return
		}

		// Check whether this student has already collected another dish at the same counter.
		alreadyServed := false
		for _, dish := range student.Meal.Starters {
			if dish.StarterCounter == counterIndex+1 {
				alreadyServed = true
				break
			}
		}

		plannedIndex, dish := nextStarter(world, student, counterIndex)

		if dish == nil || !world.TakeDish(dish.ID) {
			student.Status = agents.WaitingForFood
			return
		}

		meal := *dish
		meal.Portions = 1
		student.Meal.Starters = append(student.Meal.Starters, meal)
		student.PlannedStarterIDs = append(student.PlannedStarterIDs[:plannedIndex], student.PlannedStarterIDs[plannedIndex+1:]...)

		// Record exactly one collected dish and one pickup duration.
		stats := &world.Statistics.StarterCounters[counterIndex]

		if !alreadyServed {
			stats.StudentsServed++
		}

		stats.DishesCollected++
		stats.TotalServiceTime += world.Settings.ServiceTime
		stats.TotalWaitTime += student.QueueWait

		if student.QueueWait > stats.MaxWaitTime {
			stats.MaxWaitTime = student.QueueWait
		}

		student.QueueWait = 0

		// Still another dish to collect at this counter?
		if _, next := nextStarter(world, student, counterIndex); next != nil {
			student.Status = agents.Walking
			return
		}

		advanceStarterCounterTarget(world, student)

		return
	}

	// Main-course service.
	busyTime := world.Cook.AdvanceService(*remainingTime)
	*remainingTime -= busyTime

	if world.Cook.ServiceTimeLeft > 0 {
		*remainingTime = 0
		return
	}

	collectMainDish(world, student)

	recordService(
		&world.Statistics.MainCounter,
		student.QueueWait,
		world.Cook.ServiceDuration,
		1,
	)

	world.Cook.StudentID = 0
	tickInfo.foodCounterFreeAt = tickInfo.dt - *remainingTime

	student.Status = agents.Walking
	student.Target = agents.TargetCashier
	student.QueueWait = 0
}

// Handle payment and departure from the queue.
func (engine *engine) advancePayment(
	world *environment.Environment,
	student *agents.StudentState,
	id int,
	tickInfo *queueTick,
	remainingTime *time.Duration,
) bool {
	// Find the cashier currently serving this student.
	cashierIndex := -1

	for i := range world.Cashiers {
		if world.Cashiers[i].StudentID == id {
			cashierIndex = i
			break
		}
	}

	if cashierIndex < 0 {
		student.Status = agents.WaitingForPayment
		*remainingTime = 0
		return false
	}

	cashier := &world.Cashiers[cashierIndex]

	// Ask the cashier agent to advance the service.
	decision := engine.requestStaffDecision(
		cashier,
		agents.StaffObservation{
			Elapsed: *remainingTime,
		},
	)

	// Apply the decision to Environment.
	cashier.ServiceTimeLeft = decision.RemainingTime
	*remainingTime -= decision.BusyTime

	// Payment is still in progress.
	if decision.CompletedStudentID != id {
		*remainingTime = 0
		return false
	}

	// Payment completed.
	cashier.StudentID = 0

	tickInfo.paymentCounterFreeAt[cashierIndex] =
		tickInfo.dt - *remainingTime

	recordService(
		&world.Statistics.CashierCounter,
		student.QueueWait,
		cashier.ServiceDuration,
		0,
	)

	world.Queue.Remove(id)
	engine.prepareDining(world, student)
	// Fetch water and sauce first; whatever cannot be fetched now is retried while dining.
	student.Errands = student.Student.NewErrands()
	checkout := engine.dining.CheckoutNodes[cashierIndex]
	if !engine.tryNextErrand(world, student, checkout, nil, false) {
		engine.requestSeat(world, student, checkout, nil)
	}

	engine.advanceStudentOutsideQueue(world, student, *remainingTime)
	*remainingTime = 0

	return true
}

func starterCounterIndex(target agents.StudentTarget) int {
	switch target {
	case agents.TargetStarter1:
		return environment.Starter1CounterIndex
	case agents.TargetStarter2:
		return environment.Starter2CounterIndex
	case agents.TargetStarter3:
		return environment.Starter3CounterIndex
	default:
		return -1
	}
}

func advanceStarterCounterTarget(world *environment.Environment, student *agents.StudentState) {
	switch student.Target {
	case agents.TargetStarter1:
		student.Target = agents.TargetStarter2
	case agents.TargetStarter2:
		student.Target = agents.TargetMain
		if _, fruit := nextStarter(world, student, environment.Starter3CounterIndex); fruit != nil {
			student.Target = agents.TargetStarter3
		}
	default:
		student.Target = agents.TargetMain
	}
	student.Status = agents.Walking
}

// Visit selected baskets from left to right to keep the queue moving forward.
func nextStarter(world *environment.Environment, student *agents.StudentState, counterIndex int) (int, *agents.Dish) {
	var next *agents.Dish
	plannedIndex := -1

	for i, dishID := range student.PlannedStarterIDs {
		for j := range world.Menu {
			dish := &world.Menu[j]
			if dish.ID == dishID && dish.Course == agents.Starter && dish.StarterCounter == counterIndex+1 {
				if next == nil || dish.StarterBasket < next.StarterBasket {
					next = dish
					plannedIndex = i
				}
				break
			}
		}
	}

	return plannedIndex, next
}

// Forget pending starter choices; selecting a dish no longer reserves stock.
func restoreReservedStarters(_ *environment.Environment, student *agents.StudentState) {
	// Selection no longer reserves stock. Simply forget uncollected choices.
	student.PlannedStarterIDs = nil
}

func (e *engine) advanceStudentOutsideQueue(world *environment.Environment, student *agents.StudentState, dt time.Duration) {
	// if this student has given up
	if student.Status == agents.Abandoned && len(student.AbandonRoute) > 0 {

		student.Walk(student.AbandonRoute, world.Settings.WalkingSpeed, dt)

		if student.NextWaypoint >= len(student.AbandonRoute) {
			student.AbandonRoute = nil
		}

		return
	}

	remainingTime := dt

	for remainingTime > 0 {
		if student.Target == agents.TargetStation {
			remainingTime = e.advanceStationPickup(world, student, remainingTime)
			continue
		}
		switch student.Status {
		case agents.Walking:
			switch student.Target {
			case agents.TargetSeatWait:
				remainingTime = student.Walk(student.DiningRoute, world.Settings.WalkingSpeed, remainingTime)
				if student.NextWaypoint < len(student.DiningRoute) {
					return
				}
				student.DiningNode = e.dining.NextWaitingNode(student.DiningNode)
				student.DiningRoute = append(student.DiningRoute[:0], e.dining.Point(student.DiningNode))
				student.NextWaypoint = 0
			case agents.TargetDining:
				remainingTime = student.Walk(student.DiningRoute, world.Settings.WalkingSpeed, remainingTime)
				if student.NextWaypoint < len(student.DiningRoute) {
					return
				}
				student.Status = agents.Dining
				student.DiningRoute = nil

			case agents.TargetTrash:
				remainingTime = student.Walk(student.DiningRoute, world.Settings.WalkingSpeed, remainingTime)
				if student.NextWaypoint < len(student.DiningRoute) {
					return
				}
				student.DiningRoute = nil
				student.Target = agents.TargetExit
				student.NextWaypoint = 0

			case agents.TargetExit:
				student.Walk(world.ExitRoute, world.Settings.WalkingSpeed, remainingTime)
				if student.NextWaypoint == len(world.ExitRoute) {
					student.Status = agents.Finished
				}
				return

			default:
				return
			}

		case agents.Dining:
			// Past half the meal, the student gives up on what they could not fetch.
			if student.RemainingDining <= student.DiningTime/2 && len(student.Errands) > 0 {
				world.Statistics.ErrandsGivenUp += len(student.Errands)
				student.Errands = nil
			}
			if len(student.Errands) > 0 {
				from, approach := e.seatApproach(student)
				if e.tryNextErrand(world, student, from, approach, true) {
					continue
				}
			}
			timeSpentEating := min(remainingTime, student.RemainingDining)
			remainingTime -= timeSpentEating
			student.RemainingDining -= timeSpentEating
			if student.RemainingDining > 0 {
				return
			}
			e.leaveSeatForTrayReturn(world, student)

		default:
			return
		}
	}
}

// Communicate with the student's goroutine, while the engine remains responsible for applying the decision.
func (engine *engine) requestStudentDecision(student *agents.StudentState, observation agents.StudentObservation) agents.StudentDecision {
	id := student.Student.ID

	if engine.StudentAgents == nil {
		engine.StudentAgents = make(map[int]*StudentAgent)
	}

	agent := engine.StudentAgents[id]

	if agent == nil {
		agent = startStudentAgent(student, &engine.agentWG)
		engine.StudentAgents[id] = agent
	}

	return agent.ask(observation)
}

func collectMainDish(world *environment.Environment, student *agents.StudentState) {
	for _, dish := range world.Menu {
		if dish.Course == agents.Main && dish.ID == student.OrderedDishID && world.TakeDish(dish.ID) {
			dish.Portions = 1
			student.Meal.Main = &dish
			return
		}
	}
}

func recordService(stats *environment.CounterStatistics, wait, service time.Duration, dishes int) {
	stats.StudentsServed++
	stats.DishesCollected += dishes
	stats.TotalWaitTime += wait
	stats.TotalServiceTime += service

	if wait > stats.MaxWaitTime {
		stats.MaxWaitTime = wait
	}
}
