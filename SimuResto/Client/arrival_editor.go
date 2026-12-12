package client

import (
	"fmt"
	"slices"
	"strings"

	randomness "simuresto/SimuResto/Agents/Randomness"
	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	editorW     = 800
	editorH     = 640
	editorLines = 8
	editorRowH  = 36
	editorCols  = 3
	focusNone   = -1
	focusName   = -2
)

var (
	editorColumnX     = [editorCols]int{40, 200, 360}
	editorColumnChars = [editorCols]string{"0123456789:", "0123456789:", "0123456789"}
	editorColumnNames = [editorCols]string{"Start (HH:MM)", "End (HH:MM)", "Students"}
	nameChars         = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_"
)

// arrivalEditor is the window where the slots of an arrival table are typed in.
type arrivalEditor struct {
	settings environment.Settings
	existing []string
	rows     [][editorCols]string
	name     string

	focus   int // row*editorCols+column, focusName or focusNone
	replace bool
	first   int // first visible row
	message string

	done      bool
	saved     bool
	savedName string
}

// newArrivalEditor opens an empty table, or the table called profile.
func newArrivalEditor(settings environment.Settings, profile string) (*arrivalEditor, error) {
	editor := &arrivalEditor{settings: settings, existing: environment.ListArrivalProfiles(), name: "my-arrivals", focus: focusNone}
	if profile == "" || profile == environment.FormulaProfile {
		editor.rows = [][editorCols]string{{}}
		return editor, nil
	}
	slots, err := environment.LoadArrivalProfile(profile)
	if err != nil {
		return nil, err
	}
	editor.name = profile
	for _, slot := range slots {
		editor.rows = append(editor.rows, [editorCols]string{
			environment.FormatClock(slot.Start), environment.FormatClock(slot.End), fmt.Sprint(int(slot.Weight)),
		})
	}
	return editor, nil
}

func (e *arrivalEditor) rect() widgetRect {
	return centredRect((screenHeight-editorH)/2, editorW, editorH)
}

func (e *arrivalEditor) cellRect(r widgetRect, line, column int) widgetRect {
	return widgetRect{X: r.X + editorColumnX[column], Y: r.Y + 128 + line*editorRowH + 3, W: 140, H: editorRowH - 6}
}

func (e *arrivalEditor) deleteRect(r widgetRect, line int) widgetRect {
	return widgetRect{X: r.X + r.W - 96, Y: r.Y + 128 + line*editorRowH + 3, W: 56, H: editorRowH - 6}
}

func (e *arrivalEditor) addRect(r widgetRect) widgetRect {
	return widgetRect{X: r.X + 40, Y: r.Y + 128 + editorLines*editorRowH + 10, W: 170, H: 40}
}

func (e *arrivalEditor) nameRect(r widgetRect) widgetRect {
	return widgetRect{X: r.X + 110, Y: r.Y + 522, W: 320, H: 38}
}

func (e *arrivalEditor) buttons(r widgetRect) (save, cancel widgetRect) {
	y := r.Y + editorH - 48 - 18
	return widgetRect{X: r.centreX() - 210, Y: y, W: 200, H: 48}, widgetRect{X: r.centreX() + 10, Y: y, W: 200, H: 48}
}

func (e *arrivalEditor) text() *string {
	switch {
	case e.focus == focusName:
		return &e.name
	case e.focus >= 0 && e.focus/editorCols < len(e.rows):
		return &e.rows[e.focus/editorCols][e.focus%editorCols]
	}
	return nil
}

func (e *arrivalEditor) setFocus(focus int) {
	e.focus = focus
	e.replace = true
	e.message = ""
	if focus >= 0 {
		row := focus / editorCols
		if row < e.first {
			e.first = row
		}
		if row >= e.first+editorLines {
			e.first = row - editorLines + 1
		}
	}
}

func (e *arrivalEditor) step() {
	if e.focus >= 0 && e.focus+1 < len(e.rows)*editorCols {
		e.setFocus(e.focus + 1)
		return
	}
	e.focus = focusNone
}

func (e *arrivalEditor) addRow() {
	row := [editorCols]string{}
	if n := len(e.rows); n > 0 {
		row[0] = e.rows[n-1][1]
	}
	e.rows = append(e.rows, row)
	e.first = max(0, len(e.rows)-editorLines)
	e.setFocus((len(e.rows)-1)*editorCols + 1)
}

func (e *arrivalEditor) deleteRow(index int) {
	e.rows = slices.Delete(e.rows, index, index+1)
	e.focus = focusNone
	e.first = max(0, min(e.first, len(e.rows)-editorLines))
}

