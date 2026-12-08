package client

import (
	"image"
	"image/color"
	"math"
	"sync"
	"time"

	engine "simuresto/SimuResto/Engine"
	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const lightmapScale = 4

type sideColor struct{ r, g, b, a float64 }

var lightingCurve = [...]struct {
	hour        float64
	left, right sideColor
}{
	{0.0, sideColor{4, 8, 26, 224}, sideColor{3, 6, 22, 232}},
	{5.5, sideColor{8, 12, 34, 215}, sideColor{14, 18, 42, 198}},
	{7.0, sideColor{38, 44, 82, 110}, sideColor{180, 105, 52, 48}},
	{9.0, sideColor{24, 34, 64, 26}, sideColor{245, 220, 180, 10}},
	{12.0, sideColor{0, 0, 0, 0}, sideColor{0, 0, 0, 0}},
	{14.0, sideColor{0, 0, 0, 0}, sideColor{16, 22, 48, 14}},
	{16.3, sideColor{195, 96, 38, 46}, sideColor{30, 36, 80, 88}},
	{17.3, sideColor{165, 68, 34, 86}, sideColor{14, 20, 62, 158}},
	{18.0, sideColor{22, 20, 56, 168}, sideColor{8, 14, 42, 204}},
	{18.9, sideColor{6, 10, 32, 216}, sideColor{4, 8, 26, 228}},
	{20.0, sideColor{4, 8, 26, 224}, sideColor{3, 6, 22, 232}},
	{24.0, sideColor{4, 8, 26, 224}, sideColor{3, 6, 22, 232}},
}

var lightingAssets = sync.OnceValue(func() struct{ lightmap, grad, glow, pixel *ebiten.Image } {
	pixel := ebiten.NewImage(1, 1)
	pixel.Fill(color.White)

	const size = 128
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			dx, dy := (float64(x)+0.5-64)/64, (float64(y)+0.5-64)/64
			if d2 := dx*dx + dy*dy; d2 < 1 {
				img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, uint8((1 - d2) * (1 - d2) * 255)})
			}
		}
	}
	return struct{ lightmap, grad, glow, pixel *ebiten.Image }{
		lightmap: ebiten.NewImage(environment.Width/lightmapScale, environment.Height/lightmapScale),
		grad:     ebiten.NewImage(2, 1),
		glow:     ebiten.NewImageFromImage(img),
		pixel:    pixel,
	}
})

