package audio_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Lameda12/puretouch/internal/audio"
)

func TestLoad_ReturnsMP3s(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.mp3", "b.mp3", "c.txt"} {
		os.WriteFile(filepath.Join(dir, name), []byte{}, 0644)
	}
	files, err := audio.Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 2 {
		t.Errorf("got %d files, want 2", len(files))
	}
}

func TestLoad_EmptyDir_ReturnsError(t *testing.T) {
	dir := t.TempDir()
	_, err := audio.Load(dir)
	if err == nil {
		t.Error("expected error for empty dir, got nil")
	}
}

func TestLoad_MissingDir_ReturnsError(t *testing.T) {
	_, err := audio.Load("/nonexistent/path/puretouch")
	if err == nil {
		t.Error("expected error for missing dir, got nil")
	}
}
