package audio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os/exec"
	"strconv"
)

// DecodeMonoF32 uses ffmpeg to decode arbitrary audio into mono float32 PCM.
func DecodeMonoF32(path string, sampleRate int) ([]float64, error) {
	cmd := exec.Command(
		"ffmpeg",
		"-v", "error",
		"-i", path,
		"-f", "f32le",
		"-ac", "1",
		"-ar", strconv.Itoa(sampleRate),
		"-",
	)

	var stderr bytes.Buffer
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("create ffmpeg stdout pipe: %w", err)
	}
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start ffmpeg: %w", err)
	}

	raw, readErr := io.ReadAll(stdout)
	waitErr := cmd.Wait()

	if readErr != nil {
		return nil, fmt.Errorf("read decoded audio: %w", readErr)
	}
	if waitErr != nil {
		if stderr.Len() > 0 {
			return nil, fmt.Errorf("ffmpeg decode failed: %s", stderr.String())
		}
		return nil, fmt.Errorf("ffmpeg decode failed: %w", waitErr)
	}

	if len(raw)%4 != 0 {
		return nil, fmt.Errorf("decoded byte stream has invalid length %d", len(raw))
	}

	samples := make([]float64, len(raw)/4)
	for i := range samples {
		bits := binary.LittleEndian.Uint32(raw[i*4 : i*4+4])
		samples[i] = float64(math.Float32frombits(bits))
	}

	return samples, nil
}
