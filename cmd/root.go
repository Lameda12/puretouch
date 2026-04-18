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

	m := mode.FromFlags(flagShame, flagFunny, flagChill)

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
		dir, err := mode.AudioDir(m, flagCustomDir)
		if err != nil {
			return err
		}
		files, err = audio.Load(dir)
		if err != nil {
			return err
		}
	}

	modeName := map[mode.Mode]string{mode.Chill: "chill", mode.Shame: "shame", mode.Funny: "funny"}
	fmt.Printf("puretouch running in %s mode. Touch your MacBook…\n", modeName[m])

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
