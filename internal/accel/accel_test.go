package accel_test

import (
	"math"
	"testing"

	"github.com/Lameda12/puretouch/internal/accel"
)

func TestAboveThreshold(t *testing.T) {
	tests := []struct {
		amp, threshold float64
		want           bool
	}{
		{0.1, 0.05, true},
		{0.02, 0.05, false},
		{0.05, 0.05, true},  // exact boundary — must be true (>=)
		{0.0, 0.05, false},
		{1.0, 0.05, true},
	}
	for _, tt := range tests {
		got := accel.AboveThreshold(tt.amp, tt.threshold)
		if got != tt.want {
			t.Errorf("AboveThreshold(%v, %v) = %v, want %v", tt.amp, tt.threshold, got, tt.want)
		}
	}
}

func TestAmplitudeFromXYZ(t *testing.T) {
	tests := []struct {
		x, y, z float64
		want     float64
	}{
		{0.3, 0.4, 0.0, 0.5},
		{0.0, 0.0, 0.0, 0.0},
		{1.0, 0.0, 0.0, 1.0},
		{-0.3, -0.4, 0.0, 0.5}, // negative components still give positive magnitude
	}
	for _, tt := range tests {
		got := accel.AmplitudeFromXYZ(tt.x, tt.y, tt.z)
		if math.Abs(got-tt.want) > 0.001 {
			t.Errorf("AmplitudeFromXYZ(%v,%v,%v) = %v, want %v", tt.x, tt.y, tt.z, got, tt.want)
		}
	}
}
