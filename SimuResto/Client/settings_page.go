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

type SettingsPage struct {
	settings *environment.Settings
	backup   environment.Settings
	fields   []environment.SettingField
	groups   []string
	folded   map[string]bool

	active int // fields of the value being edited, or -1

	firstVisible  int // rows are group headers
	buffer        string
	replaceOnType bool
	errorMessage  string
	notice        string // short message after saving or loading
	dialog        *configDialog
	choosing      bool // the open dialog picks the arrival profile
	editor        *arrivalEditor
	importer      *importDialog
}

type settingsRow struct {
	group string
	field int // Index into fields
}

var groupIcons = map[string]int{
	"Time": 0, "Students": 1, "Counters": 2, "Movement": 3, "Display": 4, "Lunch": 5, "Dinner": 6,
}

const (
	groupIndent = 28
	iconSize    = 16
)

var (
	configPanel    = centredRect((screenHeight-700)/2, 880, 700)
	configRowsY    = configPanel.Y + 134
	configRowH     = 30
	configRows     = 14
	configTable    = widgetRect{X: configPanel.X + 24, Y: configRowsY, W: configPanel.W - 48, H: configRows * configRowH}
	configValueX   = configPanel.X + 500
	configSave     = widgetRect{X: configPanel.centreX() - 230, Y: configPanel.Y + 622, W: 220, H: 56}
	configCancel   = widgetRect{X: configPanel.centreX() + 10, Y: configPanel.Y + 622, W: 220, H: 56}
	configSaveFile = widgetRect{X: configPanel.X + 24, Y: configPanel.Y + 630, W: 170, H: 40}
	configLoadFile = widgetRect{X: configPanel.X + configPanel.W - 24 - 170, Y: configPanel.Y + 630, W: 170, H: 40}
)

func NewSettingsPage(settings *environment.Settings) *SettingsPage {
	page := &SettingsPage{
		settings: settings,
		backup:   *settings,
		fields:   settings.Fields(),
		folded:   map[string]bool{},
		active:   -1,
	}

	for _, field := range page.fields {
		if !page.folded[field.Group] {
			page.groups = append(page.groups, field.Group)
			page.folded[field.Group] = true
		}
	}
	return page
}

// rows lists what the table shows
func (p *SettingsPage) rows() []settingsRow {
	var rows []settingsRow
	for _, group := range p.groups {
		rows = append(rows, settingsRow{group: group, field: -1})
		if p.folded[group] {
			continue
		}
		for i, field := range p.fields {
			if field.Group == group {
				rows = append(rows, settingsRow{group: group, field: i})
			}
		}
	}
	return rows
}

func (p *SettingsPage) fieldOrder() []int {
	var order []int
	for _, group := range p.groups {
		for i, field := range p.fields {
			if field.Group == group {
				order = append(order, i)
			}
		}
	}
	return order
}

func (p *SettingsPage) step(direction int) {
	order := p.fieldOrder()
	position := slices.Index(order, p.active)
	if position < 0 && direction < 0 {
		position = 0
	}
	p.focus(order[(position+direction+len(order))%len(order)])
}

// Commit the edited string through Environment.Settings.SetField.
func (p *SettingsPage) commit() bool {
	if p.active < 0 {
		return true
	}
	field := p.fields[p.active]
	if err := p.settings.SetField(field.Key, p.buffer); err != nil {
		p.errorMessage = err.Error()
		return false
	}
	p.fields = p.settings.Fields()
	p.errorMessage = ""
	return true
}

func (p *SettingsPage) focus(index int) {
	if index < 0 || index >= len(p.fields) || index == p.active {
		return
	}
	if !p.commit() {
		return
	}
	p.active = index
	p.buffer = p.fields[index].Value
	p.replaceOnType = true

	// unfold
	p.folded[p.fields[index].Group] = false
	row := slices.IndexFunc(p.rows(), func(r settingsRow) bool { return r.field == index })

	if row < p.firstVisible {
		p.firstVisible = row
	}

	if row >= p.firstVisible+configRows {
		p.firstVisible = row - configRows + 1
	}
}

func isChoice(field environment.SettingField) bool {
	return field.Key == "ArrivalProfile"
}

func (p *SettingsPage) openProfileDialog() {
	names := append([]string{environment.FormulaProfile}, environment.ListArrivalProfiles()...)
	p.dialog = newChoiceDialog("Arrival profile", names, p.settings.ArrivalProfile)
	p.choosing = true
}

