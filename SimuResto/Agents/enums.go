package agents

type Role string

const (
	Server  Role = "server"
	Cashier Role = "cashier"
)

type StudentDecisionType int

const (
	DecideStarters StudentDecisionType = iota + 1
	DecideMainCourse
	DecideLeaveQueue
	DecideDiningTime
	DecideStation
)

type StudentStatus string

const (
	Scheduled         StudentStatus = "scheduled"
	WaitingForFood    StudentStatus = "waiting for food"
	WaitingForPayment StudentStatus = "waiting for payment"
	WaitingAtStation  StudentStatus = "waiting at a water or sauce station"

	Abandoned StudentStatus = "abandoned"

	Walking  StudentStatus = "walking"
	Serving  StudentStatus = "receiving a dish"
	Paying   StudentStatus = "paying"
	Dining   StudentStatus = "dining"
	Finished StudentStatus = "finished"
)

type CompanionRole int

const (
	NoCompanion CompanionRole = iota
	TogetherLeader
	QueueJumpLeader
	InvitedCompanion
)

type StudentTarget string

const (
	TargetStarter1      StudentTarget = "starter1"
	TargetStarter2      StudentTarget = "starter2"
	TargetStarter3      StudentTarget = "starter3"
	TargetMain          StudentTarget = "main"
	TargetCashier       StudentTarget = "cashier"
	TargetStation       StudentTarget = "water or sauce station"
	TargetDining        StudentTarget = "dining"
	TargetSeatWait      StudentTarget = "waiting for seat"
	TargetTrash         StudentTarget = "trash"
	TargetExit          StudentTarget = "exit"
	TargetJoinCompanion StudentTarget = "joining companion"
	TargetQueueTail     StudentTarget = "returning to queue tail"
	TargetQueueSlot     StudentTarget = "walking into queue slot"
)

// StationKind is the kind of self-service station in the dining room.
type StationKind string

const (
	Water StationKind = "water"
	Sauce StationKind = "sauce"
)