func DrawAmbientLighting(screen *ebiten.Image, snapshot engine.Snapshot) {
	clock := (snapshot.Settings.StartTime + snapshot.Duration) % (24 * time.Hour)
	if clock < 0 {
		clock += 24 * time.Hour
	}
	hour := clock.Hours()
	leftClr, rightClr := sampleDirectionalAmbient(hour)
	if max(leftClr.A, rightClr.A) <= 2 {
		return
	}

	assets := lightingAssets()
	lmW, lmH := float64(assets.lightmap.Bounds().Dx()), float64(assets.lightmap.Bounds().Dy())

	assets.grad.Set(0, 0, leftClr)
	assets.grad.Set(1, 0, rightClr)
	gradOp := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	gradOp.GeoM.Scale(lmW/2, lmH)
	assets.lightmap.Clear()
	assets.lightmap.DrawImage(assets.grad, gradOp)

	if sunset := max(0.0, 1-math.Abs(hour-17.1)/0.95); sunset > 0.01 {
		drawGlow(assets.lightmap, assets.glow, float32(lmW*0.04), float32(lmH*0.32), float32(lmW*0.30), 0.95, 0.45, 0.16, float32(sunset*0.18), ebiten.BlendLighter)
	}
	if sunrise := max(0.0, 1-math.Abs(hour-7.0)/0.95); sunrise > 0.01 {
		drawGlow(assets.lightmap, assets.glow, float32(lmW*0.96), float32(lmH*0.32), float32(lmW*0.28), 0.95, 0.55, 0.22, float32(sunrise*0.15), ebiten.BlendLighter)
	}

	avgAlpha := float64(int(leftClr.A)+int(rightClr.A)) / 2.0
	lampPower := min(1.0, avgAlpha/220.0*1.15)
	if snapshot.OperatingPhase == environment.OperatingBreak {
		lampPower *= 0.35
	}

	layout := snapshot.Layout
	rooms := indoorLitRegions(layout)
	inside := insideRegion(layout)

	for _, room := range rooms {
		op := &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationOut}
		op.GeoM.Scale(float64(room.Width/lightmapScale), float64(room.Height/lightmapScale))
		op.GeoM.Translate(float64(room.X/lightmapScale), float64(room.Y/lightmapScale))
		assets.lightmap.DrawImage(assets.pixel, op)
	}

	if lampPower > 0.05 {
		if len(layout.Doors) > 0 {
			d := layout.Doors[0]
			drawGlow(assets.lightmap, assets.glow, (d.X+d.Width/2)/lightmapScale, (d.Y+d.Height/2)/lightmapScale, 58.0/lightmapScale, 1, 1, 1, float32(0.72*lampPower), ebiten.BlendDestinationOut)
		}
		for wx := inside.X + 2*tile; wx+2*tile < inside.X+inside.Width; wx += 4 * tile {
			drawGlow(assets.lightmap, assets.glow, (wx+tile)/lightmapScale, (inside.Y+4)/lightmapScale, 44.0/lightmapScale, 1, 1, 1, float32(0.58*lampPower), ebiten.BlendDestinationOut)
		}
	}

	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(lightmapScale, lightmapScale)
	screen.DrawImage(assets.lightmap, op)

	indoorFactor := 0.12
	if snapshot.OperatingPhase == environment.OperatingBreak {
		indoorFactor = 0.38
	}
	indoorTint := color.NRGBA{
		R: uint8((int(leftClr.R) + int(rightClr.R)) / 2),
		G: uint8((int(leftClr.G) + int(rightClr.G)) / 2),
		B: uint8((int(leftClr.B) + int(rightClr.B)) / 2),
		A: uint8(math.Round(avgAlpha * indoorFactor)),
	}
	warmTint := color.NRGBA{R: 255, G: 215, B: 145, A: uint8(math.Round(12 * lampPower))}
	for _, room := range rooms {
		if indoorTint.A > 1 {
			vector.FillRect(screen, room.X, room.Y, room.Width, room.Height, indoorTint, false)
		}
		if warmTint.A > 1 {
			vector.FillRect(screen, room.X, room.Y, room.Width, room.Height, warmTint, false)
		}
	}

	if lampPower > 0.12 {
		glowA := float32(0.11 * lampPower)
		if len(layout.Doors) > 0 {
			d := layout.Doors[0]
			drawGlow(screen, assets.glow, d.X+d.Width/2, d.Y, 52, 1, 0.78, 0.42, glowA, ebiten.BlendLighter)
		}
		for wx := inside.X + 2*tile; wx+2*tile < inside.X+inside.Width; wx += 4 * tile {
			drawGlow(screen, assets.glow, wx+tile, inside.Y, 36, 1, 0.78, 0.42, glowA*0.85, ebiten.BlendLighter)
		}
	}
}

func indoorLitRegions(layout engine.LayoutSnapshot) [3]environment.Region {
	hall := hallRegion(layout)
	inside := insideRegion(layout)
	kitchen := layout.KitchenRegion
	backTop := inside.Y + inside.Height
	return [3]environment.Region{
		{X: hall.X, Y: hall.Y, Width: hall.Width + 2*tile, Height: hall.Height},
		{X: inside.X, Y: inside.Y + tile, Width: inside.Width, Height: inside.Height - tile},
		{X: kitchen.X, Y: backTop, Width: kitchen.Width, Height: max(0, kitchen.Y-backTop)},
	}
}

func sampleDirectionalAmbient(hour float64) (color.NRGBA, color.NRGBA) {
	lerp := func(a, b sideColor, t float64) color.NRGBA {
		return color.NRGBA{
			uint8(math.Round(a.r + (b.r-a.r)*t)),
			uint8(math.Round(a.g + (b.g-a.g)*t)),
			uint8(math.Round(a.b + (b.b-a.b)*t)),
			uint8(math.Round(a.a + (b.a-a.a)*t)),
		}
	}
	for i := 1; i < len(lightingCurve); i++ {
		a, b := lightingCurve[i-1], lightingCurve[i]
		if hour <= b.hour {
			t := (hour - a.hour) / (b.hour - a.hour)
			t = t * t * (3 - 2*t)
			return lerp(a.left, b.left, t), lerp(a.right, b.right, t)
		}
	}
	return color.NRGBA{}, color.NRGBA{}
}

func drawGlow(dst, glow *ebiten.Image, cx, cy, radius, r, g, b, alpha float32, blend ebiten.Blend) {
	scale := float64(radius*2) / float64(glow.Bounds().Dx())
	op := &ebiten.DrawImageOptions{Blend: blend, Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(cx-radius), float64(cy-radius))
	op.ColorScale.Scale(r, g, b, 1)
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(glow, op)
}
