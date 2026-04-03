package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"artist-os-audio/internal/analysis"
	"artist-os-audio/internal/audio"
	"artist-os-audio/internal/demo"
	"artist-os-audio/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var inputPath string
	var useDemo bool
	var screenReader bool
	var reducedMotion bool
	var noColor bool
	var sampleRate int

	flag.StringVar(&inputPath, "input", "", "path to the input audio file")
	flag.BoolVar(&useDemo, "demo", false, "analyze the built-in synthetic demo track")
	flag.BoolVar(&screenReader, "screen-reader", false, "print a linear accessible report and exit")
	flag.BoolVar(&reducedMotion, "reduced-motion", false, "slow down the TUI playback loop")
	flag.BoolVar(&noColor, "no-color", false, "disable color styling and use monochrome-safe glyphs")
	flag.IntVar(&sampleRate, "sample-rate", demo.DefaultSampleRate, "decode target sample rate")
	flag.Parse()

	if os.Getenv("NO_COLOR") != "" {
		noColor = true
	}
	if os.Getenv("ARTIST_OS_REDUCED_MOTION") != "" {
		reducedMotion = true
	}
	if os.Getenv("TERM") == "dumb" {
		noColor = true
		screenReader = true
	}

	if inputPath == "" && flag.NArg() > 0 {
		inputPath = flag.Arg(0)
	}
	if inputPath == "" && !useDemo {
		useDemo = true
	}

	samples, resolvedSampleRate, sourceLabel, err := loadSamples(inputPath, useDemo, sampleRate)
	if err != nil {
		fmt.Fprintf(os.Stderr, "artist-os-audio: %v\n", err)
		os.Exit(1)
	}

	result := analysis.Analyze(samples, resolvedSampleRate, analysis.DefaultConfig(resolvedSampleRate))

	if screenReader {
		fmt.Print(screenReaderReport(sourceLabel, result))
		return
	}

	program := tea.NewProgram(ui.NewModel(result, sourceLabel, reducedMotion, noColor))
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "artist-os-audio: %v\n", err)
		os.Exit(1)
	}
}

func loadSamples(inputPath string, useDemo bool, sampleRate int) ([]float64, int, string, error) {
	if useDemo || inputPath == "" {
		samples, demoSampleRate := demo.GenerateTrack()
		return samples, demoSampleRate, "demo-track", nil
	}

	samples, err := audio.DecodeMonoF32(inputPath, sampleRate)
	if err != nil {
		return nil, 0, "", err
	}
	return samples, sampleRate, inputPath, nil
}

func screenReaderReport(sourceLabel string, result analysis.Result) string {
	var builder strings.Builder

	builder.WriteString("artist-os-audio screen-reader report\n")
	builder.WriteString(fmt.Sprintf("Source: %s\n", sourceLabel))
	builder.WriteString(fmt.Sprintf("Duration: %s\n", analysis.FormatTimestamp(result.DurationSec)))
	builder.WriteString(fmt.Sprintf("Sample rate: %d Hz\n", result.SampleRate))
	builder.WriteString(fmt.Sprintf("Estimated BPM: %.1f\n", result.BPM))
	builder.WriteString("\nAverage metrics:\n")
	for _, row := range result.Average.Rows() {
		builder.WriteString(fmt.Sprintf("- %s: %.2f\n", row.Label, row.Value))
	}

	builder.WriteString("\nHottest segments:\n")
	for i, spot := range result.HotSpots {
		builder.WriteString(fmt.Sprintf(
			"%d. %s to %s | hotness %.2f | dominant %s\n",
			i+1,
			analysis.FormatTimestamp(spot.StartSec),
			analysis.FormatTimestamp(spot.EndSec),
			spot.Hotness,
			spot.Dominant,
		))
	}

	builder.WriteString("\nAccessibility flags:\n")
	builder.WriteString("- Use -reduced-motion for slower playback in the visual TUI.\n")
	builder.WriteString("- Use -no-color when terminal color contrast is unreliable.\n")

	return builder.String()
}
