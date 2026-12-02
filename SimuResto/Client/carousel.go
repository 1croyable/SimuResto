package client

import (
	"image/color"
	"math"
	"time"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"
	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	beltSpeed   = 6  // pixels per simulated second
	beltHeight  = 16 // height of the belt
	beltBottom  = 6  // space between the belt and the bottom of the region
	beltGap     = 22 // minimum distance between two trays
	beltStripe  = 8  // distance between two seams on the belt
	beltOpening = 14 // width of the opening at the right end
)

var (
	beltColor   = color.RGBA{R: 88, G: 94, B: 104, A: 255}
	beltSeam    = color.RGBA{R: 74, G: 80, B: 90, A: 255}
	beltOpenEnd = color.RGBA{R: 0x3a, G: 0x3a, B: 0x50, A: 255}
)

// Trays on the belt, stored as the time when each one was put down.
var (
	trayStarts   []time.Duration
	traySeen     map[int]bool
	trayLastTime time.Duration
	beltStarted  bool
	beltStart    time.Duration
)

func updateTrays(snapshot engine.Snapshot) {
	now := snapshot.Duration
	if traySeen == nil || now < trayLastTime {
		// a new simulation has started
		traySeen = make(map[int]bool)
		trayStarts = nil
		beltStarted = false
	}
	trayLastTime = now

	// The engine sets the target to "exit" right after a student returns the tray.
	for _, student := range snapshot.Students {
		if student.Target != agents.TargetExit || traySeen[student.Student.ID] {
			continue
		}
		traySeen[student.Student.ID] = true
		if !beltStarted {
			beltStarted, beltStart = true, now
		}
		// keep a minimum distance to the previous tray so that they do not overlap
		start := now
		if n := len(trayStarts); n > 0 {
			gap := time.Second * beltGap / beltSpeed // time the belt needs to move one gap
			start = max(start, trayStarts[n-1]+gap)
		}
		trayStarts = append(trayStarts, start)
	}
}

// DrawTrayCarousel draws the tray belt along the bottom of the tray return region.
func DrawTrayCarousel(screen *ebiten.Image, region environment.Region, snapshot engine.Snapshot) {
	updateTrays(snapshot)

	// Students stand at dropX to put their tray on the belt, so the belt starts there.
	dropX := region.X + region.Width/2
	if route := snapshot.Layout.ExitRoute; len(route) > 0 {
		dropX = float32(route[0].X)
	}
	left := dropX - 8
	right := region.X + region.Width - 3
	top := region.Y + region.Height - beltBottom - beltHeight

	// belt body with a seam every few pixels; the seams move once the belt is running
	vector.FillRect(screen, left, top, right-left, beltHeight, beltColor, false)
	shift := 0.0
	if beltStarted {
		shift = (snapshot.Duration - beltStart).Seconds() * beltSpeed
	}
	for d := math.Mod(shift, beltStripe); float32(d) < right-left-beltOpening; d += beltStripe {
		vector.FillRect(screen, left+float32(d), top, 1, beltHeight, beltSeam, false)
	}
	vector.StrokeRect(screen, left, top, right-left, beltHeight, 1, steelDark, false)
	vector.FillRect(screen, left, top-2, right-left, 2, steel, false) // rail on the student side

	// trays slide to the right and disappear into the opening; same sprite as the trays students carry
	tray := sprites().tray
	trayW, trayH := float32(tray.Bounds().Dx()), float32(tray.Bounds().Dy())
	endX := float64(right - beltOpening)
	for _, start := range trayStarts {
		x := float64(dropX) + (snapshot.Duration-start).Seconds()*beltSpeed
		if x < float64(dropX) || x > endX {
			continue
		}
		drawSprite(screen, tray, float32(math.Round(x))-trayW/2, top+(beltHeight-trayH)/2)
	}

	// the opening at the end of the belt
	vector.FillRect(screen, right-beltOpening, top-1, beltOpening, beltHeight+2, beltOpenEnd, false)
	vector.StrokeRect(screen, right-beltOpening, top-1, beltOpening, beltHeight+2, 1, steelDark, false)

	// forget trays that are gone, so the list does not grow forever
	for len(trayStarts) > 0 && float64(dropX)+(snapshot.Duration-trayStarts[0]).Seconds()*beltSpeed > endX {
		trayStarts = trayStarts[1:]
	}
}
