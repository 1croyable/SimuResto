package client

import (
	"image/color"
	"math"
	"slices"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	frameWidth, frameHeight = 16, 32
	characterVariantHeight  = 2 * frameHeight // Idle row, then walk row.
	framesPerDirection      = 6
	animationTicks          = 8 // Screen frames per animation frame.
	feetOffset              = 26
)

// Students on their own wear neutral tops, so group colours stand out.
var soloColors = []color.RGBA{
	{R: 236, G: 236, B: 232, A: 255},
	{R: 150, G: 152, B: 158, A: 255},
	{R: 62, G: 64, B: 74, A: 255},
	{R: 48, G: 64, B: 112, A: 255},
	{R: 205, G: 186, B: 150, A: 255},
}

type faceDirection int

const (
	faceRight faceDirection = iota
	faceUp
	faceLeft
	faceDown
)

type studentMotion struct {
	lastPosition  agents.Point
	faceDirection faceDirection
	moving        bool
	lastSeenFrame int
}

var (
	motions          = map[int]*studentMotion{}
	drawFrameCounter int
	drawBuffer       []engine.StudentSnapshot
)

func DrawStudents(screen *ebiten.Image, snapshot engine.Snapshot) {
	drawFrameCounter++
	// get visible students
	visible := drawBuffer[:0]
	for _, student := range snapshot.Students {
		if isOnScreen(student) {
			visible = append(visible, student)
		}
	}
	drawBuffer = visible

	slices.SortFunc(visible, func(a, b engine.StudentSnapshot) int {
		switch {
		case a.Position.Y < b.Position.Y:
			return -1
		case a.Position.Y > b.Position.Y:
			return 1
		}
		return a.Student.ID - b.Student.ID
	})

	// Trays on the table center
	for _, student := range visible {
		if trayCentre, onTable := trayOnTableCentre(snapshot.Layout, student); onTable {
			drawTray(screen, trayCentre, student.Meal)
		}
	}

	// Students
	for _, student := range visible {
		motion := updateMotion(student)
		if facing, seated := agents.SeatedFacing(student.Status, student.SeatID, seatFacingsOf(snapshot.Layout)); seated {
			motion.faceDirection = directionOf(facing.X, facing.Y)
		}

		// The carried tray
		if agents.CarriesTray(student.Status, student.Target, student.Meal) {
			drawTray(screen, trayInHandCentre(student.Position, motion.faceDirection), student.Meal)
		}

		drawStudent(screen, student, motion)
	}

	for id, motion := range motions {
		if motion.lastSeenFrame != drawFrameCounter {
			delete(motions, id)
		}
	}
}

func isOnScreen(student engine.StudentSnapshot) bool {
	switch student.Status {
	case agents.Finished, agents.Scheduled:
		return false
	case agents.Abandoned:
		return student.IsLeaving
	}

	return true
}

func updateMotion(student engine.StudentSnapshot) *studentMotion {
	id, position := student.Student.ID, student.Position

	motion := motions[id]
	if motion == nil {
		motion = &studentMotion{lastPosition: position, faceDirection: faceDown}
		motions[id] = motion
	}

	dx, dy := position.X-motion.lastPosition.X, position.Y-motion.lastPosition.Y
	motion.moving = math.Hypot(dx, dy) > 0.05
	if motion.moving {
		motion.faceDirection = directionOf(dx, dy)
	}

	// A waiting group member turns towards the group's centre; anyone else keeps facing their last direction.
	if !motion.moving && student.Looking {
		dx, dy := student.LookAt.X-position.X, student.LookAt.Y-position.Y
		if math.Hypot(dx, dy) > 1.5 {
			motion.faceDirection = directionOf(dx, dy)
		}
	}

	motion.lastPosition = position
	motion.lastSeenFrame = drawFrameCounter

	return motion
}

func drawStudent(screen *ebiten.Image, student engine.StudentSnapshot, motion *studentMotion) {
	s := sprites()

	// The look is fixed per student by using hash
	h := uint32(student.Student.ID) * 2654435761
	pick := func(sheet *ebiten.Image, salt uint32) int {
		return int((h ^ salt*40503) % uint32(variantCount(sheet)))
	}

	shirtColor := student.Student.Companion.Color
	if shirtColor.A == 0 {
		shirtColor = soloColors[int(h>>7)%len(soloColors)]
	}

	row := 0
	if motion.moving {
		row = frameHeight
	}
	animationFrameInSource := int(motion.faceDirection)*framesPerDirection + (drawFrameCounter/animationTicks)%framesPerDirection
	x := student.Position.X - frameWidth/2
	y := student.Position.Y - feetOffset

	layer := func(sheet *ebiten.Image, variant int, tint color.RGBA) {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(x, y)
		op.ColorScale.ScaleWithColor(tint)
		screen.DrawImage(subImage(sheet, animationFrameInSource*frameWidth, variant*characterVariantHeight+row, frameWidth, frameHeight), op)
	}

	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	layer(s.bodies, pick(s.bodies, 1), white)
	layer(s.eyes, pick(s.eyes, 2), white)

	outfit := pick(s.outfitTops, 3)

	layer(s.outfitLegs, outfit, white)
	layer(s.outfitTops, outfit, shirtColor)
	layer(s.hair, pick(s.hair, 4), white)
}

func drawStaff(screen *ebiten.Image, variant int, facing faceDirection, position agents.Point) {
	animationFrameInSource := int(facing)*framesPerDirection + (drawFrameCounter/animationTicks)%framesPerDirection
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(position.X-frameWidth/2, position.Y-feetOffset)
	staff := sprites().staff
	screen.DrawImage(subImage(staff, animationFrameInSource*frameWidth, variant*characterVariantHeight, frameWidth, frameHeight), op)
}

func directionOf(dx, dy float64) faceDirection {
	if math.Abs(dx) > math.Abs(dy) {
		if dx < 0 {
			return faceLeft
		}
		return faceRight
	}
	if dy < 0 {
		return faceUp
	}
	return faceDown
}

func drawSeatedStaff(screen *ebiten.Image, variant int, facing faceDirection, position agents.Point) {
	animationFrameInSource := (drawFrameCounter / animationTicks) % framesPerDirection

	if facing == faceLeft {
		animationFrameInSource += framesPerDirection
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(position.X-frameWidth/2, position.Y-feetOffset)
	screen.DrawImage(subImage(sprites().staffSit, animationFrameInSource*frameWidth, variant*frameHeight, frameWidth, frameHeight), op)
}
