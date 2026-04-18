package accel

import (
	"context"
	"math"
	"time"

	"github.com/taigrr/apple-silicon-accelerometer/sensor"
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

// Listen creates the shm ring, starts the IOKit HID sensor worker, then
// polls the ring and sends events above threshold to ch.
// Returns when ctx is cancelled. Call with go Listen(...).
func Listen(ctx context.Context, threshold float64, cooldown time.Duration, ch chan<- Event) {
	ring, err := shm.CreateRing(shm.NameAccel)
	if err != nil {
		close(ch)
		return
	}
	defer ring.Close()
	defer ring.Unlink()

	sensorReady := make(chan struct{})
	sensorErr := make(chan error, 1)

	// sensor.Run blocks forever in CFRunLoop and must run on a locked OS thread.
	go func() {
		close(sensorReady)
		if err := sensor.Run(sensor.Config{AccelRing: ring}); err != nil {
			sensorErr <- err
		}
	}()

	select {
	case <-sensorReady:
	case err := <-sensorErr:
		_ = err
		close(ch)
		return
	}

	var lastTotal uint64
	last := time.Time{}
	for {
		select {
		case <-ctx.Done():
			return
		case err := <-sensorErr:
			_ = err
			close(ch)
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
