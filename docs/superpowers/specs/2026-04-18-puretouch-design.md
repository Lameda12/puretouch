# puretouch — Design Spec

Date: 2026-04-18

## Overview

`puretouch` is a Go CLI for macOS Apple Silicon. It reads the built-in accelerometer via IOKit HID, detects touch/slap/shake events by amplitude threshold, and plays audio responses from local MP3 directories. Three personality modes are available via flags. Requires `sudo` for IOKit HID access.

Inspired by `github.com/taigrr/spank`.

## Modes

| Flag | Personality | Audio style |
|------|-------------|-------------|
| `--shame` | Disappointed, dramatic, guilt-inducing | Sighs, "tsk tsk", soap opera stings, whispered judgment |
| `--funny` | Absurd, chaotic, unpredictable | Cartoon boings, fart sounds, laugh tracks, random one-liners |
| `--chill` | Genuine ASMR relaxation (default) | Whispers, rain, glass taps, crackling fire, soft keyboard sounds |

Default mode when no flag is provided: `--chill`.

Only one mode flag may be active at a time.

## Audio

- Each mode reads MP3 files from a dedicated local directory:
  - `~/.puretouch/shame/`
  - `~/.puretouch/funny/`
  - `~/.puretouch/chill/`
- The user is responsible for installing audio files into these directories.
- Files are picked randomly on each trigger event.
- `--custom <dir>` overrides the mode directory with any user-supplied path.
- `--custom-files <file1,file2,...>` specifies an explicit comma-separated list of MP3 files.
- Amplitude scales playback volume when `--volume-scaling` is enabled: harder hits = louder audio.
- A cooldown period prevents audio overlap (default 750ms).

## CLI Flags

```
puretouch [--shame | --funny | --chill]
          [--custom <dir>]
          [--custom-files <file1,file2,...>]
          [--cooldown <ms>]
          [--min-amplitude <0.0-1.0>]
          [--fast]
          [--volume-scaling]
          [--speed <multiplier>]
          [--version]
```

| Flag | Default | Description |
|------|---------|-------------|
| `--shame` | off | Enable shame mode |
| `--funny` | off | Enable funny mode |
| `--chill` | on | Enable chill/ASMR mode (default) |
| `--custom` | — | Path to custom MP3 directory |
| `--custom-files` | — | Comma-separated list of MP3 files |
| `--cooldown` | 750 | Milliseconds between audio responses |
| `--min-amplitude` | 0.05 | Sensitivity threshold (lower = more sensitive) |
| `--fast` | off | Shorter cooldown + higher sensitivity preset |
| `--volume-scaling` | off | Scale volume by slap amplitude |
| `--speed` | 1.0 | Playback speed multiplier |
| `--version` | — | Print version and exit |

## Architecture

```
main.go
  └── cmd/root.go         — cobra root command, flag parsing
  └── internal/
        accel/accel.go    — IOKit HID accelerometer reader (cgo, darwin only)
        audio/player.go   — MP3 playback via gopxl/beep
        audio/loader.go   — Load and shuffle MP3s from directory
        mode/mode.go      — Mode constants and audio dir resolution
```

Single binary. No config file — all configuration is via flags. No network access.

## Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/taigrr/apple-silicon-accelerometer` | IOKit HID accelerometer access |
| `github.com/gopxl/beep/v2` | Audio playback (MP3 decode + speaker) |
| `github.com/spf13/cobra` | CLI flag parsing |
| `github.com/charmbracelet/fang` | Styled help output |

## Recommended Sound Pack

Named sounds the user should install per mode. All available free/royalty-free from Pixabay, Myinstants, Mixkit, or Uppbeat.

### `--shame` (`~/.puretouch/shame/`)

| Filename | Description | Source |
|----------|-------------|--------|
| `shame-bell.mp3` | Game of Thrones "shame!" bell ring | Myinstants / QuickSounds |
| `tsk-tsk.mp3` | Disapproving tongue click | Pixabay |
| `shame-on-you.mp3` | Male voice "Shame on you!" | Storyblocks |
| `sad-trombone.mp3` | Classic wah-wah fail horn | Pixabay / Mixkit |
| `deep-sigh.mp3` | Theatrical disappointed exhale | Pixabay |
| `nostalgia-critic-shame.mp3` | "For shame!!!" voice clip | Myinstants |
| `soap-opera-sting.mp3` | Dramatic orchestral stab | Uppbeat |
| `whispered-judgment.mp3` | Soft "I'm not angry, just disappointed" | Pixabay |

### `--funny` (`~/.puretouch/funny/`)

| Filename | Description | Source |
|----------|-------------|--------|
| `vine-boom.mp3` | The iconic Vine bass boom | Myinstants / Pixabay |
| `bruh.mp3` | Classic "bruh" voice drop | Myinstants |
| `fart-reverb.mp3` | Wet reverb fart | Pixabay |
| `cartoon-boing.mp3` | Spring boing SFX | Mixkit |
| `npc-hmm.mp3` | NPC ambient response sound | Myinstants |
| `skibidi.mp3` | Skibidi toilet intro clip | Myinstants |
| `illuminati.mp3` | Illuminati confirmed ding | Myinstants |
| `to-be-continued.mp3` | Roundabout bass hit | Myinstants |
| `emotional-damage.mp3` | "Emotional damage!" voice | Myinstants |
| `laugh-track.mp3` | Studio audience laughter | Mixkit |

### `--chill` (`~/.puretouch/chill/`)

| Filename | Description | Source |
|----------|-------------|--------|
| `rain-gentle.mp3` | Soft rain on window | Pixabay |
| `firecrackle.mp3` | Crackling fireplace | Pixabay |
| `keyboard-asmr.mp3` | Gentle mechanical keyboard taps | Pixabay |
| `glass-tap.mp3` | Single crystal glass tap | Pixabay |
| `page-turn.mp3` | Slow book page rustling | Pixabay |
| `whisper-relax.mp3` | Soft unintelligible whisper | Uppbeat |
| `water-drops.mp3` | Slow water droplets | Pixabay |
| `pencil-scratch.mp3` | Soft pencil writing on paper | Pixabay |
| `wind-chime.mp3` | Single wind chime tone | Mixkit |
| `deep-breath.mp3` | Slow calm exhale | Pixabay |

## Audio Directory Setup

Users install sounds manually before running:

```
mkdir -p ~/.puretouch/shame ~/.puretouch/funny ~/.puretouch/chill
# drop .mp3 files into each folder — see Recommended Sound Pack above
```

The tool exits with a clear error if the active mode's directory is empty or missing.

## Error Handling

- Missing audio directory → exit with message: `"No audio files found in ~/.puretouch/<mode>/. Add MP3s to get started."`
- Accelerometer not available (non-Apple Silicon) → exit with message: `"puretouch requires Apple Silicon (M1+)."`
- Not run as root → exit with message: `"puretouch requires sudo for accelerometer access."`
- Conflicting mode flags → exit with message: `"Only one mode flag allowed at a time."`

## Distribution

- `go install github.com/Lameda12/puretouch@latest`
- Requires Go 1.21+
- macOS Apple Silicon only (darwin/arm64)
