package engine

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	agents "simuresto/SimuResto/Agents"
	environment "simuresto/SimuResto/Environment"
)

const (
	bodyRadius = 6.5
	// keep the rope pull and collisions stable when the simulation runs fast
	memberBodySubstep = time.Second / 30

	ropeStiffness = 10.0 // Speed per unit of rope stretch, per second.
	laneStiffness = 12.0

	followSpeedup = 1.4

	laneOffset = 10.0

	minGroupGap = -6.0 // Neighbouring groups may overlap slightly; collisions sort it out.
	maxGroupGap = 10.0

	roadHalfWidth = 30.0
	hallHalfWidth = 55.0 // Room around the queue line inside the hall.

	fidgetSpeed    = 12.0
	fidgetMinStep  = 2.0
	fidgetMaxStep  = 5.0
	fidgetMinPause = 3 * time.Second
	fidgetMaxPause = 10 * time.Second

	releaseDist    = 0.5
	separationIter = 2

	hallSpread  = 1.3 // Groups stand wider when in the hall than the road.
	hallPacking = 0.7 // and closer to each other

	halfAbandonLaneWindth = 2 * bodyRadius
	yieldLookahead        = 3 * environment.Tile // How close must a person be before I even consider giving way?
	yieldHold             = 4.0                  // How much further must they go?
)

type leaverOnLane struct {
	position  agents.Point
	alongLane float64
}

type routeMarks struct {
	door1           float64
	door2           float64
	tablewareCorner float64
}

func buildRouteMarks(world *environment.Environment) routeMarks {
	route := world.Starter1Route
	limit := environment.Starter1QueueJumpLimitIndex
	limitDistance := routeLength(route[:limit+1])

	return routeMarks{
		door1:           routeLength(route[:environment.Starter1DoorIndex+1]),
		door2:           limitDistance + (world.BeforeDoor2.HallRight - route[limit].X),
		tablewareCorner: routeLength(route[:limit+2]),
	}
}

// r * 1.25sqrt(n), but less then 1.25
func groupRadiusOf(n int) float64 {
	return bodyRadius * max(1.25, 1.25*math.Sqrt(float64(n)))
}

// ropeLength is how far a member may stand from the anchor before being pulled back.
func ropeLength(n int) float64 {
	return groupRadiusOf(n) - bodyRadius
}

func (e *engine) findStudentsGroup(world *environment.Environment, student *agents.StudentState) *agents.QueueGroup {
	key := student.Student.QueueKey()
	group := world.Groups[key]

	if group == nil {
		group = &agents.QueueGroup{
			Key:        key,
			Gap:        minGroupGap + rand.Float64()*(maxGroupGap-minGroupGap),
			SideOffset: rand.Float64()*2 - 1,
		}
		world.Groups[key] = group
	}

	return group
}

func (e *engine) countGroupMember(world *environment.Environment) {
	for _, group := range world.Groups {
		group.Size = 0
	}

	for _, id := range world.Queue.IDs() {
		e.findStudentsGroup(world, world.StudentsByID[id]).Size++
	}

	for key, group := range world.Groups {
		if group.Size == 0 {
			delete(world.Groups, key)
		}
	}
}

// anchorPoint is where a group gathers
func (e *engine) anchorPoint(world *environment.Environment, student *agents.StudentState) agents.Point {
	positionAlongRoute := student.PositionAlongRoute
	point, dir := studentPointOnTheRoadPiece(world.Starter1Route, positionAlongRoute)
	halfWidth := roadHalfWidth
	if positionAlongRoute > e.marks.door1+roadHalfWidth {
		halfWidth = hallHalfWidth
	}

	group := e.findStudentsGroup(world, student)
	radius := groupRadiusOf(group.Size)
	room := max(0, halfWidth-radius-1) * min(1, max(0, (e.marks.door2-positionAlongRoute)/hallHalfWidth))
	shift := group.SideOffset * room
	return agents.Point{X: point.X - dir.Y*shift, Y: point.Y + dir.X*shift}
}

