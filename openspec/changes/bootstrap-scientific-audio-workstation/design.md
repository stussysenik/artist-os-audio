# Design: Bootstrap Scientific Audio Workstation

## Architecture Before

Before this bootstrap, `artist-os-audio` was an empty directory with no runtime, no scientific lane ownership, and no durable execution plan.

## Architecture After

```text
Operator Runtime
  cmd/artist-os-audio/
  internal/audio/
  internal/analysis/
  internal/ui/
  internal/demo/
        |
        | uses product heuristics and accessible presentation
        v
Research + Validation Lanes
  research/julia/    primary scientific verification
  research/python/   experiments, evaluators, DSPy, LangChain, LangSmith
  research/lisp/     symbolic and NLP-oriented research
  research/matlab/   optional parity lane when available
        |
        | share contracts through docs and canonical dimension names
        v
Planning Layer
  openspec/
  VISION.md
  ROADMAP.md
  TECHSTACK.md
```

## Key Decisions

### 1. Keep Go as the operator runtime, not the final truth layer

The Go runtime exists to deliver a usable terminal workstation now: decode tracks, analyze them, render diagrams, and produce accessible reports. It is allowed to ship strong proxy metrics early. It is not allowed to silently claim scientific finality.

### 2. Make Julia the active executable validation lane

MATLAB is a valid research reference, but it is not installed in this workspace today. Julia is available now and is the right place to independently verify tempo, flux, energy, and segmentation logic against shared fixtures.

### 3. Treat accessibility as a system contract

The terminal UI must duplicate every critical visual signal with text. Reduced motion and no-color paths are not optional polish. They are part of the core product architecture because terminal software is often used in constrained or assistive contexts.

### 4. Use Python for experiments and AI-assisted workflows, not signal truth

Python is the right lane for datasets, evaluators, orchestration, and AI workflows around DSPy, LangChain, and LangSmith. Those systems can help with metadata, retrieval, labeling, and operator assistance. They should not overwrite validated signal metrics.

### 5. Keep symbolic research separate

Common Lisp gets its own lane so symbolic music semantics, annotation grammars, and language-heavy research do not dissolve into prompt glue or get buried in Python notebooks.

## Files Added Or Changed

| File | Purpose |
|------|---------|
| `cmd/artist-os-audio/main.go` | CLI entrypoint and mode selection |
| `internal/audio/ffmpeg.go` | real audio decode path |
| `internal/analysis/analysis.go` | proxy metric analysis and hotspot ranking |
| `internal/ui/app.go` | terminal dashboard with accessibility fallbacks |
| `internal/demo/demo.go` | deterministic demo audio fixture |
| `VISION.md` | product definition |
| `ROADMAP.md` | staged execution plan |
| `TECHSTACK.md` | lane ownership and toolchain decisions |
| `research/python/` | experiment and evaluator scaffold |
| `research/julia/` | scientific validation scaffold |
| `research/lisp/` | symbolic research lane scaffold |
| `research/matlab/` | optional parity lane scaffold |
| `openspec/` | planning and execution surface |

## Immediate Follow-On Work

The next chunk should not be more terminal chrome. It should be the first cross-lane validation loop:

1. define shared fixture outputs
2. implement the first Julia validation metrics
3. compare Julia outputs against the Go runtime outputs
4. document acceptable drift or mismatch thresholds
