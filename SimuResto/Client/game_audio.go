package client

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"math"
	"time"

	agents "simuresto/SimuResto/Agents"
	engine "simuresto/SimuResto/Engine"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

//go:embed assets/music/LobbyTime.mp3
var lobbyTimeAudio []byte

//go:embed assets/music/66789__viatorci__cafeterialight.wav
var cafeteriaAudio []byte

//go:embed assets/SFX/button_click.ogg
var buttonClickAudio []byte

const (
	audioSampleRate = 44100
	musicVolume     = 0.35
	buttonVolume    = 0.45

	quietCafeteriaVolume = 0.03
	peakCafeteriaVolume  = 3.00
	cafeteriaFadeTime    = 750 * time.Millisecond
)

type GameAudio struct {
	music, cafeteria, button *audio.Player
	lastMixUpdate            time.Time
	VolumeFactor             float64
	cafeteriaBGMBaseVolume   float64
}

func NewGameAudio() (*GameAudio, error) {
	musicStream, err := mp3.DecodeWithSampleRate(audioSampleRate, bytes.NewReader(lobbyTimeAudio))
	if err != nil {
		return nil, fmt.Errorf("decode Lobby Time: %w", err)
	}

	cafeteriaStream, err := wav.DecodeWithSampleRate(audioSampleRate, bytes.NewReader(cafeteriaAudio))
	if err != nil {
		return nil, fmt.Errorf("decode cafeteria ambience: %w", err)
	}

	buttonStream, err := vorbis.DecodeWithSampleRate(audioSampleRate, bytes.NewReader(buttonClickAudio))
	if err != nil {
		return nil, fmt.Errorf("decode button click: %w", err)
	}

	buttonPCM, err := io.ReadAll(buttonStream)
	if err != nil {
		return nil, fmt.Errorf("read button click: %w", err)
	}

	ctx := audio.NewContext(audioSampleRate)
	music, err := ctx.NewPlayer(audio.NewInfiniteLoop(musicStream, musicStream.Length()))
	if err != nil {
		return nil, fmt.Errorf("create music player: %w", err)
	}

	// 100 ms of stereo 16-bit PCM
	const loopBlendBytes = audioSampleRate / 10 * 4

	cafeteria, err := ctx.NewPlayer(audio.NewInfiniteLoop(cafeteriaStream, cafeteriaStream.Length()-loopBlendBytes))
	if err != nil {
		return nil, fmt.Errorf("create cafeteria player: %w", err)
	}

	button := ctx.NewPlayerFromBytes(buttonPCM)

	music.SetVolume(musicVolume)
	cafeteria.SetVolume(0)
	button.SetVolume(buttonVolume)
	music.Play()
	cafeteria.Play()

	return &GameAudio{
		music:         music,
		cafeteria:     cafeteria,
		button:        button,
		lastMixUpdate: time.Now(),
		VolumeFactor:  1,
	}, nil
}

func (a *GameAudio) SetMasterVolume(percent int) {
	percent = max(0, min(100, percent))
	a.VolumeFactor = float64(percent) / 100
	a.music.SetVolume(musicVolume * a.VolumeFactor)
	a.button.SetVolume(buttonVolume * a.VolumeFactor)
	a.cafeteria.SetVolume(a.cafeteriaBGMBaseVolume * a.VolumeFactor)
}

func (a *GameAudio) PlayButtonClick() {
	_ = a.button.Rewind()
	a.button.Play()
}

func (a *GameAudio) ButtonClickPlaying() bool {
	return a.button.IsPlaying()
}

func (a *GameAudio) Stop() {
	a.button.PauseAndStopReading()
	a.cafeteria.PauseAndStopReading()
	a.music.PauseAndStopReading()
}

func (a *GameAudio) UpdateCafeteria(simulation *engine.Game) {
	seated, seats := 0, 0

	if simulation != nil {
		seats = len(simulation.World.SeatOwners)
		for i := range simulation.World.StudentStates {
			if simulation.World.StudentStates[i].Status == agents.Dining {
				seated++
			}
		}
	}

	now := time.Now()
	fade := 1 - math.Exp(-float64(now.Sub(a.lastMixUpdate))/float64(cafeteriaFadeTime))
	a.lastMixUpdate = now
	target := cafeteriaVolume(seated, seats)
	volume := a.cafeteriaBGMBaseVolume + (target-a.cafeteriaBGMBaseVolume)*fade
	if math.Abs(volume-target) < 0.001 {
		volume = target
	}
	a.cafeteriaBGMBaseVolume = volume
	a.cafeteria.SetVolume(a.cafeteriaBGMBaseVolume * a.VolumeFactor)
}

func cafeteriaVolume(seated, seats int) float64 {
	if seated <= 5 {
		return 0
	}

	progress := float64(seated-5) / float64(seats-5)
	smooth := progress * progress * (3 - 2*progress)

	return quietCafeteriaVolume + (peakCafeteriaVolume-quietCafeteriaVolume)*smooth
}
