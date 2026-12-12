package client

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	dialogW       = 520
	dialogSaveH   = 250
	dialogLoadH   = 448
	dialogListN   = 8 // rows shown at once
	dialogRowH    = 36
	dialogBarH    = 64
	dialogBtnH    = 48
	suggestedName = "my-settings"
)

func (d *configDialog) canDelete(index int) bool {
	return !d.choosing || d.names[index] != environment.FormulaProfile
}

func (d *configDialog) deleteRect(list widgetRect, line int) widgetRect {
	return widgetRect{X: list.X + list.W - 88, Y: list.Y + line*dialogRowH + 4, W: 80, H: dialogRowH - 8}
}

// configDialog is the small window opened by "Save config" (type a name)
// and "Load config" (pick a saved name).
type configDialog struct {
	title     string
	choosing  bool   // choosing an item, with buttons to build a new one
	current   string // choosing: the item in use now
	deleting  int    // choosing: row whose Del button waits for a second click, or -1
	action    string // "new", "edit" or "import" when one of those buttons was used
	saving    bool
	name      string   // saving: the name being typed
	replace   bool     // saving: the first typed character replaces the suggestion
	names     []string // names already saved, newest first
	first     int      // loading: first visible row
	message   string
	done      bool
	confirmed bool
	choice    string // the name to save under, or to load
}

func newSaveDialog(names []string) *configDialog {
	return &configDialog{saving: true, name: suggestedName, replace: true, names: names}
}

func newLoadDialog(names []string) *configDialog {
	return &configDialog{title: "Load config", names: names, deleting: -1}
}

func newChoiceDialog(title string, names []string, current string) *configDialog {
	return &configDialog{title: title, choosing: true, names: names, current: current, deleting: -1}
}

func (d *configDialog) rect() widgetRect {
	h := dialogLoadH
	if d.saving {
		h = dialogSaveH
	}
	return centredRect((screenHeight-h)/2, dialogW, h)
}

func (d *configDialog) saveButtons(r widgetRect) (save, cancel widgetRect) {
	y := r.Y + dialogSaveH - dialogBtnH - 18
	return widgetRect{X: r.centreX() - 210, Y: y, W: 200, H: dialogBtnH},
		widgetRect{X: r.centreX() + 10, Y: y, W: 200, H: dialogBtnH}
}

func (d *configDialog) closeButton(r widgetRect) widgetRect {
	return widgetRect{X: r.centreX() - 100, Y: r.Y + dialogLoadH - dialogBtnH - 18, W: 200, H: dialogBtnH}
}

func (d *configDialog) choiceButtons(r widgetRect) (create, edit, load, closing widgetRect) {
	y := r.Y + dialogLoadH - dialogBtnH - 18
	button := func(i int) widgetRect {
		return widgetRect{X: r.X + 24 + i*(106+8), Y: y, W: 106, H: dialogBtnH}
	}
	return button(0), button(1), button(2), button(3)
}

func (d *configDialog) list(r widgetRect) widgetRect {
	return widgetRect{X: r.X + 24, Y: r.Y + dialogBarH + 16, W: r.W - 48, H: dialogListN * dialogRowH}
}

func (d *configDialog) Update(playButtonClick func()) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		d.done = true
		return
	}
	if d.saving {
		d.updateSave(playButtonClick)
	} else {
		d.updateLoad(playButtonClick)
	}
}

func (d *configDialog) updateSave(playButtonClick func()) {
	save, cancel := d.saveButtons(d.rect())
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		if save.contains(x, y) {
			playButtonClick()
			d.confirm()
			return
		}
		if cancel.contains(x, y) {
			playButtonClick()
			d.done = true
			return
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		d.confirm()
		return
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		if d.replace {
			d.name = ""
		} else if chars := []rune(d.name); len(chars) > 0 {
			d.name = string(chars[:len(chars)-1])
		}
		d.replace = false
		d.message = ""
	}

	for _, char := range ebiten.AppendInputChars(nil) {
		if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_", char) {
			continue
		}
		if d.replace {
			d.name = ""
			d.replace = false
		}
		if len(d.name) < environment.MaxConfigName {
			d.name += string(char)
		}
		d.message = ""
	}
}

func (d *configDialog) confirm() {
	name := strings.TrimSpace(d.name)
	if err := environment.ValidateConfigName(name); err != nil {
		d.message = err.Error()
		return
	}
	d.choice = name
	d.confirmed = true
	d.done = true
}

