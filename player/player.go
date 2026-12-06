package player

import (
	"math"
	"time"

	"github.com/g1fttt/music-for-programming/stream"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/effects"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

type Player struct {
	streamer beep.StreamSeekCloser

	ctrl   *beep.Ctrl
	volume *effects.Volume

	sampleRate beep.SampleRate
	length     time.Duration
}

func (p *Player) UpdateResource(url string, size int64) error {
	p.Stop()

	resource, err := stream.NewMp3Resource(url, size)
	if err != nil {
		return err
	}

	// NOTE: mp3.Decode returns the same resource, but wrapped.
	//			 That is the reason why we don't call .Close() on it.
	streamer, format, err := mp3.Decode(resource)
	if err != nil {
		resource.Close()

		return err
	}

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
	speaker.Lock()
	defer speaker.Unlock()

	p.streamer = streamer

	p.ctrl = &beep.Ctrl{Streamer: p.streamer, Paused: false}
	p.volume = &effects.Volume{
		Streamer: p.ctrl,
		Base:     math.Pow(10.0, 1.0/20.0),
		Volume:   percentToDB(AppConfig.Player.Volume),
		Silent:   AppConfig.Player.Volume <= 0,
	}

	p.sampleRate = format.SampleRate
	p.length = time.Duration(resource.Length()) * time.Second

	return nil
}

func (p *Player) Play() {
	if p.streamer == nil {
		return
	}

	speaker.Clear()
	speaker.Play(p.volume)
}

func (p *Player) Stop() {
	speaker.Clear()

	if p.streamer != nil {
		p.streamer.Close()
	}

	p.streamer = nil
	p.ctrl = nil
	p.volume = nil

	p.length = 0
	p.sampleRate = 0
}

func (p *Player) UpdateVolume(step int) {
	if p.volume == nil {
		return
	}

	speaker.Lock()
	defer speaker.Unlock()

	volume := &AppConfig.Player.Volume

	*volume = clamp(*volume+step, 0, 100)
	newVolumeDB := percentToDB(*volume)

	p.volume.Volume = newVolumeDB
	p.volume.Silent = *volume == 0
}

func (p *Player) TogglePaused() {
	if p.ctrl == nil {
		return
	}

	speaker.Lock()
	defer speaker.Unlock()

	p.ctrl.Paused = !p.ctrl.Paused
}

func (p *Player) IsPaused() bool {
	if p.ctrl == nil {
		return false
	}

	return p.ctrl.Paused
}

func (p *Player) Position() time.Duration {
	if p.streamer == nil {
		return 0
	}

	return p.sampleRate.D(p.streamer.Position())
}

func (p *Player) Length() time.Duration {
	return p.length
}

func clamp(value, min_, max_ int) int {
	return min(max(value, min_), max_)
}

const (
	minDB = -50.0
	maxDB = -10.0
)

func percentToDB(percent int) float64 {
	if percent <= 0 {
		return minDB
	}

	return minDB + (float64(percent)/100)*(maxDB-minDB)
}
