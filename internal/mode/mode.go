package mode

import (
	"errors"
	"os"
	"path/filepath"
)

type Mode int

const (
	Chill Mode = iota
	Shame
	Funny
)

func AudioDir(m Mode, customDir string) string {
	if customDir != "" {
		return customDir
	}
	home, _ := os.UserHomeDir()
	names := map[Mode]string{
		Chill: "chill",
		Shame: "shame",
		Funny: "funny",
	}
	return filepath.Join(home, ".puretouch", names[m])
}

func ValidateFlags(shame, funny, chill bool) error {
	count := 0
	for _, f := range []bool{shame, funny, chill} {
		if f {
			count++
		}
	}
	if count > 1 {
		return errors.New("only one mode flag allowed at a time")
	}
	return nil
}

func FromFlags(shame, funny bool) Mode {
	if shame {
		return Shame
	}
	if funny {
		return Funny
	}
	return Chill
}
