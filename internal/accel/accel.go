package accel

import (
	"math"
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

// Listen polls the accelerometer shared memory ring buffer and sends events
// above threshold to ch. Blocks forever. Call with go Listen(...).
func Listen(threshold float64, cooldown time.Duration, ch chan<- Event) {
	ring, err := shm.OpenRing(shm.NameAccel)
	if err != nil {
		// sensor daemon not running; retry until available
		for err != nil {
			time.Sleep(500 * time.Millisecond)
			ring, err = shm.OpenRing(shm.NameAccel)
		}
	}
	defer ring.Close()

	var lastTotal uint64
	last := time.Time{}
	for {
		samples, total := ring.ReadNew(lastTotal, shm.AccelScale)
		lastTotal = total
		for _, s := range samples {
			amp := AmplitudeFromXYZ(s.X, s.Y, s.Z)
			now := time.Now()
			if AboveThreshold(amp, threshold) && now.Sub(last) >= cooldown {
				last = now
				ch <- Event{Amplitude: amp}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}
