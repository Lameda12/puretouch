package accel_test

import (
	"testing"

	"github.com/Lameda12/puretouch/internal/accel"
)

func TestAboveThreshold(t *testing.T) {
	if !accel.AboveThreshold(0.1, 0.05) {
		t.Error("0.1 should be above threshold 0.05")
	}
}

func TestBelowThreshold(t *testing.T) {
	if accel.AboveThreshold(0.02, 0.05) {
		t.Error("0.02 should not be above threshold 0.05")
	}
}

func TestAmplitudeFromXYZ(t *testing.T) {
	amp := accel.AmplitudeFromXYZ(0.3, 0.4, 0.0)
	// sqrt(0.09 + 0.16) = sqrt(0.25) = 0.5
	if amp < 0.49 || amp > 0.51 {
		t.Errorf("got %f, want ~0.5", amp)
	}
}
