package client

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"
	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	inspectorPanelWidth   = 296
	inspectorHeaderH      = 34
	inspectorPreviewH     = 104
	inspectorPadding      = 10
	inspectorLineH        = 18
	inspectorGap          = 14
	inspectorScreenMargin = 8
	inspectorCloseSize    = 22
)

var accentBlue = color.RGBA{R: 42, G: 108, B: 184, A: 255}

type infoLine struct {
	label, value string
	accent       color.Color
}

// Shared interface implemented by both students and counters.
type inspectTarget interface {
	bounds(snapshot engine.Snapshot) (environment.Region, bool)
	title(snapshot engine.Snapshot) string
	infoLines(snapshot engine.Snapshot) []infoLine
}

type previewCanvaBuffer struct {
	img           *ebiten.Image
	width, height int
}

func (buffer *previewCanvaBuffer) prepare(width, height int) *ebiten.Image {
	if buffer.img == nil || buffer.width != width || buffer.height != height {
		if buffer.img != nil {
			buffer.img.Deallocate()
		}
		buffer.img, buffer.width, buffer.height = ebiten.NewImage(width, height), width, height
	} else {
		buffer.img.Clear()
	}
	return buffer.img
}

type Inspector struct {
	target inspectTarget
	buffer previewCanvaBuffer
}

func (inspector *Inspector) Clear() { inspector.target = nil }

func (inspector *Inspector) HandleClick(x, y int, snapshot engine.Snapshot) bool {
	if inspector.target != nil {
		if anchor, ok := inspector.target.bounds(snapshot); ok {
			panelRect := inspectorPanelRect(anchor, len(inspector.target.infoLines(snapshot)))
			if inspectorCloseRect(panelRect).contains(x, y) {
				inspector.target = nil
				return true
			}
			if panelRect.contains(x, y) {
				return true
			}
		} else {
			inspector.target = nil
		}
	}
	if studentID, ok := pickStudentAt(x, y, snapshot); ok {
		inspector.target = &studentInspectTarget{studentID: studentID}
		return true
	}
	if counter, ok := pickCounterAt(x, y, snapshot); ok {
		inspector.target = counter
		return true
	}
	if inspector.target != nil {
		inspector.target = nil
		return true
	}
	return false
}