// queueGap is the distance the follower keeps behind the student ahead along the route.
func (e *engine) queueGap(world *environment.Environment, ahead, follower *agents.StudentState) float64 {
	spacing := world.Settings.QueueSpacing
	switch position := ahead.PositionAlongRoute; {
	case position >= e.marks.tablewareCorner:
		return spacing
	case position >= e.marks.door2:
		return spacing / 2 // Two abreast after door2.
	}
	if ahead.Student.QueueKey() == follower.Student.QueueKey() {
		return 0 // Same group: same anchor.
	}

	followerGroup := e.findStudentsGroup(world, follower)
	radiusAhead := groupRadiusOf(e.findStudentsGroup(world, ahead).Size)
	radiusFollower := groupRadiusOf(followerGroup.Size)

	gap := radiusAhead + radiusFollower + followerGroup.Gap
	if ahead.PositionAlongRoute > e.marks.door1 {
		gap *= hallPacking
	}

	return gap
}

// studentPointOnTheRoadPiece returns the point at a distance along the route and the direction there.
func studentPointOnTheRoadPiece(route []agents.Point, positionAlongRoute float64) (agents.Point, agents.Vector) {
	remaining := positionAlongRoute

	for i := 0; i+1 < len(route); i++ {
		a, b := route[i], route[i+1]
		length := math.Hypot(b.X-a.X, b.Y-a.Y)

		dir := agents.Vector{X: (b.X - a.X) / length, Y: (b.Y - a.Y) / length}

		if remaining <= length || i+2 == len(route) {
			remaining = min(remaining, length)
			return agents.Point{X: a.X + dir.X*remaining, Y: a.Y + dir.Y*remaining}, dir
		}

		remaining -= length
	}
	return route[len(route)-1], agents.Vector{}
}

func (e *engine) updateMemberBodies(world *environment.Environment, dt time.Duration) {
	if world.Queue == nil || dt <= 0 {
		return
	}

	// Give a body to students on Starter1Route and keep queue order
	ids := make([]int, 0, len(e.memberBodyStudentIDs))

	hasMemberBody := make(map[int]bool, len(e.memberBodyStudentIDs))

	for _, id := range world.Queue.IDs() {
		student := world.StudentsByID[id]

		onStarter1Route := student.Target == agents.TargetStarter1 || student.Target == agents.TargetQueueSlot
		if !onStarter1Route || (student.MemberBody == nil && student.PositionAlongRoute >= e.marks.tablewareCorner) {
			continue
		}

		body := student.MemberBody

		if body == nil {
			body = &agents.MemberBody{
				Position: agents.Point{
					X: student.Position.X + (rand.Float64()*2-1)*3,
					Y: student.Position.Y + (rand.Float64()*2-1)*3,
				},
				LastAnchor: student.PositionAlongRoute,
				FidgetIn:   randomPause(),
			}
			student.MemberBody = body
		}

		body.Waiting = math.Abs(student.PositionAlongRoute-body.LastAnchor) < 0.01

		body.LastAnchor = student.PositionAlongRoute

		ids = append(ids, id)

		hasMemberBody[id] = true
	}

	for _, id := range e.memberBodyStudentIDs {
		if !hasMemberBody[id] {
			world.StudentsByID[id].MemberBody = nil
		}
	}

	e.memberBodyStudentIDs = ids
	if len(ids) == 0 {
		return
	}

	leavers := e.findLeaversOnLane(world)

	steps := int((dt + memberBodySubstep - 1) / memberBodySubstep)
	h := dt / time.Duration(steps)
	for range steps {
		e.memberBodyStep(world, ids, leavers, h)
	}

	// Past the cutlery corner
	kept := e.memberBodyStudentIDs[:0]
	for _, id := range ids {
		student := world.StudentsByID[id]
		body := student.MemberBody

		// Distance between the logic position and the drawn position
		diff := math.Hypot(student.Position.X-body.Position.X, student.Position.Y-body.Position.Y)

		if student.PositionAlongRoute >= e.marks.tablewareCorner && diff < releaseDist {
			student.MemberBody = nil
			continue
		}

		kept = append(kept, id)
	}

	e.memberBodyStudentIDs = kept
}

func randomPause() time.Duration {
	return fidgetMinPause + time.Duration(rand.Int64N(int64(fidgetMaxPause-fidgetMinPause)))
}

