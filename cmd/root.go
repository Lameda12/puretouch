package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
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
	flagSexy          bool
	flagMotivation    bool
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
	if err := fang.Execute(context.Background(), rootCmd); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolVarP(&flagShame, "shame", "S", false, "Enable shame mode (sad trombone, crickets, wasted)")
	rootCmd.Flags().BoolVarP(&flagFunny, "funny", "f", false, "Enable funny/meme mode (vine boom, bruh, goat scream)")
	rootCmd.Flags().BoolVarP(&flagChill, "chill", "c", false, "Enable chill/ASMR mode (default)")
	rootCmd.Flags().BoolVarP(&flagSexy, "sexy", "x", false, "Enable sexy mode (sultry ASMR reactions)")
	rootCmd.Flags().BoolVarP(&flagMotivation, "motivation", "m", false, "Enable motivation mode (hype, airhorn, energy)")
	rootCmd.Flags().StringVar(&flagCustomDir, "custom", "", "Path to a custom MP3 directory")
	rootCmd.Flags().StringVar(&flagCustomFiles, "custom-files", "", "Comma-separated list of custom MP3 file paths")
	rootCmd.Flags().IntVar(&flagCooldown, "cooldown", 750, "Cooldown between responses in milliseconds")
	rootCmd.Flags().Float64Var(&flagMinAmplitude, "min-amplitude", 0.15, "Minimum amplitude threshold (0.0-1.0); raise to ignore ambient noise")
	rootCmd.Flags().BoolVar(&flagFast, "fast", false, "Enable faster detection (cooldown=300ms, amplitude=0.08)")
	rootCmd.Flags().BoolVar(&flagVolumeScaling, "volume-scaling", false, "Scale playback volume by slap amplitude (harder = louder)")
	rootCmd.Flags().Float64Var(&flagSpeed, "speed", 1.0, "Playback speed multiplier (0.5=slow, 2.0=double)")
}

func run(cmd *cobra.Command, args []string) error {
	if os.Getuid() != 0 {
		return fmt.Errorf("puretouch requires sudo for accelerometer access")
	}

	if err := mode.ValidateFlags(flagShame, flagFunny, flagChill, flagSexy, flagMotivation); err != nil {
		return err
	}

	m := mode.FromFlags(flagShame, flagFunny, flagChill, flagSexy, flagMotivation)

	cooldown := time.Duration(flagCooldown) * time.Millisecond
	minAmp := flagMinAmplitude
	if flagFast {
		cooldown = 300 * time.Millisecond
		minAmp = 0.08
	}

	var files []string
	if flagCustomFiles != "" {
		files = strings.Split(flagCustomFiles, ",")
	} else {
		dir, err := mode.AudioDir(m, flagCustomDir)
		if err != nil {
			return err
		}
		files, err = audio.Load(dir)
		if err != nil {
			return err
		}
	}

	modeNames := map[mode.Mode]string{
		mode.Chill:      "chill",
		mode.Shame:      "shame",
		mode.Funny:      "funny",
		mode.Sexy:       "sexy",
		mode.Motivation: "motivation",
	}
	fmt.Printf("puretouch running in %s mode. Touch your MacBook…\n", modeNames[m])

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	ch := make(chan accel.Event, 1)
	go accel.Listen(ctx, minAmp, cooldown, ch)

	for {
		select {
		case <-ctx.Done():
			fmt.Println("\npuretouch stopped.")
			return nil
		case event, ok := <-ch:
			if !ok {
				return fmt.Errorf("puretouch requires Apple Silicon (M1+): accelerometer unavailable")
			}
			path, err := audio.Pick(files)
			if err != nil {
				fmt.Fprintf(os.Stderr, "pick error: %v\n", err)
				continue
			}
			vol := 0.0
			if flagVolumeScaling {
				vol = audio.VolumeFromAmplitude(event.Amplitude)
			}
			if err := audio.Play(path, vol, flagSpeed); err != nil {
				fmt.Fprintf(os.Stderr, "play error: %v\n", err)
			}
		}
	}
}
