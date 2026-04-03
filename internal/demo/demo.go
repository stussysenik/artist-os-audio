package demo

import "math"

const (
	DefaultSampleRate = 22050
	DefaultDuration   = 48.0
	DefaultTempoBPM   = 128.0
)

// GenerateTrack returns a deterministic synthetic dance track designed to
// exercise the analysis pipeline without requiring an external audio file.
func GenerateTrack() ([]float64, int) {
	sampleRate := DefaultSampleRate
	totalSamples := int(DefaultDuration * float64(sampleRate))
	samples := make([]float64, totalSamples)

	beatDuration := 60.0 / DefaultTempoBPM
	barDuration := beatDuration * 4.0

	for i := range samples {
		t := float64(i) / float64(sampleRate)
		sectionEnergy, sectionLift := sectionProfile(t)

		pad := 0.12 * sectionEnergy * chordPad(t)
		bass := 0.22 * sectionEnergy * bassline(t, barDuration)
		kick := 0.9 * sectionEnergy * kickPulse(t, beatDuration)
		clap := 0.45 * sectionEnergy * clapPulse(t, beatDuration)
		hat := 0.2 * sectionLift * hatPulse(t, beatDuration)
		riser := 0.15 * riserTexture(t)
		lead := 0.16 * sectionLift * leadStab(t, beatDuration)

		mix := pad + bass + kick + clap + hat + riser + lead
		samples[i] = math.Tanh(mix * 0.85)
	}

	return samples, sampleRate
}

func sectionProfile(t float64) (energy float64, lift float64) {
	switch {
	case t < 8:
		return 0.28, 0.18
	case t < 20:
		return 0.62, 0.48
	case t < 28:
		return 0.78, 0.7
	case t < 40:
		return 1.0, 1.0
	default:
		return 0.45, 0.3
	}
}

func chordPad(t float64) float64 {
	root := 110.0
	third := 138.59
	fifth := 164.81
	return 0.6*math.Sin(2*math.Pi*root*t) +
		0.35*math.Sin(2*math.Pi*third*t+0.3) +
		0.25*math.Sin(2*math.Pi*fifth*t+0.9)
}

func bassline(t float64, barDuration float64) float64 {
	barPhase := math.Mod(t, barDuration) / barDuration
	freq := 55.0
	switch {
	case barPhase < 0.25:
		freq = 55.0
	case barPhase < 0.5:
		freq = 61.74
	case barPhase < 0.75:
		freq = 65.41
	default:
		freq = 73.42
	}
	return math.Sin(2*math.Pi*freq*t) * (0.8 + 0.2*math.Sin(2*math.Pi*2*t))
}

func kickPulse(t float64, beatDuration float64) float64 {
	phase := math.Mod(t, beatDuration)
	if phase > 0.22 {
		return 0
	}
	fundamental := math.Sin(2 * math.Pi * (58.0 - 20.0*phase) * phase)
	click := math.Sin(2*math.Pi*180.0*phase) * math.Exp(-phase*50)
	envelope := math.Exp(-phase * 18)
	return (fundamental + 0.25*click) * envelope
}

func clapPulse(t float64, beatDuration float64) float64 {
	beatPosition := math.Mod(t, beatDuration*2.0)
	clapCenter := beatDuration
	delta := beatPosition - clapCenter
	if delta < 0 || delta > 0.14 {
		return 0
	}
	envelope := math.Exp(-delta * 35)
	noise := shimmer(t*6200) + 0.5*shimmer(t*9800)
	return noise * envelope
}

func hatPulse(t float64, beatDuration float64) float64 {
	eighth := beatDuration / 2.0
	phase := math.Mod(t, eighth)
	if phase > 0.05 {
		return 0
	}
	envelope := math.Exp(-phase * 75)
	return shimmer(t*12000) * envelope
}

func riserTexture(t float64) float64 {
	if t < 20 || t > 30 {
		return 0
	}
	progress := (t - 20) / 10
	envelope := progress * progress
	return shimmer(t*(1800+progress*4200)) * envelope
}

func leadStab(t float64, beatDuration float64) float64 {
	phase := math.Mod(t, beatDuration)
	if phase > 0.18 {
		return 0
	}
	envelope := math.Exp(-phase * 14)
	return (math.Sin(2*math.Pi*220*t) + 0.4*math.Sin(2*math.Pi*330*t)) * envelope
}

func shimmer(x float64) float64 {
	return 0.55*math.Sin(x) + 0.3*math.Sin(x*1.73+0.4) + 0.15*math.Sin(x*2.41+1.2)
}