// memberBodyStep updates student.MemberBody.Position, where each student with a body is drawn.
func (e *engine) memberBodyStep(world *environment.Environment, memberBodyStudentIDs []int, leavers []leaverOnLane, substepDuration time.Duration) {
	seconds := substepDuration.Seconds()
	maxSpeed := world.Settings.WalkingSpeed * followSpeedup
	route := world.Starter1Route

	for _, id := range memberBodyStudentIDs {
		student := world.StudentsByID[id]
		body := student.MemberBody
		position := student.PositionAlongRoute
		var velocity agents.Vector

		yieldVelocity, yielding := e.yieldToLeavers(body, leavers, maxSpeed)
		body.YieldingToLeaver = yielding

		switch {
		case yielding:
			velocity = yieldVelocity
			body.Looking = false
			body.Fidgeting = false

		case position < e.marks.door2:
			// Slack rope to the group's anchor: no pull while within its length.
			anchor := e.anchorPoint(world, student)
			dx, dy := anchor.X-body.Position.X, anchor.Y-body.Position.Y
			distance := math.Hypot(dx, dy)

			size := e.findStudentsGroup(world, student).Size
			rope := ropeLength(max(1, size))
			if position > e.marks.door1 {
				rope *= hallSpread
			}
			body.LookAt, body.Looking = anchor, body.Waiting && size > 1

			if slack := distance - rope; slack > 0.5 {
				speed := min(maxSpeed, ropeStiffness*slack)
				velocity = agents.Vector{X: dx / distance * speed, Y: dy / distance * speed}
				body.Fidgeting = false
			} else if body.Waiting {
				velocity = fidget(body, substepDuration)
			}

		default:
			// follow the two lanes, then the single-file line.
			body.Looking = false
			target := student.Position

			if position < e.marks.tablewareCorner {
				if body.Lane == 0 {
					body.Lane = e.laneToggle
					e.laneToggle = -e.laneToggle
				}
				point, dir := studentPointOnTheRoadPiece(route, position)
				target = agents.Point{X: point.X - dir.Y*laneOffset*body.Lane, Y: point.Y + dir.X*laneOffset*body.Lane}
			}

			dx, dy := target.X-body.Position.X, target.Y-body.Position.Y

			if distance := math.Hypot(dx, dy); distance > 0.01 {
				speed := min(maxSpeed, laneStiffness*distance)
				step := min(distance, speed*seconds)
				body.Position.X += dx / distance * step
				body.Position.Y += dy / distance * step
			}

			body.Fidgeting = false
		}

		body.Position.X += velocity.X * seconds
		body.Position.Y += velocity.Y * seconds
	}

	// Collisions
	bodies := make([]*agents.MemberBody, len(memberBodyStudentIDs))
	for i, id := range memberBodyStudentIDs {
		bodies[i] = world.StudentsByID[id].MemberBody
	}

	for range separationIter {
		slices.SortFunc(bodies, func(a, b *agents.MemberBody) int {
			return cmp.Compare(a.Position.X, b.Position.X)
		})

		for i, a := range bodies {
			for _, b := range bodies[i+1:] {
				dx, dy := b.Position.X-a.Position.X, b.Position.Y-a.Position.Y

				if dx >= 2*bodyRadius {
					break
				}

				if math.Abs(dy) >= 2*bodyRadius {
					continue
				}

				distance := math.Hypot(dx, dy)
				overlap := 2*bodyRadius - distance

				if overlap <= 0 {
					continue
				}

				if distance < 1e-6 {
					angle := rand.Float64() * 2 * math.Pi
					dx, dy, distance = math.Cos(angle), math.Sin(angle), 1
				}

				push := overlap / 2
				a.Position.X -= dx / distance * push
				a.Position.Y -= dy / distance * push
				b.Position.X += dx / distance * push
				b.Position.Y += dy / distance * push
			}
		}
	}

	for _, body := range bodies {
		for _, leaver := range leavers {
			dx, dy := body.Position.X-leaver.position.X, body.Position.Y-leaver.position.Y

			distance := math.Hypot(dx, dy)
			if distance >= 2*bodyRadius {
				continue
			}

			if distance < 1e-6 {
				dx, dy, distance = 1, 0, 1
			}

			push := 2*bodyRadius - distance
			body.Position.X += dx / distance * push
			body.Position.Y += dy / distance * push
		}
	}

	for _, id := range memberBodyStudentIDs {
		if student := world.StudentsByID[id]; student.PositionAlongRoute < e.marks.door2 {
			e.keepInsideBeforeDoor2(world, student, student.MemberBody)
		}
	}
}

func (e *engine) findLeaversOnLane(world *environment.Environment) []leaverOnLane {
	var leavers []leaverOnLane

	for i := range world.StudentStates {
		student := &world.StudentStates[i]

		if student.Status != agents.Abandoned || len(student.AbandonRoute) == 0 {
			continue
		}

		_, alongLane, _, _ := closestPointOnRoute(e.abandonLane, student.Position)
		leavers = append(leavers, leaverOnLane{position: student.Position, alongLane: alongLane})
	}

	return leavers
}

