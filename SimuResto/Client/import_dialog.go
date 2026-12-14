package client

import (
	"io/fs"
	"path"
	"strings"

	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	importW = 560
	importH = 330
)

// importDialog waits for a CSV file dropped on the game window.
type importDialog struct {
	message      string
	done         bool
	importedName string
}

func (d *importDialog) rect() widgetRect {
	return centredRect((screenHeight-importH)/2, importW, importH)
}

func (d *importDialog) dropZone(r widgetRect) widgetRect {
	return widgetRect{X: r.X + 40, Y: r.Y + dialogBarH + 20, W: r.W - 80, H: 110}
}

func (d *importDialog) cancelButton(r widgetRect) widgetRect {
	return widgetRect{X: r.centreX() - 100, Y: r.Y + importH - 48 - 18, W: 200, H: 48}
}

func (d *importDialog) Update(settings environment.Settings, playButtonClick func()) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		d.done = true
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		if d.cancelButton(d.rect()).contains(x, y) {
			playButtonClick()
			d.done = true
			return
		}
	}

	files := ebiten.DroppedFiles()
	if files == nil {
		return
	}
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		d.message = err.Error()
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(path.Ext(entry.Name()), ".csv") {
			d.message = entry.Name() + " is not a .csv file"
			continue
		}
		data, err := fs.ReadFile(files, entry.Name())
		if err != nil {
			d.message = err.Error()
			continue
		}
		name, err := settings.ImportArrivalProfile(entry.Name(), data)
		if err != nil {
			d.message = err.Error()
			continue
		}
		d.importedName, d.done = name, true
		return
	}
}

func (d *importDialog) Draw(screen *ebiten.Image) {
	w := widgetSprites()
	r := d.rect()
	vector.FillRect(screen, 0, 0, screenWidth, screenHeight, overlay, false)
	drawPanel(screen, r, "Import arrival table", dialogBarH)

	zone := d.dropZone(r)
	const dash = 10
	for x := zone.X; x < zone.X+zone.W; x += 2 * dash {
		width := float32(min(dash, zone.X+zone.W-x))
		vector.FillRect(screen, float32(x), float32(zone.Y), width, 2, textMuted, false)
		vector.FillRect(screen, float32(x), float32(zone.Y+zone.H-2), width, 2, textMuted, false)
	}
	for y := zone.Y; y < zone.Y+zone.H; y += 2 * dash {
		height := float32(min(dash, zone.Y+zone.H-y))
		vector.FillRect(screen, float32(zone.X), float32(y), 2, height, textMuted, false)
		vector.FillRect(screen, float32(zone.X+zone.W-2), float32(y), 2, height, textMuted, false)
	}
	drawTextCentred(screen, "Drop a .csv file here", w.bodyFace, r.centreX(), zone.Y+zone.H/2-12, textDark)
	drawTextCentred(screen, "Drag it from your computer into this window", w.smallFace, r.centreX(), zone.Y+zone.H/2+20, textMuted)

	drawTextCentred(screen, "One row per slot: start,end,students   e.g. 12:00,12:30,300", w.smallFace,
		r.centreX(), zone.Y+zone.H+26, textMuted)

	if d.message != "" {
		message := d.message
		if len(message) > 80 {
			message = message[:80]
		}
		drawTextCentred(screen, message, w.smallFace, r.centreX(), zone.Y+zone.H+52, textError)
	}
	drawButton(screen, d.cancelButton(r), "Cancel", lightButton)
}
