package audio

import (
	"os"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/effects"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

var speakerInitialized bool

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

	if !speakerInitialized {
		if err := speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10)); err != nil {
			streamer.Close()
			f.Close()
			return err
		}
		speakerInitialized = true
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
		streamer.Close()
		f.Close()
	})))
	<-done
	return nil
}

// VolumeFromAmplitude maps accelerometer amplitude (0.0–1.0) to a beep volume offset (-5 to 0).
func VolumeFromAmplitude(amplitude float64) float64 {
	if amplitude > 1.0 {
		amplitude = 1.0
	}
	return -5.0 + (amplitude * 5.0)
}