func (inspector *Inspector) Draw(screen *ebiten.Image, snapshot engine.Snapshot) {
	if inspector.target == nil {
		return
	}
	anchor, ok := inspector.target.bounds(snapshot)
	if !ok {
		inspector.target = nil
		return
	}

	lines := inspector.target.infoLines(snapshot)
	panelRect := inspectorPanelRect(anchor, len(lines))
	closeRect := inspectorCloseRect(panelRect)
	headerRect := widgetRect{X: panelRect.X, Y: panelRect.Y, W: panelRect.W, H: inspectorHeaderH}
	previewRect := widgetRect{X: panelRect.X + inspectorPadding, Y: headerRect.Y + headerRect.H + inspectorPadding, W: panelRect.W - 2*inspectorPadding, H: inspectorPreviewH}
	sprites := widgetSprites()

	// Capture live map region around the target
	previewImg := captureLivePreview(screen, anchor, previewRect, &inspector.buffer)

	// Highlight selected student or counter on the map.
	x, y, w, h := anchor.X-3, anchor.Y-3, anchor.Width+6, anchor.Height+6
	vector.FillRect(screen, x, y, w, h, color.NRGBA{R: 255, G: 215, B: 64, A: 32}, false)
	vector.StrokeRect(screen, x-1, y-1, w+2, h+2, 2, color.NRGBA{R: 40, G: 30, B: 0, A: 90}, false)
	vector.StrokeRect(screen, x, y, w, h, 2, color.NRGBA{R: 255, G: 204, B: 0, A: 180}, false)

	// Shadow, panel frame, header & title.
	vector.FillRect(screen, float32(panelRect.X+4), float32(panelRect.Y+4), float32(panelRect.W), float32(panelRect.H), color.RGBA{R: 12, G: 18, B: 30, A: 95}, false)
	drawNineSlice(screen, sprites.panel, panelRect, raisedInsets)
	drawNineSlice(screen, sprites.panelHeader, headerRect, flatInsets)
	drawTextLeft(screen, inspector.target.title(snapshot), sprites.bodyFace, headerRect.X+inspectorPadding, headerRect.Y+headerRect.H/2, color.White)

	// Close button.
	closeColor := color.RGBA{R: 214, G: 78, B: 78, A: 255}
	if closeRect.contains(ebiten.CursorPosition()) {
		closeColor = color.RGBA{R: 236, G: 96, B: 96, A: 255}
	}
	vector.FillRect(screen, float32(closeRect.X), float32(closeRect.Y), float32(closeRect.W), float32(closeRect.H), closeColor, false)
	vector.StrokeRect(screen, float32(closeRect.X), float32(closeRect.Y), float32(closeRect.W), float32(closeRect.H), 1, color.RGBA{R: 120, G: 30, B: 30, A: 255}, false)
	drawTextCentred(screen, "X", sprites.smallFace, closeRect.centreX(), closeRect.Y+closeRect.H/2, color.White)

	// Top section: magnified live window of the target and its surroundings.
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(float64(previewRect.W)/float64(previewImg.Bounds().Dx()), float64(previewRect.H)/float64(previewImg.Bounds().Dy()))
	op.GeoM.Translate(float64(previewRect.X), float64(previewRect.Y))
	screen.DrawImage(previewImg, op)
	vector.StrokeRect(screen, float32(previewRect.X), float32(previewRect.Y), float32(previewRect.W), float32(previewRect.H), 1, color.RGBA{R: 184, G: 192, B: 210, A: 255}, false)

	dividerY := float32(previewRect.Y + previewRect.H + inspectorPadding/2 + 2)
	vector.StrokeLine(screen, float32(panelRect.X+inspectorPadding), dividerY, float32(panelRect.X+panelRect.W-inspectorPadding), dividerY, 1, color.RGBA{R: 205, G: 211, B: 224, A: 255}, false)

	// bottom section: live snapshot data.
	dataTop, leftX, rightX := int(dividerY)+10, panelRect.X+inspectorPadding, panelRect.X+panelRect.W-inspectorPadding
	for i, line := range lines {
		centerY := dataTop + i*inspectorLineH + inspectorLineH/2

		drawTextLeft(screen, line.label, sprites.smallFace, leftX, centerY, textMuted)

		valueColor := color.Color(textDark)

		if line.accent != nil {
			valueColor = line.accent
		}

		value := line.value

		if runes := []rune(value); len(runes) > 24 {
			value = string(runes[:21]) + "..."
		}

		drawText(screen, value, sprites.smallFace, rightX, centerY, text.AlignEnd, valueColor)
	}
}

func inspectorPanelRect(anchor environment.Region, lineCount int) widgetRect {
	panelH := inspectorHeaderH + inspectorPreviewH + 3*inspectorPadding + 10 + lineCount*inspectorLineH
	x := int(math.Round(float64(anchor.X+anchor.Width))) + inspectorGap

	if x+inspectorPanelWidth+inspectorScreenMargin > screenWidth {
		x = int(math.Round(float64(anchor.X))) - inspectorPanelWidth - inspectorGap
	}

	x = max(inspectorScreenMargin, min(x, screenWidth-inspectorPanelWidth-inspectorScreenMargin))
	y := max(inspectorScreenMargin, min(int(math.Round(float64(anchor.Y+anchor.Height/2)))-panelH/2, screenHeight-panelH-inspectorScreenMargin))

	return widgetRect{X: x, Y: y, W: inspectorPanelWidth, H: panelH}
}

func inspectorCloseRect(panel widgetRect) widgetRect {
	return widgetRect{X: panel.X + panel.W - inspectorCloseSize - 6, Y: panel.Y + (inspectorHeaderH-inspectorCloseSize)/2, W: inspectorCloseSize, H: inspectorCloseSize}
}

