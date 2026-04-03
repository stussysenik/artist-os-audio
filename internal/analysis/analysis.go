package analysis

import (
	"fmt"
	"math"
	"math/cmplx"
	"sort"

	"gonum.org/v1/gonum/dsp/fourier"
)

type Config struct {
	WindowSize int
	HopSize    int
}

type Metrics struct {
	BPMStability     float64
	BassEnergy       float64
	VocalPresence    float64
	BeatStrength     float64
	SpectralFlux     float64
	RhythmComplexity float64
	HarmonicRichness float64
	DynamicRange     float64
	Hotness          float64
}

type Frame struct {
	Index    int
	StartSec float64
	EndSec   float64
	Metrics  Metrics
}

type HotSpot struct {
	StartSec float64
	EndSec   float64
	Hotness  float64
	Dominant string
}

type Result struct {
	SampleRate  int
	DurationSec float64
	BPM         float64
	Frames      []Frame
	Average     Metrics
	Peak        Metrics
	HotSpots    []HotSpot
}

func DefaultConfig(sampleRate int) Config {
	if sampleRate <= 0 {
		sampleRate = 22050
	}
	windowSize := 4096
	hopSize := 2048
	if sampleRate >= 44100 {
		windowSize = 8192
		hopSize = 4096
	}
	return Config{
		WindowSize: windowSize,
		HopSize:    hopSize,
	}
}

