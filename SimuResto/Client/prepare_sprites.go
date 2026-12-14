package client

import (
	"bytes"
	"embed"
	"image"
	"image/png"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/tiles/*.png assets/props/*.png assets/characters/*.png assets/widgets/*.png assets/widgets/*.ttf assets/cover/*.png
var assetFiles embed.FS

type spriteSet struct {
	floorYellow, floorSidewalk, floorAsphalt, wallWood *ebiten.Image
	fridge, fruit, bread, bush, plant, stairs          *ebiten.Image

	tray         *ebiten.Image
	kitchenDoor  *ebiten.Image
	fruitBasket  *ebiten.Image
	waterStation *ebiten.Image
	sauceStation *ebiten.Image

	// homescreen
	coverTitle, startButton, quitButton *ebiten.Image

	// character, each variant is 64 * 24 px
	bodies, eyes, outfitTops, outfitLegs, hair, staff *ebiten.Image
	staffSit                                          *ebiten.Image
}

var sprites = sync.OnceValue(func() *spriteSet {
	return &spriteSet{
		floorYellow:   loadSprite("tiles/floor_yellow.png"),
		floorSidewalk: loadSprite("tiles/floor_sidewalk.png"),
		floorAsphalt:  loadSprite("tiles/floor_asphalt.png"),
		wallWood:      loadSprite("tiles/wall_wood.png"),
		fridge:        loadSprite("props/fridge.png"),
		fruit:         loadSprite("props/fruit.png"),
		fruitBasket:   loadSprite("props/fruit_basket_empty.png"),
		bread:         loadSprite("props/bread.png"),
		bush:          loadSprite("props/bush.png"),
		plant:         loadSprite("props/plant.png"),
		stairs:        loadSprite("props/stairs.png"),
		tray:          loadSprite("props/tray.png"),
		kitchenDoor:   loadSprite("props/kitchen_door.png"),
		waterStation:  loadSprite("props/water_station.png"),
		sauceStation:  loadSprite("props/sauce_station.png"),
		coverTitle:    loadSprite("cover/title.png"),
		startButton:   loadSprite("cover/start_button.png"),
		quitButton:    loadSprite("cover/quit_button.png"),
		bodies:        loadSprite("characters/bodies.png"),
		eyes:          loadSprite("characters/eyes.png"),
		outfitTops:    loadSprite("characters/outfit_tops.png"),
		outfitLegs:    loadSprite("characters/outfit_legs.png"),
		hair:          loadSprite("characters/hair.png"),
		staff:         loadSprite("characters/staff.png"),
		staffSit:      loadSprite("characters/staff_sit.png"),
	}
})

func loadSprite(name string) *ebiten.Image {
	data, err := assetFiles.ReadFile("assets/" + name)
	if err != nil {
		panic(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return ebiten.NewImageFromImage(img)
}

func variantCount(sheet *ebiten.Image) int {
	return sheet.Bounds().Dy() / characterVariantHeight
}

func subImage(img *ebiten.Image, x, y, w, h int) *ebiten.Image {
	return img.SubImage(image.Rect(x, y, x+w, y+h)).(*ebiten.Image)
}