func captureLivePreview(screen *ebiten.Image, anchor environment.Region, previewRect widgetRect, buffer *previewCanvaBuffer) *ebiten.Image {
	scale := min(2.5, float64(previewRect.W)/(float64(anchor.Width)+16), float64(previewRect.H)/(float64(anchor.Height)+14))
	scale = max(1, scale)
	cropW := max(1, min(screenWidth, int(math.Round(float64(previewRect.W)/scale))))
	cropH := max(1, min(screenHeight, int(math.Round(float64(previewRect.H)/scale))))

	cx := int(math.Round(float64(anchor.X + anchor.Width/2)))
	cy := int(math.Round(float64(anchor.Y + anchor.Height/2)))
	x0 := max(0, min(cx-cropW/2, screenWidth-cropW))
	y0 := max(0, min(cy-cropH/2, screenHeight-cropH))

	canvas := buffer.prepare(cropW, cropH)
	canvas.DrawImage(screen.SubImage(image.Rect(x0, y0, x0+cropW, y0+cropH)).(*ebiten.Image), nil)
	return canvas
}

func pickStudentAt(x, y int, snapshot engine.Snapshot) (int, bool) {
	bestID, bestY, found := 0, -math.MaxFloat64, false
	for _, student := range snapshot.Students {
		if !isOnScreen(student) {
			continue
		}
		box := widgetRect{X: int(math.Round(student.Position.X)) - frameWidth/2 - 4, Y: int(math.Round(student.Position.Y)) - feetOffset - 2, W: frameWidth + 8, H: frameHeight + 4}
		if box.contains(x, y) && (!found || student.Position.Y > bestY || (student.Position.Y == bestY && student.Student.ID > bestID)) {
			bestID, bestY, found = student.Student.ID, student.Position.Y, true
		}
	}
	return bestID, found
}

func pickCounterAt(x, y int, snapshot engine.Snapshot) (*counterInspectTarget, bool) {
	fx, fy := float32(x), float32(y)
	for kind := counterStarter1; kind <= counterCashier2; kind++ {
		target := &counterInspectTarget{kind: kind}
		if r, ok := target.bounds(snapshot); ok && fx >= r.X && fx <= r.X+r.Width && fy >= r.Y && fy <= r.Y+r.Height {
			return target, true
		}
	}
	for i, station := range snapshot.Layout.Stations {
		if r := station.Region; fx >= r.X && fx <= r.X+r.Width && fy >= r.Y && fy <= r.Y+r.Height {
			return &counterInspectTarget{kind: counterStation, stationIndex: i}, true
		}
	}
	return nil, false
}

// Student Target
type studentInspectTarget struct{ studentID int }

func (target *studentInspectTarget) find(snapshot engine.Snapshot) (engine.StudentSnapshot, bool) {
	for _, student := range snapshot.Students {
		if student.Student.ID == target.studentID {
			return student, isOnScreen(student)
		}
	}
	return engine.StudentSnapshot{}, false
}

func (target *studentInspectTarget) bounds(snapshot engine.Snapshot) (environment.Region, bool) {
	student, ok := target.find(snapshot)

	if !ok {
		return environment.Region{}, false
	}

	return environment.Region{X: float32(student.Position.X) - frameWidth/2, Y: float32(student.Position.Y) - feetOffset, Width: frameWidth, Height: frameHeight}, true
}

func (target *studentInspectTarget) title(engine.Snapshot) string {
	return fmt.Sprintf("Student #%d", target.studentID)
}

