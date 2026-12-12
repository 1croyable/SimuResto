package main

import (
	"flag"
	"image/color"
	"log"
	"time"

	client "simuresto/SimuResto/Client"
	engine "simuresto/SimuResto/Engine"
	environment "simuresto/SimuResto/Environment"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Game struct {
	Simulation    *engine.Game
	Settings      environment.Settings
	Mode          client.ScreenMode
	tickRemainder int64
	showStats     bool
	showGizmos    bool
	frameLimiter  client.FrameLimiter
	SettingsPage  *client.SettingsPage
	pausedSpeed   float64
	volume        int
	audio         *client.GameAudio
	quitRequested bool
	inspector     client.Inspector
	blackout      client.Blackout

	windowWidth int
}

func (g *Game) Update() error {
	if g.quitRequested {
		if !g.audio.ButtonClickPlaying() {
			return ebiten.Termination
		}
		return nil
	}

	g.audio.UpdateCafeteria(g.Simulation)

	g.keepWindowShape()

	// process mouse button
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	x, y := ebiten.CursorPosition()

	// Toggle the gizmos and the statistics overlay
	if g.Mode == client.Running || g.Mode == client.Paused {
		if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
			g.showGizmos = !g.showGizmos
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
			g.showStats = !g.showStats
		}
	}

	switch g.Mode {
	case client.Home:
		if clicked {
			if client.HomeStartHit(x, y) {
				g.audio.PlayButtonClick()

				g.SettingsPage = client.NewSettingsPage(&g.Settings)
				g.Mode = client.Configuring
			} else if client.HomeQuitHit(x, y) {
				g.audio.PlayButtonClick()

				g.quitRequested = true
			}
		}
		return nil

	case client.Configuring:
		saved, canceled := g.SettingsPage.Update(g.audio.PlayButtonClick)

		if canceled {
			g.SettingsPage = nil
			g.Mode = client.Home
			return nil
		}

		if saved {
			g.SettingsPage = nil
			g.startSimulation()
		}

		return nil

	case client.Paused:
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.resumeSimulation()
			return nil
		}
		if clicked {
			switch {
			case client.PauseDecreaseHit(x, y):
				g.audio.PlayButtonClick()
				g.pausedSpeed = client.AdjustPauseSpeed(g.pausedSpeed, -1)
			case client.PauseIncreaseHit(x, y):
				g.audio.PlayButtonClick()
				g.pausedSpeed = client.AdjustPauseSpeed(g.pausedSpeed, +1)
			case client.PauseVolumeDecreaseHit(x, y):
				g.volume = client.AdjustPauseVolume(g.volume, -1)
				g.audio.SetMasterVolume(g.volume)
				g.audio.PlayButtonClick()
			case client.PauseVolumeIncreaseHit(x, y):
				g.volume = client.AdjustPauseVolume(g.volume, +1)
				g.audio.SetMasterVolume(g.volume)
				g.audio.PlayButtonClick()
			case client.PauseResumeHit(x, y):
				g.audio.PlayButtonClick()
				g.resumeSimulation()
			case client.PauseRestartHit(x, y):
				g.audio.PlayButtonClick()
				g.startSimulation()
			case client.PauseMainMenuHit(x, y):
				g.audio.PlayButtonClick()
				g.closeSimulation()
				g.Mode = client.Home
			}
		}
		return nil
	case client.Finished:
		if clicked {
			switch {
			case client.ResultsRestartHit(x, y):
				g.audio.PlayButtonClick()
				g.startSimulation()
			case client.ResultsMainMenuHit(x, y):
				g.audio.PlayButtonClick()
				g.closeSimulation()
				g.Mode = client.Home
			}
		}
		return nil
	}

	// pause
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.pausedSpeed = g.Simulation.World.SimulationSpeed
		g.Mode = client.Paused
		return nil
	}

	if clicked && g.Simulation != nil {
		g.inspector.HandleClick(x, y, g.Simulation.Snapshot())
	}

	// Advance simulated time
	speed := g.Simulation.World.SimulationSpeed

	g.tickRemainder += int64(float64(time.Second) * speed)

	rate := int64(g.Settings.TicksPerSecond)
	dt := time.Duration(g.tickRemainder / rate)
	g.tickRemainder %= rate

	// update
	g.Simulation.Step(dt)

	if g.blackout.Active() {
		if g.blackout.Update() {
			g.Simulation.SkipBreak()
		}
		return nil
	}

	if g.Simulation.Finished() {
		g.Mode = client.Finished
	}

	if g.Simulation.CanSkipBreak() {
		g.blackout.Start("Dinner service")
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.frameLimiter.Wait(max(1, g.Settings.FramesPerSecond))

	screen.Fill(color.White)

	if g.Mode == client.Home {
		client.DrawHomeScreen(screen)
		return
	}

	if g.Mode == client.Configuring {
		client.DrawHomeScreen(screen)
		g.SettingsPage.Draw(screen)
		return
	}

	// Read the cached snapshot from Engine.
	snapshot := g.Simulation.Snapshot()
	client.DrawFloorplan(screen, snapshot)
	client.DrawTrayCarousel(screen, snapshot.Layout.WasteRegion, snapshot)

	client.DrawStudents(screen, snapshot)
	client.DrawAmbientLighting(screen, snapshot)

	// F2 gizmos
	if g.showGizmos {
		client.DrawGizmos(screen, snapshot)
	}

	g.inspector.Draw(screen, snapshot)

	// F3 statistics
	if g.showStats {
		client.DrawStats(screen, snapshot)
	}

	g.blackout.Draw(screen)
	// Pause menu
	if g.Mode == client.Paused {
		client.DrawPauseMenu(screen, g.pausedSpeed, g.volume)
	}

	// Results page
	if g.Mode == client.Finished {
		client.DrawResults(screen, snapshot)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return environment.Width, environment.Height
}

func (g *Game) resumeSimulation() {
	if g.Simulation != nil {
		g.Simulation.SetSimulationSpeed(g.pausedSpeed, g.Simulation.World)
	}
	g.Mode = client.Running
}

func (g *Game) startSimulation() {
	g.blackout.Reset()
	g.closeSimulation()

	ebiten.SetTPS(g.Settings.TicksPerSecond)
	world := environment.New(g.Settings)

	g.Simulation = engine.NewGame(world)

	g.tickRemainder = 0
	g.Mode = client.Running
}

func (g *Game) closeSimulation() {
	g.blackout.Reset()
	g.inspector.Clear()
	if g.Simulation != nil {
		g.Simulation.Close()
		g.Simulation = nil
	}
	g.tickRemainder = 0
}

func (g *Game) keepWindowShape() {
	if ebiten.IsFullscreen() || ebiten.IsWindowMaximized() {
		return
	}

	width, height := ebiten.WindowSize()

	if width == g.windowWidth {
		width = height * environment.Width / environment.Height
	} else {
		height = width * environment.Height / environment.Width
	}

	g.windowWidth = width
	if w, h := ebiten.WindowSize(); w != width || h != height {
		ebiten.SetWindowSize(width, height)
	}
}

func fittedWindowSize() (int, int) {
	screenWidth, screenHeight := ebiten.Monitor().Size()

	scale := min(1, 0.95*float64(screenWidth)/environment.Width, 0.85*float64(screenHeight)/environment.Height)

	return int(environment.Width * scale), int(environment.Height * scale)
}

func main() {
	flag.Parse()
	if *batchMode {
		runBatchFromFlags()
		return
	}
	settings := environment.DefaultSettings()

	gameAudio, err := client.NewGameAudio()
	if err != nil {
		log.Fatal(err)
	}

	game := &Game{
		Settings: settings,
		Mode:     client.Home,
		volume:   100,
		audio:    gameAudio,
	}

	ebiten.SetWindowSize(fittedWindowSize())
	ebiten.SetWindowTitle("SimuResto")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(settings.TicksPerSecond)
	ebiten.SetVsyncEnabled(false)

	err = ebiten.RunGame(game)

	gameAudio.Stop()

	game.closeSimulation()
	if err != nil {
		log.Fatal(err)
	}
}
