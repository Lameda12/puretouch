package audio

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

func Load(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading audio dir %s: %w", dir, err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.ToLower(filepath.Ext(e.Name())) == ".mp3" {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no audio files found in %s: add MP3s to get started", dir)
	}
	rand.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
	return files, nil
}

func Pick(files []string) (string, error) {
	if len(files) == 0 {
		return "", fmt.Errorf("no audio files to pick from")
	}
	return files[rand.Intn(len(files))], nil
}