func Analyze(samples []float64, sampleRate int, cfg Config) Result {
	if len(samples) == 0 || sampleRate <= 0 {
		return Result{SampleRate: sampleRate}
	}

	if cfg.WindowSize <= 0 || cfg.HopSize <= 0 {
		cfg = DefaultConfig(sampleRate)
	}

	if len(samples) < cfg.WindowSize {
		padded := make([]float64, cfg.WindowSize)
		copy(padded, samples)
		samples = padded
	}

	frameCount := 1 + int(math.Max(0, float64(len(samples)-cfg.WindowSize))/float64(cfg.HopSize))
	hannWindow := hann(cfg.WindowSize)
	fft := fourier.NewFFT(cfg.WindowSize)

	bassRaw := make([]float64, frameCount)
	vocalRaw := make([]float64, frameCount)
	fluxRaw := make([]float64, frameCount)
	rhythmRaw := make([]float64, frameCount)
	harmonicRaw := make([]float64, frameCount)
	dynamicRaw := make([]float64, frameCount)
	beatRaw := make([]float64, frameCount)
	bpmStabilityRaw := make([]float64, frameCount)
	brightnessRaw := make([]float64, frameCount)

	prevSpectrum := make([]float64, cfg.WindowSize/2+1)

	for frameIdx := 0; frameIdx < frameCount; frameIdx++ {
		start := frameIdx * cfg.HopSize
		windowed := make([]float64, cfg.WindowSize)
		var rmsAccum float64
		var peak float64
		var zeroCrossings float64
		var previousSample float64

		for i := 0; i < cfg.WindowSize; i++ {
			sampleIndex := start + i
			if sampleIndex < len(samples) {
				windowed[i] = samples[sampleIndex] * hannWindow[i]
			}
			rmsAccum += windowed[i] * windowed[i]
			abs := math.Abs(windowed[i])
			if abs > peak {
				peak = abs
			}
			if i > 0 && (windowed[i] >= 0) != (previousSample >= 0) {
				zeroCrossings++
			}
			previousSample = windowed[i]
		}

		rms := math.Sqrt(rmsAccum/float64(cfg.WindowSize) + 1e-9)
		dynamicRaw[frameIdx] = 20 * math.Log10((peak+1e-6)/(rms+1e-6))

		spectrum := fft.Coefficients(nil, windowed)
		var totalMagnitude float64
		var bassMagnitude float64
		var vocalMagnitude float64
		var centroidNumerator float64
		var flux float64
		var logMagnitudeSum float64
		var harmonicPeakSum float64

		for bin, coeff := range spectrum {
			freq := float64(bin) * float64(sampleRate) / float64(cfg.WindowSize)
			magnitude := cmplx.Abs(coeff) + 1e-9
			totalMagnitude += magnitude
			centroidNumerator += freq * magnitude
			logMagnitudeSum += math.Log(magnitude)

			if freq >= 20 && freq <= 250 {
				bassMagnitude += magnitude
			}
			if freq >= 300 && freq <= 3400 {
				vocalMagnitude += magnitude
			}
			if magnitude > prevSpectrum[bin] {
				flux += magnitude - prevSpectrum[bin]
			}
			if bin > 0 && bin < len(spectrum)-1 {
				left := cmplx.Abs(spectrum[bin-1])
				right := cmplx.Abs(spectrum[bin+1])
				if magnitude > left && magnitude > right {
					harmonicPeakSum += magnitude
				}
			}
			prevSpectrum[bin] = magnitude
		}

		meanMagnitude := totalMagnitude / float64(len(spectrum))
		flatness := math.Exp(logMagnitudeSum/float64(len(spectrum))) / (meanMagnitude + 1e-9)
		centroid := centroidNumerator / (totalMagnitude + 1e-9)

		bassRaw[frameIdx] = bassMagnitude / (totalMagnitude + 1e-9)
		vocalRaw[frameIdx] = vocalMagnitude / (totalMagnitude + 1e-9)
		fluxRaw[frameIdx] = flux
		brightnessRaw[frameIdx] = centroid / float64(sampleRate/2)
		rhythmRaw[frameIdx] = 0.58*(zeroCrossings/float64(cfg.WindowSize)) + 0.42*(flux/(totalMagnitude+1e-9))
		harmonicRaw[frameIdx] = 0.7*(1-flatness) + 0.3*(harmonicPeakSum/(totalMagnitude+1e-9))
		beatRaw[frameIdx] = 0.65*flux + 0.35*bassMagnitude
	}

	bpm, beatLag := estimateBPM(beatRaw, sampleRate, cfg.HopSize)
	if beatLag > 0 {
		for i := range bpmStabilityRaw {
			if i >= beatLag {
				bpmStabilityRaw[i] = beatRaw[i] * beatRaw[i-beatLag]
			}
			if i >= beatLag*2 {
				bpmStabilityRaw[i] += 0.5 * beatRaw[i] * beatRaw[i-beatLag*2]
			}
		}
	}

	bassNorm := normalizeSeries(bassRaw)
	vocalNorm := normalizeSeries(vocalRaw)
	fluxNorm := normalizeSeries(fluxRaw)
	rhythmNorm := normalizeSeries(rhythmRaw)
	harmonicNorm := normalizeSeries(harmonicRaw)
	dynamicNorm := normalizeSeries(dynamicRaw)
	beatNorm := normalizeSeries(beatRaw)
	bpmStabilityNorm := normalizeSeries(bpmStabilityRaw)
	brightnessNorm := normalizeSeries(brightnessRaw)

	hotnessRaw := make([]float64, frameCount)
	for i := 0; i < frameCount; i++ {
		hotnessRaw[i] =
			0.17*bpmStabilityNorm[i] +
				0.16*bassNorm[i] +
				0.12*vocalNorm[i] +
				0.16*beatNorm[i] +
				0.13*fluxNorm[i] +
				0.1*rhythmNorm[i] +
				0.09*harmonicNorm[i] +
				0.07*dynamicNorm[i]
	}
	hotnessNorm := normalizeSeries(hotnessRaw)

	frames := make([]Frame, frameCount)
	frameDuration := float64(cfg.WindowSize) / float64(sampleRate)
	hopDuration := float64(cfg.HopSize) / float64(sampleRate)

	for i := range frames {
		frames[i] = Frame{
			Index:    i,
			StartSec: float64(i) * hopDuration,
			EndSec:   float64(i)*hopDuration + frameDuration,
			Metrics: Metrics{
				BPMStability:     bpmStabilityNorm[i],
				BassEnergy:       bassNorm[i],
				VocalPresence:    clamp01(0.75*vocalNorm[i] + 0.25*brightnessNorm[i]),
				BeatStrength:     beatNorm[i],
				SpectralFlux:     fluxNorm[i],
				RhythmComplexity: rhythmNorm[i],
				HarmonicRichness: harmonicNorm[i],
				DynamicRange:     dynamicNorm[i],
				Hotness:          hotnessNorm[i],
			},
		}
	}

	return Result{
		SampleRate:  sampleRate,
		DurationSec: float64(len(samples)) / float64(sampleRate),
		BPM:         bpm,
		Frames:      frames,
		Average:     averageMetrics(frames),
		Peak:        peakMetrics(frames),
		HotSpots:    findHotSpots(frames),
	}
}