func (e *engine) yieldToLeavers(body *agents.MemberBody, leavers []leaverOnLane, maxSpeed float64) (yieldVelocity agents.Vector, isYielding bool) {
	position := body.Position
	for _, leaver := range leavers {
		// skip leavers that are not near
		if math.Abs(position.X-leaver.position.X) > yieldLookahead || math.Abs(position.Y-leaver.position.Y) > yieldLookahead {
			continue
		}

		lanePoint, alongLane, dir, _ := closestPointOnRoute(e.abandonLane, position)
		ahead := alongLane - leaver.alongLane
		if ahead < -halfAbandonLaneWindth || ahead > yieldLookahead {
			continue
		}

		// the sign says which side the queuer stands on
		side := agents.Vector{X: -dir.Y, Y: dir.X}
		offset := (position.X-lanePoint.X)*side.X + (position.Y-lanePoint.Y)*side.Y
		inLane := halfAbandonLaneWindth

		if body.YieldingToLeaver {
			inLane += yieldHold
		}

		if math.Abs(offset) >= inLane {
			continue
		}

		sign := 1.0
		if offset < 0 {
			sign = -1
		}

		// walk
		aside := halfAbandonLaneWindth + yieldHold/2
		target := agents.Point{X: lanePoint.X + side.X*sign*aside, Y: lanePoint.Y + side.Y*sign*aside}
		dx, dy := target.X-position.X, target.Y-position.Y
		distance := math.Hypot(dx, dy)

		isYielding = true
		if distance < 0.01 {
			// Already standing aside: stay still, but keep yielding until the leaver has passed.
			yieldVelocity = agents.Vector{}
			return yieldVelocity, isYielding
		}

		speed := min(maxSpeed, laneStiffness*distance)
		yieldVelocity = agents.Vector{X: dx / distance * speed, Y: dy / distance * speed}
		return yieldVelocity, isYielding
	}

	isYielding = false
	yieldVelocity = agents.Vector{}
	return yieldVelocity, isYielding
}

// fidget makes a waiting student shuffle a few pixels
func fidget(body *agents.MemberBody, h time.Duration) agents.Vector {
	if !body.Fidgeting {
		body.FidgetIn -= h

		if body.FidgetIn > 0 {
			return agents.Vector{}
		}

		angle := rand.Float64() * 2 * math.Pi
		step := fidgetMinStep + rand.Float64()*(fidgetMaxStep-fidgetMinStep)
		body.FidgetTarget = agents.Point{X: body.Position.X + math.Cos(angle)*step, Y: body.Position.Y + math.Sin(angle)*step}
		body.Fidgeting = true
		body.FidgetIn = randomPause()
	}

	dx, dy := body.FidgetTarget.X-body.Position.X, body.FidgetTarget.Y-body.Position.Y

	distance := math.Hypot(dx, dy)
	if distance < 0.2 {
		body.Fidgeting = false
		return agents.Vector{}
	}

	return agents.Vector{X: dx / distance * fidgetSpeed, Y: dy / distance * fidgetSpeed}
}

func (e *engine) keepInsideBeforeDoor2(world *environment.Environment, student *agents.StudentState, body *agents.MemberBody) {
	walls := world.BeforeDoor2
	const r = bodyRadius
	bodyPosition := &body.Position

	doorClosed := world.OperatingPhase != environment.OperatingOpen && student.PositionAlongRoute < e.marks.door1
	if doorClosed {
		bodyPosition.Y = min(bodyPosition.Y, walls.Door1Y-r)
	}

	if bodyPosition.Y < walls.Door1Y {
		// road and doorway
		bodyPosition.X = max(bodyPosition.X, walls.RoadLeft+r)

		if bodyPosition.X > walls.Door1Right-r {
			bodyPosition.Y = min(bodyPosition.Y, walls.RoadBottom-r)
		} else if bodyPosition.Y > walls.RoadBottom-r {
			bodyPosition.X = min(max(bodyPosition.X, walls.Door1Left+r), walls.Door1Right-r)
		}
		return
	}

	// hall
	bodyPosition.X = min(max(bodyPosition.X, walls.HallLeft+r), walls.HallRight-r)
}
