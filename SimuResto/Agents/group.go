package agents

import "time"

// GroupID identifies the student's group of friends: the leader's ID, or 0 for a student alone.
func (student StudentData) GroupID() int {
	switch student.Companion.Role {
	case TogetherLeader, QueueJumpLeader:
		return student.ID
	case InvitedCompanion:
		return student.Companion.LeaderID
	default:
		return 0
	}
}

func (student StudentData) QueueKey() int {
	if id := student.GroupID(); id != 0 {
		// isn't alone
		return id
	}
	return -student.ID
}

// a group of friends or a student alone.
type QueueGroup struct {
	Key        int // StudentData.QueueKey
	Size       int // Members currently in the queue
	Gap        float64
	SideOffset float64 // which side of the road or hall the group leans to, from -1 to 1.
}

// One MemberBody for one student
type MemberBody struct {
	Position   Point
	LastAnchor float64
	Waiting    bool
	Lane       float64 // 0: still before door2; -1/1: two abreast until the cutlery corner; unused at the starters.

	// When waiting, the student fidgets
	Fidgeting    bool
	FidgetTarget Point
	FidgetIn     time.Duration

	// members before door2 face the group's anchor.
	LookAt  Point
	Looking bool

	YieldingToLeaver bool
}