func (m Metrics) Rows() []struct {
	Label string
	Value float64
} {
	return []struct {
		Label string
		Value float64
	}{
		{"BPM stability", m.BPMStability},
		{"Bass energy", m.BassEnergy},
		{"Vocal presence", m.VocalPresence},
		{"Beat strength", m.BeatStrength},
		{"Spectral flux", m.SpectralFlux},
		{"Rhythm complexity", m.RhythmComplexity},
		{"Harmonic richness", m.HarmonicRichness},
		{"Dynamic range", m.DynamicRange},
		{"Hotness", m.Hotness},
	}
}

func (m Metrics) DominantDimension() string {
	rows := m.Rows()
	bestLabel := rows[0].Label
	bestValue := rows[0].Value
	for _, row := range rows[1:8] {
		if row.Value > bestValue {
			bestLabel = row.Label
			bestValue = row.Value
		}
	}
	return bestLabel
}

func FormatTimestamp(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	minutes := int(sec) / 60
	seconds := sec - float64(minutes*60)
	return fmt.Sprintf("%02d:%04.1f", minutes, seconds)
}

func normalizeSeries(values []float64) []float64 {
	if len(values) == 0 {
		return nil
	}
	minValue := values[0]
	maxValue := values[0]
	for _, value := range values[1:] {
		if value < minValue {
			minValue = value
		}
		if value > maxValue {
			maxValue = value
		}
	}
	span := maxValue - minValue
	normalized := make([]float64, len(values))
	if span < 1e-9 {
		for i := range normalized {
			normalized[i] = 0.5
		}
		return normalized
	}
	for i, value := range values {
		normalized[i] = clamp01((value - minValue) / span)
	}
	return normalized
}

func findHotSpots(frames []Frame) []HotSpot {
	if len(frames) == 0 {
		return nil
	}
	hotness := make([]float64, len(frames))
	for i, frame := range frames {
		hotness[i] = frame.Metrics.Hotness
	}
	meanValue, stdDev := meanStdDev(hotness)
	threshold := math.Min(0.85, meanValue+0.65*stdDev)
	if threshold < 0.6 {
		threshold = 0.6
	}

	var spots []HotSpot
	currentStart := -1
	for i, frame := range frames {
		if frame.Metrics.Hotness >= threshold {
			if currentStart == -1 {
				currentStart = i
			}
			continue
		}
		if currentStart != -1 {
			spots = append(spots, collapseSpot(frames[currentStart:i])...)
			currentStart = -1
		}
	}
	if currentStart != -1 {
		spots = append(spots, collapseSpot(frames[currentStart:])...)
	}

	if len(spots) == 0 {
		type ranked struct {
			frame Frame
		}
		best := append([]Frame(nil), frames...)
		sort.Slice(best, func(i, j int) bool {
			return best[i].Metrics.Hotness > best[j].Metrics.Hotness
		})
		limit := minInt(5, len(best))
		for _, frame := range best[:limit] {
			spots = append(spots, HotSpot{
				StartSec: frame.StartSec,
				EndSec:   frame.EndSec,
				Hotness:  frame.Metrics.Hotness,
				Dominant: frame.Metrics.DominantDimension(),
			})
		}
	}

	sort.Slice(spots, func(i, j int) bool {
		return spots[i].Hotness > spots[j].Hotness
	})

	return spots[:minInt(6, len(spots))]
}

func collapseSpot(frames []Frame) []HotSpot {
	if len(frames) == 0 {
		return nil
	}
	best := frames[0]
	var hotnessSum float64
	for _, frame := range frames {
		hotnessSum += frame.Metrics.Hotness
		if frame.Metrics.Hotness > best.Metrics.Hotness {
			best = frame
		}
	}
	return []HotSpot{{
		StartSec: frames[0].StartSec,
		EndSec:   frames[len(frames)-1].EndSec,
		Hotness:  hotnessSum / float64(len(frames)),
		Dominant: best.Metrics.DominantDimension(),
	}}
}