func (p *SettingsPage) toggleBool(index int) {
	if !p.commit() {
		return
	}
	field := p.fields[index]
	next := "Yes"
	if field.Value == "Yes" {
		next = "No"
	}
	_ = p.settings.SetField(field.Key, next)
	p.fields = p.settings.Fields()
	p.active = index
	p.buffer = next
	p.replaceOnType = true
	p.errorMessage = ""
}

// clickRow folds or unfolds a group, toggles a bool, or focuses a value.
func (p *SettingsPage) clickRow(row settingsRow) {
	if row.field >= 0 {
		if p.fields[row.field].IsBool {
			p.toggleBool(row.field)
			return
		}
		p.focus(row.field)
		if isChoice(p.fields[row.field]) && p.active == row.field {
			p.openProfileDialog()
		}
		return
	}

	if p.active >= 0 && p.fields[p.active].Group == row.group {
		if !p.commit() {
			return
		}
		p.active = -1
	}
	p.folded[row.group] = !p.folded[row.group]
}

// openSaveDialog asks for a name; only valid settings can be saved.
func (p *SettingsPage) openSaveDialog() {
	if !p.commit() {
		return
	}
	if err := p.settings.Validate(); err != nil {
		p.errorMessage = err.Error()
		return
	}
	names, _ := environment.ListConfigs()
	p.dialog = newSaveDialog(names)
}

func (p *SettingsPage) openLoadDialog() {
	p.active = -1
	names, err := environment.ListConfigs()
	if err != nil {
		p.errorMessage = "Cannot read " + environment.ConfigDir + ": " + err.Error()
		return
	}
	p.dialog = newLoadDialog(names)
}

func (p *SettingsPage) updateDialog(playButtonClick func()) {
	p.dialog.Update(playButtonClick)
	if !p.dialog.done {
		return
	}
	dialog, choosing := p.dialog, p.choosing
	p.dialog, p.choosing = nil, false
	if choosing && dialog.action == "delete" {
		p.deleteProfile(dialog.choice)
		return
	}
	if !choosing && dialog.action == "delete" {
		p.deleteConfig(dialog.choice)
		return
	}
	if choosing && dialog.action == "import" {
		p.importer = &importDialog{}
		return
	}
	if choosing && dialog.action != "" {
		p.openArrivalEditor(dialog.action == "edit")
		return
	}
	if !dialog.confirmed {
		return
	}
	switch {
	case dialog.saving:
		p.saveConfig(dialog.choice)
	case choosing:
		p.chooseProfile(dialog.choice)
	default:
		p.loadConfig(dialog.choice)
	}
}

func (p *SettingsPage) openArrivalEditor(editCurrent bool) {
	profile := ""
	if editCurrent {
		profile = p.settings.ArrivalProfile
	}
	editor, err := newArrivalEditor(*p.settings, profile)
	if err != nil {
		p.errorMessage = err.Error()
		return
	}
	p.editor = editor
}

func (p *SettingsPage) deleteConfig(name string) {
	if err := environment.DeleteConfig(name); err != nil {
		p.errorMessage = err.Error()
		return
	}
	p.errorMessage = ""
	p.notice = "Deleted config " + name
	p.openLoadDialog()
}

func (p *SettingsPage) deleteProfile(name string) {
	if err := environment.DeleteArrivalProfile(name); err != nil {
		p.errorMessage = err.Error()
		return
	}
	if p.settings.ArrivalProfile == name {
		p.chooseProfile(environment.FormulaProfile)
	}
	p.notice = "Deleted table " + name
	p.openProfileDialog()
}

func (p *SettingsPage) updateImporter(playButtonClick func()) {
	p.importer.Update(*p.settings, playButtonClick)
	if !p.importer.done {
		return
	}
	name := p.importer.importedName
	p.importer = nil
	if name != "" {
		p.chooseProfile(name)
		p.notice = "Imported table " + name
	}
}

func (p *SettingsPage) updateEditor(playButtonClick func()) {
	p.editor.Update(playButtonClick)
	if !p.editor.done {
		return
	}
	editor := p.editor
	p.editor = nil
	if editor.saved {
		p.chooseProfile(editor.savedName)
		p.notice = "Saved table " + editor.savedName
	}
}

func (p *SettingsPage) chooseProfile(name string) {
	if err := p.settings.SetField("ArrivalProfile", name); err != nil {
		p.errorMessage = err.Error()
		return
	}
	p.fields = p.settings.Fields()
	if p.active >= 0 {
		p.buffer = p.fields[p.active].Value
	}
	p.errorMessage = ""
}

