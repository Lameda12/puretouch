# puretouch

Touch your MacBook. Hear its feelings.

A macOS Apple Silicon CLI that reads the built-in accelerometer and plays audio responses when it detects a tap, slap, or shake. Five modes: shame, funny (meme sounds), chill (ASMR), sexy, and motivation.

> Inspired by [spank](https://github.com/taigrr/spank) by @taigrr

---

## Requirements

- macOS Apple Silicon (M1+)
- Go 1.26+ (for `go install`)
- `sudo` (IOKit HID access)

---

## Install

```bash
go install github.com/Lameda12/puretouch@latest
```

---

## Quick Start

```bash
# 1. Create sound directories
mkdir -p ~/.puretouch/shame ~/.puretouch/funny ~/.puretouch/chill ~/.puretouch/sexy ~/.puretouch/motivation

# 2. Drop .mp3 files into each folder (see Sound Pack below)

# 3. Run
sudo puretouch              # chill mode (default)
sudo puretouch --funny      # meme mode
sudo puretouch --shame      # guilt mode
sudo puretouch --sexy       # sultry ASMR mode
sudo puretouch --motivation # hype mode
```

---

## Modes

| Flag | Short | Vibe | Example sounds |
|------|-------|------|----------------|
| `--chill` | `-c` | Relaxing ASMR (default) | Rain, fire crackle, glass tap |
| `--shame` | `-S` | Guilt and disappointment | Sad trombone, crickets, wasted |
| `--funny` | `-f` | Meme chaos | Vine boom, bruh, goat scream |
| `--sexy` | `-x` | Sultry ASMR reactions | Anime ahh, whispers, hub intro |
| `--motivation` | `-m` | Hype and energy | Air horn, bonus round, lets go |

---

## Recommended Sound Pack

Download free MP3s and place them in the matching folder.

### `~/.puretouch/shame/`
| File | Source |
|------|--------|
| `sad-trombone.mp3` | [Myinstants](https://www.myinstants.com) |
| `crickets.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/crickets/) |
| `wasted.mp3` | [Myinstants](https://www.myinstants.com) |
| `shame-bell.mp3` | [QuickSounds](https://quicksounds.com/sound/23762/shame-bell) |
| `tsk-tsk.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/tsk/) |

### `~/.puretouch/funny/`
| File | Source |
|------|--------|
| `vine-boom.mp3` | [Myinstants](https://www.myinstants.com) / [Pixabay](https://pixabay.com) |
| `bruh.mp3` | [Myinstants](https://www.myinstants.com) |
| `goat-scream.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/goat/) |
| `mlg-airhorn.mp3` | [Myinstants](https://www.myinstants.com) |
| `italian-brainrot.mp3` | [Myinstants](https://www.myinstants.com) |
| `mac-quack.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/quack/) |

### `~/.puretouch/chill/`
| File | Source |
|------|--------|
| `rain-gentle.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/rain/) |
| `firecrackle.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/fireplace/) |
| `glass-tap.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/glass+tap/) |
| `keyboard-asmr.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/keyboard+asmr/) |
| `wind-chime.mp3` | [Mixkit](https://mixkit.co/free-sound-effects/) |

### `~/.puretouch/sexy/`
| File | Source |
|------|--------|
| `anime-ahh.mp3` | [Myinstants](https://www.myinstants.com) |
| `hub-intro-sound.mp3` | [Myinstants](https://www.myinstants.com) |
| `what-a-good-boy.mp3` | [Myinstants](https://www.myinstants.com) |
| `whisper-asmr.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/asmr+whisper/) |
| `ear-tap.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/asmr+tapping/) |

### `~/.puretouch/motivation/`
| File | Source |
|------|--------|
| `dj-airhorn.mp3` | [Myinstants](https://www.myinstants.com) |
| `bonus-round.mp3` | [Myinstants](https://www.myinstants.com) |
| `crowd-cheer.mp3` | [Mixkit](https://mixkit.co/free-sound-effects/) |
| `lets-go.mp3` | [Myinstants](https://www.myinstants.com) |
| `victory-fanfare.mp3` | [Pixabay](https://pixabay.com/sound-effects/search/victory/) |

---

## Custom Sounds

### Use your own folder

```bash
sudo puretouch --custom ~/my-sounds/
```

Plays random MP3s from any folder you choose.

### Use specific files

```bash
sudo puretouch --custom-files ~/sounds/boom.mp3,~/sounds/wow.mp3
```

Comma-separated list of exact MP3 paths.

### Add sounds to an existing mode

Just drop more `.mp3` files into the mode folder:

```bash
cp ~/Downloads/my-sound.mp3 ~/.puretouch/funny/
```

puretouch picks randomly from all files in the folder — no restart needed for the next run.

---

## All Flags

```
sudo puretouch [mode] [options]

Modes:
  --shame, -S        Guilt and disappointment
  --funny, -f        Meme chaos
  --chill, -c        Relaxing ASMR (default)
  --sexy,  -x        Sultry ASMR reactions
  --motivation, -m   Hype and energy

Options:
  --custom <dir>         Use a custom MP3 directory instead of the mode folder
  --custom-files <list>  Comma-separated list of MP3 file paths
  --cooldown <ms>        Milliseconds between sounds (default: 750)
  --min-amplitude <n>    Sensitivity threshold 0.0–1.0 (default: 0.15)
                         Raise this if sounds play without touching (ambient noise)
                         Lower this for higher sensitivity
  --fast                 High sensitivity preset (cooldown=300ms, amplitude=0.08)
  --volume-scaling       Harder hit = louder sound
  --speed <x>            Playback speed multiplier (default: 1.0)
```

### Tuning sensitivity

If sounds play randomly **without touching your MacBook**, increase the threshold:

```bash
sudo puretouch --chill --min-amplitude 0.25
```

If puretouch **isn't detecting your taps**, lower it:

```bash
sudo puretouch --chill --min-amplitude 0.08
```
