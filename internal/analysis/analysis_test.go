package analysis

import (
	"testing"

	"artist-os-audio/internal/demo"
)

func TestAnalyzeDemoTrackProducesReasonableBPM(t *testing.T) {
	samples, sampleRate := demo.GenerateTrack()
	result := Analyze(samples, sampleRate, DefaultConfig(sampleRate))

	if result.BPM < 115 || result.BPM > 140 {
		t.Fatalf("expected BPM estimate near dance tempo, got %.2f", result.BPM)
	}
	if len(result.Frames) < 10 {
		t.Fatalf("expected multiple frames, got %d", len(result.Frames))
	}
	if len(result.HotSpots) == 0 {
		t.Fatal("expected at least one hot spot")
	}
}

func TestMetricsStayNormalized(t *testing.T) {
	samples, sampleRate := demo.GenerateTrack()
	result := Analyze(samples, sampleRate, DefaultConfig(sampleRate))

	for _, frame := range result.Frames {
		for _, row := range frame.Metrics.Rows() {
			if row.Value < 0 || row.Value > 1 {
				t.Fatalf("%s out of range: %.4f", row.Label, row.Value)
			}
		}
	}
}

func TestHotSpotsAreSortedDescending(t *testing.T) {
	samples, sampleRate := demo.GenerateTrack()
	result := Analyze(samples, sampleRate, DefaultConfig(sampleRate))

	for i := 1; i < len(result.HotSpots); i++ {
		if result.HotSpots[i].Hotness > result.HotSpots[i-1].Hotness {
			t.Fatalf("hot spots not sorted at position %d", i)
		}
	}
}