func (p *SettingsPage) saveConfig(name string) {
	if err := p.settings.SaveConfig(name); err != nil {
		p.errorMessage = err.Error()
		return
	}
	p.errorMessage = ""
	p.notice = "Saved " + name
}

// loadConfig keeps the settings unchanged if the file is not valid.
func (p *SettingsPage) loadConfig(name string) {
	if err := p.settings.LoadConfig(name); err != nil {
		p.errorMessage = "Load failed: " + err.Error()
		return
	}
	p.fields = p.settings.Fields()
	p.errorMessage = ""
	p.notice = "Loaded " + name
}

func (p *SettingsPage) Update(playButtonClick func()) (bool, bool) {
	if p.importer != nil {
		p.updateImporter(playButtonClick)
		return false, false
	}

	if p.editor != nil {
		p.updateEditor(playButtonClick)
		return false, false
	}

	if p.dialog != nil {
		p.updateDialog(playButtonClick)
		return false, false
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		*p.settings = p.backup
		return false, true
	}

	_, wheelY := ebiten.Wheel()
	if wheelY > 0 {
		p.firstVisible -= 3
	} else if wheelY < 0 {
		p.firstVisible += 3
	}

	rows := p.rows()
	p.firstVisible = max(0, min(p.firstVisible, len(rows)-configRows))

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		p.notice = ""

		if configSaveFile.contains(x, y) {
			playButtonClick()
			p.openSaveDialog()
			return false, false
		}

		if configLoadFile.contains(x, y) {
			playButtonClick()
			p.openLoadDialog()
			return false, false
		}

		if configSave.contains(x, y) {
			playButtonClick()
			if !p.commit() {
				return false, false
			}
			if err := p.settings.Validate(); err != nil {
				p.errorMessage = err.Error()
				return false, false
			}
			return true, false
		}

		if configCancel.contains(x, y) {
			playButtonClick()
			*p.settings = p.backup
			return false, true
		}

		if configTable.contains(x, y) {
			if index := p.firstVisible + (y-configRowsY)/configRowH; index < len(rows) {
				if rows[index].field < 0 || p.fields[rows[index].field].IsBool || isChoice(p.fields[rows[index].field]) {
					playButtonClick()
				}

				p.clickRow(rows[index])
			}
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyTab) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		p.step(+1)
	} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		p.step(-1)
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEnter) && p.active >= 0 {
		p.step(+1)
	}

	if p.active < 0 {
		return false, false
	}

	if p.fields[p.active].IsBool {
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
			inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) ||
			inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) {
			playButtonClick()
			p.toggleBool(p.active)
		}
		return false, false
	}

	if isChoice(p.fields[p.active]) {
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			playButtonClick()
			p.openProfileDialog()
		}
		return false, false
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		if p.replaceOnType {
			p.buffer = ""
		} else {
			chars := []rune(p.buffer)
			if len(chars) > 0 {
				p.buffer = string(chars[:len(chars)-1])
			}
		}
		p.replaceOnType = false
		p.errorMessage = ""
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDelete) {
		p.buffer = ""
		p.replaceOnType = false
		p.errorMessage = ""
	}

	for _, char := range ebiten.AppendInputChars(nil) {
		// All fields are numeric, durations or times. No free-form values.
		if !strings.ContainsRune("0123456789.-:+hmsunµ", char) {
			continue
		}
		if p.replaceOnType {
			p.buffer = ""
			p.replaceOnType = false
		}
		p.buffer += string(char)
		p.errorMessage = ""
	}

	return false, false
}

func (p *SettingsPage) Draw(screen *ebiten.Image) {
	w := widgetSprites()
	vector.FillRect(screen, 0, 0, screenWidth, screenHeight, overlay, false)
	drawPanel(screen, configPanel, "Simulation settings", 64)

	left := configTable.X + 20
	drawTextCentred(screen, "Click a category to open it  ·  Click a value to edit  ·  Tab / Enter: next field  ·  Wheel: scroll",
		w.smallFace, configPanel.centreX(), configPanel.Y+88, textMuted)
	drawTextLeft(screen, "Parameter", w.smallFace, left, configRowsY-14, textMuted)
	drawTextLeft(screen, "Value", w.smallFace, configValueX+12, configRowsY-14, textMuted)

	rows := p.rows()
	for line := range configRows {
		if p.firstVisible+line >= len(rows) {
			break
		}
		row := rows[p.firstVisible+line]
		y := configRowsY + line*configRowH
		if row.field < 0 {
			p.drawGroupHeader(screen, row.group, left, y)
		} else {
			p.drawFieldRow(screen, row.field, left+groupIndent, y)
		}
	}

	infoY := configTable.Y + configTable.H + 20
	if p.active >= 0 {
		drawTextLeft(screen, "Format: "+p.fields[p.active].Hint, w.smallFace, left, infoY, textMuted)
	}
	if p.errorMessage != "" {
		message := p.errorMessage
		if len(message) > 103 {
			message = message[:103]
		}
		drawTextLeft(screen, message, w.smallFace, left, infoY+24, textError)
	} else if p.notice != "" {
		drawTextLeft(screen, p.notice, w.smallFace, left, infoY+24, textMuted)
	}

	drawButton(screen, configSave, "Save & Start", greenButton)
	drawButton(screen, configCancel, "Cancel", lightButton)
	drawButton(screen, configSaveFile, "Save config", lightButton)
	drawButton(screen, configLoadFile, "Load config", lightButton)

	if p.dialog != nil {
		p.dialog.Draw(screen)
	}

	if p.editor != nil {
		p.editor.Draw(screen)
	}

	if p.importer != nil {
		p.importer.Draw(screen)
	}
}

