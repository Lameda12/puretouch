package mode_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Lameda12/puretouch/internal/mode"
)

func TestAudioDir_Chill(t *testing.T) {
	home, _ := os.UserHomeDir()
	got, err := mode.AudioDir(mode.Chill, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(home, ".puretouch", "chill")
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestAudioDir_Shame(t *testing.T) {
	home, _ := os.UserHomeDir()
	got, err := mode.AudioDir(mode.Shame, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(home, ".puretouch", "shame")
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestAudioDir_Funny(t *testing.T) {
	home, _ := os.UserHomeDir()
	got, err := mode.AudioDir(mode.Funny, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(home, ".puretouch", "funny")
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestAudioDir_Sexy(t *testing.T) {
	home, _ := os.UserHomeDir()
	got, err := mode.AudioDir(mode.Sexy, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(home, ".puretouch", "sexy")
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestAudioDir_Motivation(t *testing.T) {
	home, _ := os.UserHomeDir()
	got, err := mode.AudioDir(mode.Motivation, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(home, ".puretouch", "motivation")
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestAudioDir_CustomOverride(t *testing.T) {
	got, err := mode.AudioDir(mode.Funny, "/tmp/mysounds")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/tmp/mysounds" {
		t.Errorf("got %q want /tmp/mysounds", got)
	}
}

func TestValidateFlags_Conflict(t *testing.T) {
	err := mode.ValidateFlags(true, true, false, false, false)
	if err == nil {
		t.Error("expected error for conflicting flags, got nil")
	}
}

func TestValidateFlags_NoConflict(t *testing.T) {
	err := mode.ValidateFlags(true, false, false, false, false)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateFlags_AllTrue(t *testing.T) {
	err := mode.ValidateFlags(true, true, true, true, true)
	if err == nil {
		t.Error("expected error for all-true flags, got nil")
	}
}

func TestFromFlags_Shame(t *testing.T) {
	if mode.FromFlags(true, false, false, false, false) != mode.Shame {
		t.Error("expected Shame")
	}
}

func TestFromFlags_Funny(t *testing.T) {
	if mode.FromFlags(false, true, false, false, false) != mode.Funny {
		t.Error("expected Funny")
	}
}

func TestFromFlags_Chill(t *testing.T) {
	if mode.FromFlags(false, false, true, false, false) != mode.Chill {
		t.Error("expected Chill")
	}
}

func TestFromFlags_Sexy(t *testing.T) {
	if mode.FromFlags(false, false, false, true, false) != mode.Sexy {
		t.Error("expected Sexy")
	}
}

func TestFromFlags_Motivation(t *testing.T) {
	if mode.FromFlags(false, false, false, false, true) != mode.Motivation {
		t.Error("expected Motivation")
	}
}

func TestFromFlags_DefaultChill(t *testing.T) {
	if mode.FromFlags(false, false, false, false, false) != mode.Chill {
		t.Error("expected Chill as default")
	}
}