func (target *studentInspectTarget) infoLines(snapshot engine.Snapshot) []infoLine {
	student, ok := target.find(snapshot)
	if !ok {
		return nil
	}

	diet := "Regular"
	if student.Student.Vegetarian {
		diet = "Vegetarian"
	}

	groupText := [...]string{"Solo", "Leader (together)", "Leader (queue-jump)", fmt.Sprintf("Companion #%d", student.Student.Companion.LeaderID)}[student.Student.Companion.Role]

	var starterNames []string

	for _, dish := range student.Meal.Starters {
		starterNames = append(starterNames, dish.Name)
	}

	startersText := "-"

	if len(starterNames) > 0 {
		startersText = strings.Join(starterNames, ", ")
	} else if len(student.PlannedStarterIDs) > 0 {
		for _, id := range student.PlannedStarterIDs {
			starterNames = append(starterNames, dishNameByID(snapshot.Stock, id))
		}

		startersText = "Plan: " + strings.Join(starterNames, ", ")
	}

	mainText := "-"
	if student.Meal.Main != nil {
		mainText = student.Meal.Main.Name
	} else if student.OrderedDishID != "" {
		mainText = "Ord: " + dishNameByID(snapshot.Stock, student.OrderedDishID)
	}

	secs := max(0, int((snapshot.Settings.StartTime + student.Student.ArrivalTime).Seconds()))

	lines := []infoLine{
		{"Status", string(student.Status), accentBlue},
		{"Target", string(student.Target), nil},
		{"Diet / Group", diet + " / " + groupText, nil},
		{"Arrival", fmt.Sprintf("%02d:%02d:%02d", (secs/3600)%24, (secs/60)%60, secs%60), nil},
		{"Wait / Patience", fmt.Sprintf("%.1fs / %.0fs", student.QueueWait.Seconds(), student.Student.Patience.Seconds()), nil},
		{"Prefs C/T/S", fmt.Sprintf("%.2f / %.2f / %.2f", student.Student.ColorWeight, student.Student.TasteWeight, student.Student.SatietyWeight), nil},
		{"Starters", startersText, nil},
		{"Main", mainText, nil},
	}

	if student.SeatID > 0 {
		lines = append(lines, infoLine{"Seat", fmt.Sprintf("#%d (%.0fs left)", student.SeatID, student.RemainingDining.Seconds()), accentBlue})
	}

	return lines
}

// Counter Target
type counterKind int

const (
	counterStarter1 counterKind = iota
	counterStarter2
	counterFruit
	counterMain
	counterCashier1
	counterCashier2
	counterStation
)

type counterInspectTarget struct {
	kind         counterKind
	stationIndex int
}

func (target *counterInspectTarget) bounds(snapshot engine.Snapshot) (environment.Region, bool) {
	l := snapshot.Layout
	regions := [...]environment.Region{l.StarterRegions[0], l.StarterRegions[1], l.FruitRegion, l.MainRegion, l.Cashier1Region, l.Cashier2Region}

	if int(target.kind) < len(regions) {
		return regions[target.kind], true
	}

	if target.stationIndex >= 0 && target.stationIndex < len(l.Stations) {
		return l.Stations[target.stationIndex].Region, true
	}

	return environment.Region{}, false
}

func (target *counterInspectTarget) title(snapshot engine.Snapshot) string {
	names := [...]string{"Starter 1", "Starter 2", "Fruit Counter", "Main Counter", "Cashier 1", "Cashier 2"}
	if int(target.kind) < len(names) {
		return names[target.kind]
	}

	if target.stationIndex >= 0 && target.stationIndex < len(snapshot.Layout.Stations) && snapshot.Layout.Stations[target.stationIndex].Kind == agents.Water {
		return "Water Station"
	}

	return "Sauce Station"
}

