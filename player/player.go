package player

import (
	"time"

	"github.com/g1fttt/mfp-cli/stream"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

type Player struct {
	streamer beep.StreamSeekCloser
}

func New() *Player {
	return &Player{
		streamer: nil,
	}
}

func (p *Player) UpdateResource(url string, size int64) error {
	resource := stream.NewFileResource(url, size)

	streamer, format, err := mp3.Decode(resource)
	if err != nil {
		resource.Close()

		return err
	}

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
	speaker.Lock()
	defer speaker.Unlock()

	if p.streamer != nil {
		p.streamer.Close()
	}

	p.streamer = streamer

	return nil
}

func (p *Player) Play() {
	speaker.Clear()
	speaker.Play(p.streamer)
}
