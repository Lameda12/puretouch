package accel

import (
	"context"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/taigrr/apple-silicon-accelerometer/shm"
)

type Event struct {
	Amplitude float64
}

func AboveThreshold(amplitude, threshold float64) bool {
	return amplitude >= threshold
}

func AmplitudeFromXYZ(x, y, z float64) float64 {
	return math.Sqrt(x*x + y*y + z*z)
}

// Listen polls the accelerometer and sends events above threshold to ch.
// Returns when ctx is cancelled. Call with go Listen(...).
func Listen(ctx context.Context, threshold float64, cooldown time.Duration, ch chan<- Event) {
	ring, err := shm.OpenRing(shm.NameAccel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "puretouch: accelerometer unavailable: %v\n", err)
		return
	}
	defer ring.Close()

	var lastTotal uint64
	last := time.Time{}
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		samples, total := ring.ReadNew(lastTotal, shm.AccelScale)
		lastTotal = total
		for _, s := range samples {
			amp := AmplitudeFromXYZ(s.X, s.Y, s.Z)
			now := time.Now()
			if AboveThreshold(amp, threshold) && now.Sub(last) >= cooldown {
				last = now
				select {
				case ch <- Event{Amplitude: amp}:
				default:
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}
