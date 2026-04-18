package audio

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/effects"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

var (
	speakerOnce sync.Once
	speakerErr  error
)

func initSpeaker(sampleRate beep.SampleRate) error {
	speakerOnce.Do(func() {
		speakerErr = speaker.Init(sampleRate, sampleRate.N(time.Second/10))
	})
	return speakerErr
}

func Play(path string, volume float64, speed float64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}

	streamer, format, err := mp3.Decode(f)
	if err != nil {
		f.Close()
		return err
	}

	if err := initSpeaker(format.SampleRate); err != nil {
		streamer.Close()
		f.Close()
		return fmt.Errorf("speaker init: %w", err)
	}

	resampled := beep.Resample(4, format.SampleRate, beep.SampleRate(int(float64(format.SampleRate)*speed)), streamer)

	vol := &effects.Volume{
		Streamer: resampled,
		Base:     2,
		Volume:   volume,
		Silent:   false,
	}

	done := make(chan struct{})
	speaker.Play(beep.Seq(vol, beep.Callback(func() {
		close(done)
	})))
	<-done
	streamer.Close()
	f.Close()
	return nil
}

// VolumeFromAmplitude maps accelerometer amplitude (0.0–1.0) to a beep volume offset (-5 to 0).
func VolumeFromAmplitude(amplitude float64) float64 {
	if amplitude < 0 {
		amplitude = 0
	}
	if amplitude > 1.0 {
		amplitude = 1.0
	}
	return -5.0 + (amplitude * 5.0)
}
