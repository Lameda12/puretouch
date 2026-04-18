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

## Audio Directory Setup

Users install sounds manually before running:

```
mkdir -p ~/.puretouch/shame ~/.puretouch/funny ~/.puretouch/chill
# drop .mp3 files into each folder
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
