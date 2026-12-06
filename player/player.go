package player

import (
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

	sampleRate  beep.SampleRate
	length      time.Duration
	volumeValue float64
}

func New() *Player {
	return &Player{
		volumeValue: -4.0,
	}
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
		Base:     2.0,
		Volume:   p.volumeValue,
		Silent:   false,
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

func (p *Player) Volume() int {
	if p.volume == nil {
		return 0
	}

	return int((p.volumeValue + 7.0) / 7.0 * 100.0)
}

func (p *Player) UpdateVolume(step float64) {
	if p.volume == nil {
		return
	}

	const (
		minVolume float64 = -7.0
		maxVolume float64 = 0.0
	)

	speaker.Lock()
	defer speaker.Unlock()

	newVolume := p.volumeValue + step
	p.volumeValue = clamp(newVolume, minVolume, maxVolume)

	p.volume.Volume = p.volumeValue
	p.volume.Silent = newVolume <= minVolume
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

func clamp(value, min_, max_ float64) float64 {
	return min(max(value, min_), max_)
}
