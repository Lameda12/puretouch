# puretouch Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build `puretouch`, a Go CLI for macOS Apple Silicon that detects physical touch/slap events via the built-in accelerometer and plays mode-specific MP3 audio responses (shame, funny, or chill/ASMR).

**Architecture:** Single Go binary. Cobra handles CLI flags. The accelerometer is polled via `github.com/taigrr/apple-silicon-accelerometer` (IOKit HID, requires sudo). On event detection above a threshold, a random MP3 is picked from the active mode's directory and played via `gopxl/beep`. Cooldown prevents overlapping playback.

**Tech Stack:** Go 1.21+, `github.com/spf13/cobra`, `github.com/charmbracelet/fang`, `github.com/taigrr/apple-silicon-accelerometer`, `github.com/gopxl/beep/v2`, macOS darwin/arm64 only.

---

## File Map

| File | Responsibility |
|------|---------------|
| `main.go` | Entry point — calls `cmd.Execute()` |
| `cmd/root.go` | Cobra root command, all flag definitions, wires subsystems together |
| `internal/mode/mode.go` | Mode constants (`Shame`, `Funny`, `Chill`), audio dir resolution, flag conflict validation |
| `internal/audio/loader.go` | Scans a directory for `.mp3` files, returns a shuffled slice |
| `internal/audio/player.go` | Opens, decodes, and plays a single MP3 file via beep; supports volume scaling and speed |
| `internal/accel/accel.go` | Wraps the accelerometer library, emits `Event{Amplitude float64}` on a channel |
| `internal/accel/accel_test.go` | Unit tests for amplitude threshold filtering |
| `internal/audio/loader_test.go` | Unit tests for directory scanning and error cases |
| `internal/mode/mode_test.go` | Unit tests for dir resolution and flag conflict detection |

---

## Task 1: Initialize Go module and project structure

**Files:**
- Create: `main.go`
- Create: `go.mod`
- Create: `cmd/root.go`
- Create: `internal/mode/mode.go`
- Create: `internal/audio/loader.go`
- Create: `internal/audio/player.go`
- Create: `internal/accel/accel.go`

- [ ] **Step 1: Initialize the Go module**

```bash
cd /Users/amadi/puretouch
go mod init github.com/Lameda12/puretouch
```

Expected output: `go: creating new go.mod: module github.com/Lameda12/puretouch`

- [ ] **Step 2: Create directory structure**

```bash
mkdir -p cmd internal/mode internal/audio internal/accel
```

- [ ] **Step 3: Create `main.go`**

```go
package main

import "github.com/Lameda12/puretouch/cmd"

func main() {
	cmd.Execute()
}
```

- [ ] **Step 4: Create stub `cmd/root.go`**

```go
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "puretouch",
	Short: "Touch your MacBook. Hear its feelings.",
	RunE:  run,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	fmt.Println("puretouch starting…")
	return nil
}
```

- [ ] **Step 5: Add dependencies**

```bash
go get github.com/spf13/cobra@latest
go get github.com/charmbracelet/fang@latest
go get github.com/taigrr/apple-silicon-accelerometer@latest
go get github.com/gopxl/beep/v2@latest
```

- [ ] **Step 6: Verify it builds**

```bash
go build ./...
```

Expected: no output, no errors.

- [ ] **Step 7: Commit**

```bash
git add .
git commit -m "feat: initialize go module and project skeleton"
```

---

## Task 2: Mode package — constants, dir resolution, flag validation

**Files:**
- Create: `internal/mode/mode.go`
- Create: `internal/mode/mode_test.go`

- [ ] **Step 1: Write the failing tests**

```go
// internal/mode/mode_test.go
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
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./internal/mode/...
```

Expected: FAIL — `mode` package not found.

- [ ] **Step 3: Implement `internal/mode/mode.go`**

```go
package mode

import (
	"errors"
	"path/filepath"
	"os"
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
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./internal/mode/... -v
```

