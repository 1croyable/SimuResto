package client

import (
	"image/color"
	"math"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var abandonColor = color.RGBA{R: 230, G: 40, B: 40, A: 255}

type gizmoGroup struct {
	color   color.RGBA
	members []agents.Point
}

var gizmoGroups = map[int]*gizmoGroup{}

func DrawGizmos(screen *ebiten.Image, snapshot engine.Snapshot) {
	// flag on th etop of the window
	defer drawGizmosFlag(screen)

	for _, group := range gizmoGroups {
		group.members = group.members[:0]
	}

	for _, student := range snapshot.Students {
		if !isOnScreen(student) {
			continue
		}

		if student.Status == agents.Abandoned {
			drawAbandonMark(screen, student.Position)
			continue
		}

		id := student.Student.GroupID()
		if id == 0 {
			continue
		}

		group := gizmoGroups[id]
		if group == nil {
			group = &gizmoGroup{}
			gizmoGroups[id] = group
		}

		group.color = student.Student.Companion.Color
		group.members = append(group.members, student.Position)
	}

	for id, group := range gizmoGroups {
		if len(group.members) == 0 {
			delete(gizmoGroups, id)
			continue
		}

		var centre agents.Point

		for _, p := range group.members {
			centre.X += p.X
			centre.Y += p.Y
		}

		centre.X /= float64(len(group.members))
		centre.Y /= float64(len(group.members))

		line := color.NRGBA{R: group.color.R, G: group.color.G, B: group.color.B, A: 140}

		for _, p := range group.members {
			if len(group.members) > 1 {
				vector.StrokeLine(screen, float32(p.X), float32(p.Y), float32(centre.X), float32(centre.Y), 1, line, true)
			}
			drawFootRing(screen, p, 7, 1.5, group.color)
		}

		if len(group.members) > 1 {
			drawCentreMark(screen, centre, group.color)
		}
	}
}

func drawFootRing(screen *ebiten.Image, feet agents.Point, radius, width float32, c color.Color) {
	const segments = 20
	x, y := float32(feet.X), float32(feet.Y)

	var path vector.Path
	for i := range segments {
		angle := float64(i) / segments * 2 * math.Pi
		px, py := x+radius*float32(math.Cos(angle)), y+radius/2*float32(math.Sin(angle))
		if i == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	path.Close()

	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(screen, &path, &vector.StrokeOptions{Width: width}, op)
}

func drawCentreMark(screen *ebiten.Image, centre agents.Point, c color.Color) {
	const size = 4
	x, y := float32(centre.X), float32(centre.Y)
	var path vector.Path

	path.MoveTo(x, y-size)
	path.LineTo(x+size, y)
	path.LineTo(x, y+size)
	path.LineTo(x-size, y)
	path.Close()

	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)

	vector.FillPath(screen, &path, nil, op)
	outline := &vector.DrawPathOptions{AntiAlias: true}
	outline.ColorScale.ScaleWithColor(color.RGBA{R: 20, G: 20, B: 24, A: 255})
	vector.StrokePath(screen, &path, &vector.StrokeOptions{Width: 1}, outline)
}

func drawAbandonMark(screen *ebiten.Image, feet agents.Point) {
	const size = 3
	x, y := float32(feet.X), float32(feet.Y)-feetOffset-4
	vector.StrokeLine(screen, x-size, y-size, x+size, y+size, 2, abandonColor, true)
	vector.StrokeLine(screen, x-size, y+size, x+size, y-size, 2, abandonColor, true)
}

func drawGizmosFlag(screen *ebiten.Image) {
	const text = "Gizmos: ON (F2)"
	const charWidth, padding, height = 6, 8, 18

	width := float32(len(text)*charWidth + 2*padding)

	x := (float32(screen.Bounds().Dx()) - width) / 2

	vector.FillRect(screen, x, 4, width, height, color.NRGBA{R: 60, G: 60, B: 60, A: 150}, false)
	ebitenutil.DebugPrintAt(screen, text, int(x)+padding, 5)
}
