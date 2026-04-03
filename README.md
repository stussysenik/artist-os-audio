# artist-os-audio

Terminal-first, accessibility-first music analysis OS bootstrap for DJs, curators, and breaking projects.

This repo starts with a narrow but real vertical slice:

- analyze a local audio file or a built-in synthetic demo track
- estimate BPM and eight proxy dimensions inspired by the existing dance-audio research repo
- render live terminal diagrams for hotness, bass, beat, and flux
- expose screen-reader-safe and reduced-motion output modes from day one

## Why This Exists

The long-term direction is a hyper-specific artist operating system: one environment, one craft, one tightly bounded workflow. For the audio branch, the first proving ground is terminal-native music analysis with a bias toward DJ prep, curation, and breaking-adjacent movement research.

This bootstrap draws from nearby projects:

- `MusicBrowser` for music-library and metadata product thinking
- `dance-hit-audio-signature-matlab-playground` for the analysis vocabulary
- `breakdex` and `breakdex-flutter` for the dance-training use case
- `bubbletea-zig` for the terminal-runtime direction

## Accessibility Position

This project is being built around disability-scale accessibility, not as a later UI audit. The initial constraints are:

- every critical signal is duplicated in plain text, not only color or animation
- `--screen-reader` emits a linear report with no ANSI tricks
- `--reduced-motion` slows the terminal playback loop
- `--no-color` swaps styled output for monochrome-safe glyphs
- the default TUI keeps labels visible so the diagrams are never the only source of meaning

## Requirements

- Go 1.25+
- `ffmpeg` in `PATH` for decoding real audio files

## Run

Built-in demo track:

```bash
go run ./cmd/artist-os-audio -demo
```

Analyze a real track:

```bash
go run ./cmd/artist-os-audio -input /path/to/song.mp3
```

Accessible linear report:

```bash
go run ./cmd/artist-os-audio -input /path/to/song.mp3 -screen-reader
```

Reduced motion or monochrome:

```bash
go run ./cmd/artist-os-audio -demo -reduced-motion -no-color
```

## Current Surface

The dashboard exposes:

- BPM estimate
- hotness timeline
- bass energy timeline
- beat-strength timeline
- spectral-flux timeline
- current-frame metric bars
- hottest segment ranking with dominant dimensions

The analysis engine currently computes eight proxy dimensions:

1. BPM stability
2. Bass energy
3. Vocal presence
4. Beat strength
5. Spectral flux
6. Rhythm complexity
7. Harmonic richness
8. Dynamic range

These are not yet studio-grade MIR measurements. They are a strong bootstrap layer that can later be replaced with tighter DSP, learned models, or native accelerators without changing the operator surface.

## Architecture

```text
cmd/artist-os-audio/
  CLI entrypoint and mode selection

internal/demo/
  deterministic synthetic dance track generator

internal/audio/
  ffmpeg-based mono decode pipeline

internal/analysis/
  frame analysis, BPM estimation, hotness scoring, segment ranking

internal/ui/
  Bubble Tea dashboard with accessible fallbacks
```

## Next Steps

- ingest playlists and crates instead of single tracks
- support batch analysis and cross-track similarity
- add key estimation and transition compatibility scoring
- introduce a persistent local index for DJ sets and breaking sessions
- evaluate a later Zig/native runtime once the product surface hardens