func (d *configDialog) updateLoad(playButtonClick func()) {
	r := d.rect()
	list := d.list(r)

	_, wheelY := ebiten.Wheel()
	if wheelY > 0 {
		d.first--
	} else if wheelY < 0 {
		d.first++
	}
	d.first = max(0, min(d.first, len(d.names)-dialogListN))

	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	x, y := ebiten.CursorPosition()
	if d.choosing {
		create, edit, load, closing := d.choiceButtons(r)
		switch {
		case create.contains(x, y):
			playButtonClick()
			d.action, d.done = "new", true
			return
		case edit.contains(x, y):
			playButtonClick()
			if d.current == "" || d.current == environment.FormulaProfile {
				d.message = "Click a table in the list first, then Edit."
				return
			}
			d.action, d.done = "edit", true
			return
		case load.contains(x, y):
			playButtonClick()
			d.action, d.done = "import", true
			return
		case closing.contains(x, y):
			playButtonClick()
			d.done = true
			return
		}
	} else if d.closeButton(r).contains(x, y) {
		playButtonClick()
		d.done = true
		return
	}
	for line := 0; line < dialogListN && d.first+line < len(d.names); line++ {
		index := d.first + line
		if !d.canDelete(index) || !d.deleteRect(list, line).contains(x, y) {
			continue
		}
		playButtonClick()
		if d.deleting == index {
			d.choice, d.action, d.done = d.names[index], "delete", true
		}
		d.deleting = index
		return
	}
	d.deleting = -1
	if list.contains(x, y) {
		if index := d.first + (y-list.Y)/dialogRowH; index < len(d.names) {
			playButtonClick()
			d.choice = d.names[index]
			d.confirmed = true
			d.done = true
		}
	}
}

func (d *configDialog) Draw(screen *ebiten.Image) {
	w := widgetSprites()
	r := d.rect()
	vector.FillRect(screen, 0, 0, screenWidth, screenHeight, overlay, false)
	if d.saving {
		drawPanel(screen, r, "Save config", dialogBarH)
		d.drawSave(screen, r)
		return
	}
	drawPanel(screen, r, d.title, dialogBarH)

	list := d.list(r)
	if len(d.names) == 0 {
		drawTextCentred(screen, "No saved config yet.", w.bodyFace, r.centreX(), list.Y+list.H/2-14, textDark)
		drawTextCentred(screen, "Use Save config first.", w.smallFace, r.centreX(), list.Y+list.H/2+14, textMuted)
	}

	mouseX, mouseY := ebiten.CursorPosition()
	for line := range dialogListN {
		index := d.first + line
		if index >= len(d.names) {
			break
		}
		y := list.Y + line*dialogRowH
		band := groupBand
		selected := d.choosing && d.names[index] == d.current
		if selected || mouseX >= list.X && mouseX < list.X+list.W && mouseY >= y && mouseY < y+dialogRowH {
			band = rowActive
		}
		vector.FillRect(screen, float32(list.X), float32(y+1), float32(list.W), float32(dialogRowH-2), band, false)
		drawTextLeft(screen, d.names[index], w.bodyFace, list.X+16, y+dialogRowH/2, textDark)
		if selected {
			vector.FillRect(screen, float32(list.X), float32(y+1), 5, float32(dialogRowH-2), color.RGBA{R: 42, G: 108, B: 184, A: 255}, false)
			drawTextLeft(screen, "selected", w.smallFace, list.X+list.W-190, y+dialogRowH/2, textMuted)
		}
		if d.canDelete(index) {
			label := "Del"
			if d.deleting == index {
				label = "Sure?"
			}
			drawButton(screen, d.deleteRect(list, line), label, lightButton)
		}
	}

	if d.message != "" {
		drawTextCentred(screen, d.message, w.smallFace, r.centreX(), list.Y+list.H+2, textError)
	} else if len(d.names) > dialogListN {
		drawTextCentred(screen, fmt.Sprintf("%d items  ·  Wheel: scroll", len(d.names)), w.smallFace,
			r.centreX(), list.Y+list.H+2, textMuted)
	}
	if d.choosing {
		create, edit, load, closing := d.choiceButtons(r)
		drawButton(screen, create, "New", greenButton)
		drawButton(screen, edit, "Edit", lightButton)
		drawButton(screen, load, "Import", lightButton)
		drawButton(screen, closing, "Close", lightButton)
		return
	}
	drawButton(screen, d.closeButton(r), "Close", lightButton)
}

func (d *configDialog) drawSave(screen *ebiten.Image, r widgetRect) {
	w := widgetSprites()
	drawTextLeft(screen, "Name", w.smallFace, r.X+32, r.Y+dialogBarH+22, textMuted)

	box := widgetRect{X: r.X + 32, Y: r.Y + dialogBarH + 38, W: r.W - 64, H: 40}
	drawInputBox(screen, box)
	drawTextLeft(screen, d.name+"|", w.bodyFace, box.X+12, box.Y+box.H/2, textDark)

	hintY := box.Y + box.H + 22
	switch {
	case d.message != "":
		drawTextLeft(screen, d.message, w.smallFace, box.X, hintY, textError)
	case slices.Contains(d.names, strings.TrimSpace(d.name)):
		drawTextLeft(screen, "This name exists: it will be replaced.", w.smallFace, box.X, hintY, textMuted)
	default:
		drawTextLeft(screen, "Letters, digits, - and _ only", w.smallFace, box.X, hintY, textMuted)
	}

	save, cancel := d.saveButtons(r)
	drawButton(screen, save, "Save", greenButton)
	drawButton(screen, cancel, "Cancel", lightButton)
}