func (p *SettingsPage) drawGroupHeader(screen *ebiten.Image, group string, left, y int) {
	w := widgetSprites()
	centreY := y + configRowH/2
	vector.FillRect(screen, float32(configTable.X), float32(y+1), float32(configTable.W), float32(configRowH-2), groupBand, false)

	drawFoldArrow(screen, left, centreY, p.folded[group])
	icon := groupIcons[group] * iconSize
	drawSprite(screen, subImage(w.settingsIcons, icon, 0, iconSize, iconSize), float32(left+14), float32(centreY-iconSize/2))
	drawTextLeft(screen, group, w.buttonFace, left+40, centreY, textDark)

	count := 0
	for _, field := range p.fields {
		if field.Group == group {
			count++
		}
	}
	drawTextLeft(screen, fmt.Sprintf("%d settings", count), w.smallFace, configValueX+12, centreY, textMuted)
}

func (p *SettingsPage) drawFieldRow(screen *ebiten.Image, index int, left, y int) {
	w := widgetSprites()
	field := p.fields[index]
	centreY := y + configRowH/2

	if index == p.active {
		vector.FillRect(screen, float32(configTable.X), float32(y), float32(configTable.W), float32(configRowH), rowActive, false)
	}

	label := field.Label

	if strings.Contains(field.Key, ".") {
		label = strings.TrimPrefix(strings.TrimPrefix(label, field.Group+" / "), field.Group+" ")
	}

	drawTextLeft(screen, label, w.bodyFace, left, centreY, textDark)

	box := widgetRect{X: configValueX, Y: y + 3, W: configTable.X + configTable.W - 12 - configValueX, H: configRowH - 6}

	if field.IsBool {
		drawBoolToggle(screen, widgetRect{X: box.X, Y: box.Y, W: 120, H: box.H}, field.Value == "Yes")
		return
	}

	drawInputBox(screen, box)

	value := field.Value

	if index == p.active && !isChoice(field) {
		value = p.buffer + "|"
	}

	if len(value) > 38 {
		value = value[:38]
	}

	drawTextLeft(screen, value, w.bodyFace, box.X+12, centreY, textDark)
}

func drawBoolToggle(screen *ebiten.Image, r widgetRect, yes bool) {
	w := widgetSprites()
	drawInputBox(screen, r)

	half := r.W / 2
	knobX := r.X + 2
	knobColor := color.RGBA{R: 72, G: 176, B: 102, A: 255}
	yesColor, noColor := color.Color(color.White), color.Color(textMuted)
	if !yes {
		knobX = r.X + half
		knobColor = color.RGBA{R: 132, G: 140, B: 158, A: 255}
		yesColor, noColor = textMuted, color.White
	}

	vector.FillRect(screen, float32(knobX), float32(r.Y+2), float32(half-2), float32(r.H-4), knobColor, false)
	drawTextCentred(screen, "Yes", w.smallFace, r.X+half/2, r.Y+r.H/2, yesColor)
	drawTextCentred(screen, "No", w.smallFace, r.X+half+half/2, r.Y+r.H/2, noColor)
}

func drawFoldArrow(screen *ebiten.Image, x, centreY int, folded bool) {
	const size = 5
	for i := range size {
		if folded {
			vector.FillRect(screen, float32(x+i), float32(centreY-size+1+i), 1, float32(2*(size-i)-1), textDark, false)
		} else {
			vector.FillRect(screen, float32(x-1+i), float32(centreY-size/2+i), float32(2*(size-i)-1), 1, textDark, false)
		}
	}
}