func averageMetrics(frames []Frame) Metrics {
	if len(frames) == 0 {
		return Metrics{}
	}
	var sum Metrics
	for _, frame := range frames {
		sum.BPMStability += frame.Metrics.BPMStability
		sum.BassEnergy += frame.Metrics.BassEnergy
		sum.VocalPresence += frame.Metrics.VocalPresence
		sum.BeatStrength += frame.Metrics.BeatStrength
		sum.SpectralFlux += frame.Metrics.SpectralFlux
		sum.RhythmComplexity += frame.Metrics.RhythmComplexity
		sum.HarmonicRichness += frame.Metrics.HarmonicRichness
		sum.DynamicRange += frame.Metrics.DynamicRange
		sum.Hotness += frame.Metrics.Hotness
	}
	scale := 1.0 / float64(len(frames))
	return Metrics{
		BPMStability:     sum.BPMStability * scale,
		BassEnergy:       sum.BassEnergy * scale,
		VocalPresence:    sum.VocalPresence * scale,
		BeatStrength:     sum.BeatStrength * scale,
		SpectralFlux:     sum.SpectralFlux * scale,
		RhythmComplexity: sum.RhythmComplexity * scale,
		HarmonicRichness: sum.HarmonicRichness * scale,
		DynamicRange:     sum.DynamicRange * scale,
		Hotness:          sum.Hotness * scale,
	}
}

func peakMetrics(frames []Frame) Metrics {
	var peak Metrics
	for _, frame := range frames {
		peak.BPMStability = math.Max(peak.BPMStability, frame.Metrics.BPMStability)
		peak.BassEnergy = math.Max(peak.BassEnergy, frame.Metrics.BassEnergy)
		peak.VocalPresence = math.Max(peak.VocalPresence, frame.Metrics.VocalPresence)
		peak.BeatStrength = math.Max(peak.BeatStrength, frame.Metrics.BeatStrength)
		peak.SpectralFlux = math.Max(peak.SpectralFlux, frame.Metrics.SpectralFlux)
		peak.RhythmComplexity = math.Max(peak.RhythmComplexity, frame.Metrics.RhythmComplexity)
		peak.HarmonicRichness = math.Max(peak.HarmonicRichness, frame.Metrics.HarmonicRichness)
		peak.DynamicRange = math.Max(peak.DynamicRange, frame.Metrics.DynamicRange)
		peak.Hotness = math.Max(peak.Hotness, frame.Metrics.Hotness)
	}
	return peak
}

func estimateBPM(onset []float64, sampleRate int, hopSize int) (float64, int) {
	if len(onset) < 4 {
		return 0, 0
	}
	frameRate := float64(sampleRate) / float64(hopSize)
	minLag := int(frameRate * 60.0 / 180.0)
	maxLag := int(frameRate * 60.0 / 80.0)
	if minLag < 1 {
		minLag = 1
	}
	if maxLag >= len(onset) {
		maxLag = len(onset) - 1
	}

	bestLag := 0
	bestScore := 0.0
	for lag := minLag; lag <= maxLag; lag++ {
		score := 0.0
		for i := lag; i < len(onset); i++ {
			score += onset[i] * onset[i-lag]
		}
		if score > bestScore {
			bestScore = score
			bestLag = lag
		}
	}

	if bestLag == 0 {
		return 0, 0
	}
	return 60.0 * frameRate / float64(bestLag), bestLag
}

func hann(size int) []float64 {
	window := make([]float64, size)
	if size == 1 {
		window[0] = 1
		return window
	}
	for i := range window {
		window[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(size-1))
	}
	return window
}

func meanStdDev(values []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 0
	}
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	meanValue := sum / float64(len(values))
	var variance float64
	for _, value := range values {
		diff := value - meanValue
		variance += diff * diff
	}
	variance /= float64(len(values))
	return meanValue, math.Sqrt(variance)
}

func clamp01(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}