func (target *counterInspectTarget) infoLines(snapshot engine.Snapshot) []infoLine {
	stats, metrics := snapshot.Statistics, snapshot.Metrics

	switch target.kind {
	case counterStarter1, counterStarter2, counterFruit:
		idx := int(target.kind)
		keys := [...]string{"Starter 1", "Starter 2", "Fruit"}
		targets := [...]agents.StudentTarget{agents.TargetStarter1, agents.TargetStarter2, agents.TargetStarter3}
		lines := counterSummaryLines(snapshot, targets[idx], keys[idx], stats.StarterCounters[idx])
		for _, item := range snapshot.Stock {
			if item.Dish.Course == agents.Starter && item.Dish.StarterCounter == idx+1 {
				lines = append(lines, stockInfoLine(item.Dish.Name, item))
			}
		}
		return lines

	case counterMain:
		cookStatus := "Idle"
		if snapshot.Restock.Active {
			cookStatus = "Restocking"
		} else if cook, ok := findWorker(snapshot.Staff, agents.Server, 1); ok && cook.StudentID != 0 {
			cookStatus = fmt.Sprintf("Serving #%d (%.1fs)", cook.StudentID, cook.ServiceTimeLeft.Seconds())
		}
		lines := append(counterSummaryLines(snapshot, agents.TargetMain, "Main", stats.MainCounter),
			infoLine{"Cook", fmt.Sprintf("%s (%.0f%%)", cookStatus, metrics.StaffUtilization[agents.Server]), accentBlue},
		)
		for _, item := range snapshot.Stock {
			if item.Dish.Course == agents.Main {
				lines = append(lines, stockInfoLine(item.Dish.Name, item))
			}
		}
		return lines

	case counterCashier1, counterCashier2:
		staffID := 2
		if target.kind == counterCashier2 {
			staffID = 3
		}
		status := "Closed"
		if cashier, active := findWorker(snapshot.Staff, agents.Cashier, staffID); active {
			status = "Idle"
			if cashier.StudentID != 0 {
				status = fmt.Sprintf("Serving #%d (%.1fs)", cashier.StudentID, cashier.ServiceTimeLeft.Seconds())
			}
		}
		return []infoLine{
			{"Status", status, accentBlue},
			{"Tarif", fmt.Sprintf("%.2f EUR", snapshot.Settings.MealPrice), nil},
			{"Paid (all)", fmt.Sprintf("%d students", stats.CashierCounter.StudentsServed), nil},
			{"Queue / Peak", fmt.Sprintf("%d / %d", zoneCount(snapshot.Zones, agents.TargetCashier), snapshot.PeakOccupancy[agents.TargetCashier]), nil},
			{"Avg / Max wait", fmt.Sprintf("%.1fs / %.1fs", metrics.AverageWaitByCounter["Cashier"].Seconds(), metrics.MaxWaitByCounter["Cashier"].Seconds()), nil},
			{"Cashier util", fmt.Sprintf("%.1f%%", metrics.StaffUtilization[agents.Cashier]), nil},
		}

	case counterStation:
		if target.stationIndex < 0 || target.stationIndex >= len(snapshot.Stations) {
			return nil
		}
		layout, status := snapshot.Layout.Stations[target.stationIndex], snapshot.Stations[target.stationIndex]
		lines := []infoLine{
			{"Type", string(layout.Kind), accentBlue},
			{"Queue / Served", fmt.Sprintf("%d / %d visits", status.QueueLen, status.Served), nil},
			{"Avg visit", fmt.Sprintf("%.1fs", status.AverageVisit.Seconds()), nil},
		}
		if layout.Limited {
			lines = append(lines, infoLine{"Stock / Restocks", fmt.Sprintf("%d / %d", status.Portions, stats.SauceRestocks), nil})
		}
		return lines
	}
	return nil
}

func counterSummaryLines(snapshot engine.Snapshot, target agents.StudentTarget, key string, cs environment.CounterStatistics) []infoLine {
	return []infoLine{
		{"Queue / Peak", fmt.Sprintf("%d / %d", zoneCount(snapshot.Zones, target), snapshot.PeakOccupancy[target]), nil},
		{"Served", fmt.Sprintf("%d / %d dishes", cs.StudentsServed, cs.DishesCollected), nil},
		{"Avg / Max wait", fmt.Sprintf("%.1fs / %.1fs", snapshot.Metrics.AverageWaitByCounter[key].Seconds(), snapshot.Metrics.MaxWaitByCounter[key].Seconds()), nil},
	}
}

func stockInfoLine(label string, item engine.StockSnapshot) infoLine {
	var stockColor color.Color
	if item.Dish.Portions == 0 {
		stockColor = textError
	}
	return infoLine{label, fmt.Sprintf("%d/%d (taken %d)", item.Dish.Portions, item.Dish.MaxPortions, item.Collected), stockColor}
}

func zoneCount(zones []engine.ZoneSnapshot, target agents.StudentTarget) int {
	for _, zone := range zones {
		if zone.Target == target {
			return len(zone.StudentIDs)
		}
	}
	return 0
}

func findWorker(staff []engine.WorkerSnapshot, role agents.Role, id int) (engine.WorkerSnapshot, bool) {
	for _, worker := range staff {
		if worker.Staff.Role == role && worker.Staff.ID == id {
			return worker, true
		}
	}
	return engine.WorkerSnapshot{}, false
}

func dishNameByID(stock []engine.StockSnapshot, id string) string {
	for _, item := range stock {
		if item.Dish.ID == id {
			return item.Dish.Name
		}
	}
	return id
}