Expected: all PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/mode/
git commit -m "feat: add mode package with dir resolution and flag validation"
```

---

## Task 3: Audio loader — scan directory for MP3s

**Files:**
- Create: `internal/audio/loader.go`
- Create: `internal/audio/loader_test.go`

- [ ] **Step 1: Write the failing tests**

```go
// internal/audio/loader_test.go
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
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./internal/audio/...
```

Expected: FAIL — `audio` package not found.

- [ ] **Step 3: Implement `internal/audio/loader.go`**

```go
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
		return nil, fmt.Errorf("no audio files found in %s. Add MP3s to get started", dir)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.ToLower(filepath.Ext(e.Name())) == ".mp3" {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no audio files found in %s. Add MP3s to get started", dir)
	}
	rand.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
	return files, nil
}

func Pick(files []string) string {
	return files[rand.Intn(len(files))]
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./internal/audio/... -v
```

Expected: all PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/audio/loader.go internal/audio/loader_test.go
git commit -m "feat: add audio loader with mp3 scanning and random pick"
```

---

## Task 4: Audio player — MP3 decode and playback

**Files:**
- Create: `internal/audio/player.go`

> Note: `gopxl/beep` requires a real audio device; this package is not unit-tested but will be integration-verified in Task 7. The player is kept minimal and focused.

- [ ] **Step 1: Implement `internal/audio/player.go`**

```go
package audio

import (
	"os"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/gopxl/beep/v2/effects"
)

const sampleRate = beep.SampleRate(44100)

var speakerInitialized bool

func Play(path string, volume float64, speed float64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}

	streamer, format, err := mp3.Decode(f)
	if err != nil {
		f.Close()
		return err
	}

	if !speakerInitialized {
		if err := speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10)); err != nil {
			streamer.Close()
			f.Close()
			return err
		}
		speakerInitialized = true
	}

	resampled := beep.Resample(4, format.SampleRate, beep.SampleRate(int(float64(format.SampleRate)*speed)), streamer)

	vol := &effects.Volume{
		Streamer: resampled,
		Base:     2,
		Volume:   volume,
		Silent:   false,
	}

	done := make(chan struct{})
	speaker.Play(beep.Seq(vol, beep.Callback(func() {
		close(done)
		streamer.Close()
		f.Close()
	})))
	<-done
	return nil
}

// VolumeFromAmplitude maps accelerometer amplitude (0.0–1.0) to a beep volume offset (-5 to 0).
func VolumeFromAmplitude(amplitude float64) float64 {
	if amplitude > 1.0 {
		amplitude = 1.0
	}
	return -5.0 + (amplitude * 5.0)
}
```

- [ ] **Step 2: Build to verify no compile errors**

```bash
go build ./...
```

Expected: no errors.

- [ ] **Step 3: Commit**

```bash
git add internal/audio/player.go
git commit -m "feat: add audio player with volume scaling and speed control"
```

---

## Task 5: Accelerometer wrapper — emit events on threshold

**Files:**
- Create: `internal/accel/accel.go`
- Create: `internal/accel/accel_test.go`

- [ ] **Step 1: Write the failing tests**

```go
// internal/accel/accel_test.go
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
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./internal/accel/...
```

Expected: FAIL — `accel` package not found.

- [ ] **Step 3: Implement `internal/accel/accel.go`**

```go
package accel

import (
	"math"
	"time"

	accelerometer "github.com/taigrr/apple-silicon-accelerometer"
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
// Blocks until ctx is cancelled. Call with go Listen(...).
func Listen(threshold float64, cooldown time.Duration, ch chan<- Event) {
	sensor := accelerometer.New()
	last := time.Time{}
	for {
		data, err := sensor.Read()
		if err != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		amp := AmplitudeFromXYZ(float64(data.X), float64(data.Y), float64(data.Z))
		now := time.Now()
		if AboveThreshold(amp, threshold) && now.Sub(last) >= cooldown {
			last = now
			ch <- Event{Amplitude: amp}
		}
		time.Sleep(10 * time.Millisecond)
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./internal/accel/... -v
```

Expected: all PASS.

- [ ] **Step 5: Build to verify no compile errors**

```bash
go build ./...
```

Expected: no errors.

- [ ] **Step 6: Commit**

```bash
git add internal/accel/
git commit -m "feat: add accelerometer wrapper with threshold filtering"
```

---

## Task 6: Wire CLI flags and main event loop in `cmd/root.go`

**Files:**
- Modify: `cmd/root.go`

- [ ] **Step 1: Replace `cmd/root.go` with full implementation**

```go
package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Lameda12/puretouch/internal/accel"
	"github.com/Lameda12/puretouch/internal/audio"
	"github.com/Lameda12/puretouch/internal/mode"
	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"
)

var (
	flagShame         bool
	flagFunny         bool
	flagChill         bool
	flagCustomDir     string
	flagCustomFiles   string
	flagCooldown      int
	flagMinAmplitude  float64
	flagFast          bool
	flagVolumeScaling bool
	flagSpeed         float64
)

var rootCmd = &cobra.Command{
	Use:   "puretouch",
	Short: "Touch your MacBook. Hear its feelings.",
	Long: `puretouch reads the Apple Silicon accelerometer and plays audio
responses when a touch or slap is detected.

Requires sudo for IOKit HID accelerometer access.`,
	RunE:          run,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := fang.Execute(rootCmd); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolVarP(&flagShame, "shame", "S", false, "Enable shame mode")
	rootCmd.Flags().BoolVarP(&flagFunny, "funny", "f", false, "Enable funny/meme mode")
	rootCmd.Flags().BoolVarP(&flagChill, "chill", "c", false, "Enable chill/ASMR mode (default)")
	rootCmd.Flags().StringVar(&flagCustomDir, "custom", "", "Path to custom MP3 directory")
	rootCmd.Flags().StringVar(&flagCustomFiles, "custom-files", "", "Comma-separated list of MP3 files")
	rootCmd.Flags().IntVar(&flagCooldown, "cooldown", 750, "Cooldown between responses in milliseconds")
	rootCmd.Flags().Float64Var(&flagMinAmplitude, "min-amplitude", 0.05, "Minimum amplitude threshold (0.0-1.0)")
	rootCmd.Flags().BoolVar(&flagFast, "fast", false, "Enable faster detection (shorter cooldown, higher sensitivity)")
	rootCmd.Flags().BoolVar(&flagVolumeScaling, "volume-scaling", false, "Scale playback volume by slap amplitude")
	rootCmd.Flags().Float64Var(&flagSpeed, "speed", 1.0, "Playback speed multiplier")
}

func run(cmd *cobra.Command, args []string) error {
	if os.Getuid() != 0 {
		return fmt.Errorf("puretouch requires sudo for accelerometer access")
	}

	if err := mode.ValidateFlags(flagShame, flagFunny, flagChill); err != nil {
		return err
	}

	m := mode.FromFlags(flagShame, flagFunny)

	cooldown := time.Duration(flagCooldown) * time.Millisecond
	minAmp := flagMinAmplitude
	if flagFast {
		cooldown = 300 * time.Millisecond
		minAmp = 0.03
	}

	var files []string
	if flagCustomFiles != "" {
		files = strings.Split(flagCustomFiles, ",")
	} else {
		dir := mode.AudioDir(m, flagCustomDir)
		var err error
		files, err = audio.Load(dir)
		if err != nil {
			return err
		}
	}

	modeName := map[mode.Mode]string{mode.Chill: "chill", mode.Shame: "shame", mode.Funny: "funny"}
	fmt.Printf("puretouch running in %s mode. Touch your MacBook…\n", modeName[m])

	ch := make(chan accel.Event, 1)
	go accel.Listen(minAmp, cooldown, ch)

	for event := range ch {
		path := audio.Pick(files)
		vol := 0.0
		if flagVolumeScaling {
			vol = audio.VolumeFromAmplitude(event.Amplitude)
		}
		if err := audio.Play(path, vol, flagSpeed); err != nil {
			fmt.Fprintf(os.Stderr, "play error: %v\n", err)
		}
	}
	return nil
}
```

- [ ] **Step 2: Build to verify it compiles**

```bash
go build ./...
```

Expected: no errors.

- [ ] **Step 3: Commit**

```bash
git add cmd/root.go
git commit -m "feat: wire CLI flags and main event loop"
```

---

## Task 7: Integration smoke test (manual)

> This task requires a real Apple Silicon Mac with sudo access and at least one MP3 in `~/.puretouch/chill/`.

- [ ] **Step 1: Set up a test sound**

```bash
mkdir -p ~/.puretouch/chill
# Copy any .mp3 file you have into ~/.puretouch/chill/
cp /path/to/any.mp3 ~/.puretouch/chill/test.mp3
```

- [ ] **Step 2: Build and run**

```bash
go build -o puretouch .
sudo ./puretouch --chill
```

Expected output:
```
puretouch running in chill mode. Touch your MacBook…
```

- [ ] **Step 3: Tap the MacBook and verify audio plays**

Gently tap the side of your MacBook. You should hear the MP3. Tap harder — with `--volume-scaling` added, it should play louder.

- [ ] **Step 4: Test shame mode**

```bash
mkdir -p ~/.puretouch/shame
cp /path/to/any.mp3 ~/.puretouch/shame/shame-bell.mp3
sudo ./puretouch --shame
```

Tap. You should hear shame-bell.mp3.

- [ ] **Step 5: Test error cases**

```bash
# No sudo
./puretouch
```
Expected: `puretouch requires sudo for accelerometer access`

```bash
# Conflicting flags
sudo ./puretouch --shame --funny
```
Expected: `only one mode flag allowed at a time`

```bash
# Empty dir
mkdir -p ~/.puretouch/funny
sudo ./puretouch --funny
```
Expected: `no audio files found in ~/.puretouch/funny. Add MP3s to get started`

- [ ] **Step 6: Commit**

```bash
git add .
git commit -m "feat: complete puretouch implementation"
```

---

## Task 8: README and distribution prep

**Files:**
- Create: `README.md`
- Create: `.gitignore`

- [ ] **Step 1: Create `.gitignore`**

```
puretouch
*.test
vendor/
```

- [ ] **Step 2: Create `README.md`**

```markdown
# puretouch

Touch your MacBook. Hear its feelings.

A macOS Apple Silicon CLI that reads the built-in accelerometer and plays audio responses when it detects a tap, slap, or shake. Three modes: shame, funny (meme sounds), and chill (ASMR).

## Requirements

- macOS Apple Silicon (M1+)
- Go 1.21+ (for `go install`)
- `sudo` (IOKit HID access)

## Install

    go install github.com/Lameda12/puretouch@latest

## Setup

Download free MP3s and place them in the appropriate directory:

    mkdir -p ~/.puretouch/shame ~/.puretouch/funny ~/.puretouch/chill

See the [recommended sound pack](docs/superpowers/specs/2026-04-18-puretouch-design.md#recommended-sound-pack) for named sounds and sources (Pixabay, Myinstants, Mixkit, Uppbeat — all free).

## Usage

    sudo puretouch               # chill/ASMR mode (default)
    sudo puretouch --shame       # disappointed sighs and shame bells
    sudo puretouch --funny       # vine boom, bruh, emotional damage
    sudo puretouch --custom /path/to/sounds   # your own MP3 folder

## All flags

    --shame            Shame mode
    --funny            Meme/funny mode
    --chill            ASMR/chill mode (default)
    --custom <dir>     Custom MP3 directory
    --custom-files     Comma-separated MP3 file list
    --cooldown <ms>    Cooldown between sounds (default 750)
    --min-amplitude    Sensitivity 0.0–1.0 (default 0.05)
    --fast             High sensitivity preset
    --volume-scaling   Harder hit = louder sound
    --speed <x>        Playback speed (default 1.0)

## Inspired by

[spank](https://github.com/taigrr/spank) by @taigrr
```

- [ ] **Step 3: Verify build one last time**

```bash
go build ./...
go test ./...
```

Expected: build passes, all unit tests pass.

- [ ] **Step 4: Final commit**

```bash
git add README.md .gitignore
git commit -m "docs: add README and gitignore"
```
