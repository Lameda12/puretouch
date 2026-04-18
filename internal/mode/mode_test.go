package mode_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Lameda12/puretouch/internal/mode"
)

func TestAudioDir_Chill(t *testing.T) {
	home, _ := os.UserHomeDir()
	got := mode.AudioDir(mode.Chill, "")
	want := filepath.Join(home, ".puretouch", "chill")
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestAudioDir_Shame(t *testing.T) {
	home, _ := os.UserHomeDir()
	got := mode.AudioDir(mode.Shame, "")
	want := filepath.Join(home, ".puretouch", "shame")
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestAudioDir_CustomOverride(t *testing.T) {
	got := mode.AudioDir(mode.Funny, "/tmp/mysounds")
	if got != "/tmp/mysounds" {
		t.Errorf("got %q want /tmp/mysounds", got)
	}
}

func TestValidateFlags_Conflict(t *testing.T) {
	err := mode.ValidateFlags(true, true, false)
	if err == nil {
		t.Error("expected error for conflicting flags, got nil")
	}
}

func TestValidateFlags_NoConflict(t *testing.T) {
	err := mode.ValidateFlags(true, false, false)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