func (e *arrivalEditor) Update(playButtonClick func()) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		e.done = true
		return
	}
	r := e.rect()

	_, wheelY := ebiten.Wheel()
	if wheelY > 0 {
		e.first--
	} else if wheelY < 0 {
		e.first++
	}
	e.first = max(0, min(e.first, len(e.rows)-editorLines))

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		save, cancel := e.buttons(r)
		switch {
		case save.contains(x, y):
			playButtonClick()
			e.save()
			return
		case cancel.contains(x, y):
			playButtonClick()
			e.done = true
			return
		case e.addRect(r).contains(x, y):
			playButtonClick()
			e.addRow()
			return
		case e.nameRect(r).contains(x, y):
			e.setFocus(focusName)
			return
		}
		for line := 0; line < editorLines && e.first+line < len(e.rows); line++ {
			if e.deleteRect(r, line).contains(x, y) {
				playButtonClick()
				e.deleteRow(e.first + line)
				return
			}
			for column := range editorCols {
				if e.cellRect(r, line, column).contains(x, y) {
					e.setFocus((e.first+line)*editorCols + column)
					return
				}
			}
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		if e.focus == focusName {
			e.save()
			return
		}
		e.step()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		e.step()
	}

	field := e.text()
	if field == nil {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		if e.replace {
			*field = ""
		} else if chars := []rune(*field); len(chars) > 0 {
			*field = string(chars[:len(chars)-1])
		}
		e.replace = false
		e.message = ""
	}

	allowed, limit := nameChars, environment.MaxConfigName
	if e.focus >= 0 {
		allowed, limit = editorColumnChars[e.focus%editorCols], 8
	}
	for _, char := range ebiten.AppendInputChars(nil) {
		if !strings.ContainsRune(allowed, char) {
			continue
		}
		if e.replace {
			*field = ""
			e.replace = false
		}
		if len(*field) < limit {
			*field += string(char)
		}
		e.message = ""
	}
}

// slots reads every row that is not empty.
func (e *arrivalEditor) slots() ([]randomness.ArrivalSlot, error) {
	var slots []randomness.ArrivalSlot
	for i, row := range e.rows {
		if row == [editorCols]string{} {
			continue
		}
		slot, err := environment.ParseArrivalSlot(row[0], row[1], row[2])
		if err != nil {
			return nil, fmt.Errorf("Row %d: %w", i+1, err)
		}
		slots = append(slots, slot)
	}
	return slots, nil
}

func (e *arrivalEditor) save() {
	name := strings.TrimSpace(e.name)
	slots, err := e.slots()
	if err == nil {
		err = e.settings.SaveArrivalProfile(name, slots)
	}
	if err != nil {
		e.message = err.Error()
		return
	}
	e.saved, e.savedName, e.done = true, name, true
}

// totals adds up the students of the rows that can be read.
func (e *arrivalEditor) totals() (lunch, dinner int) {
	var sums [2]int
	for _, row := range e.rows {
		slot, err := environment.ParseArrivalSlot(row[0], row[1], row[2])
		if err != nil {
			continue
		}
		meal := 0
		if slot.Start >= e.settings.DinnerArrivals.Start {
			meal = 1
		}
		sums[meal] += int(slot.Weight)
	}
	return sums[0], sums[1]
}

func (e *arrivalEditor) Draw(screen *ebiten.Image) {
	w := widgetSprites()
	r := e.rect()
	vector.FillRect(screen, 0, 0, screenWidth, screenHeight, overlay, false)
	drawPanel(screen, r, "Arrival table", dialogBarH)

	drawTextLeft(screen, "One row per time slot. Students arrive evenly during the slot.", w.smallFace, r.X+40, r.Y+86, textMuted)
	for column, label := range editorColumnNames {
		drawTextLeft(screen, label, w.smallFace, r.X+editorColumnX[column]+4, r.Y+116, textMuted)
	}
	drawTextLeft(screen, "Meal", w.smallFace, r.X+540, r.Y+116, textMuted)

	for line := 0; line < editorLines && e.first+line < len(e.rows); line++ {
		index := e.first + line
		row := e.rows[index]
		for column := range editorCols {
			box := e.cellRect(r, line, column)
			drawInputBox(screen, box)
			value := row[column]
			if e.focus == index*editorCols+column {
				value += "|"
			}
			drawTextLeft(screen, value, w.bodyFace, box.X+10, box.Y+box.H/2, textDark)
		}
		meal := "-"
		if slot, err := environment.ParseArrivalSlot(row[0], row[1], row[2]); err == nil {
			meal = "Lunch"
			if slot.Start >= e.settings.DinnerArrivals.Start {
				meal = "Dinner"
			}
		}
		drawTextLeft(screen, meal, w.bodyFace, r.X+540, r.Y+128+line*editorRowH+editorRowH/2, textDark)
		drawButton(screen, e.deleteRect(r, line), "Del", lightButton)
	}
	if len(e.rows) > editorLines {
		drawTextLeft(screen, fmt.Sprintf("%d slots  ·  Wheel: scroll", len(e.rows)), w.smallFace, r.X+240, e.addRect(r).Y+e.addRect(r).H/2, textMuted)
	}
	drawButton(screen, e.addRect(r), "Add slot", lightButton)

	lunch, dinner := e.totals()
	drawTextLeft(screen, fmt.Sprintf("Lunch %d  ·  Dinner %d  ·  Total %d", lunch, dinner, lunch+dinner),
		w.smallFace, r.X+40, r.Y+486, textDark)

	messageColor := textMuted
	message := e.message
	switch {
	case message != "":
		messageColor = textError
	case slices.Contains(e.existing, strings.TrimSpace(e.name)):
		message = "This name exists: it will be replaced."
	default:
		message = "Times outside the slots have no arrivals. Slots must not overlap."
	}
	if len(message) > 100 {
		message = message[:100]
	}
	drawTextLeft(screen, message, w.smallFace, r.X+40, r.Y+508, messageColor)

	drawTextLeft(screen, "Name", w.bodyFace, r.X+40, r.Y+522+19, textDark)
	name := e.name
	if e.focus == focusName {
		name += "|"
	}
	box := e.nameRect(r)
	drawInputBox(screen, box)
	drawTextLeft(screen, name, w.bodyFace, box.X+10, box.Y+box.H/2, textDark)

	save, cancel := e.buttons(r)
	drawButton(screen, save, "Save", greenButton)
	drawButton(screen, cancel, "Cancel", lightButton)
}
