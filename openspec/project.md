# artist-os-audio OpenSpec Context

## Purpose

`artist-os-audio` is a terminal-first, accessibility-first music analysis workstation with a scientific verification layer.

The product is not just a TUI. It is a split-lane system where:

- Go owns the operator-facing runtime
- Julia owns the primary executable scientific verification path
- Python owns experiments, evaluation, and AI-assisted orchestration
- Common Lisp owns symbolic and NLP-oriented research
- MATLAB remains an optional parity lane when available

## Current State

- `cmd/artist-os-audio/main.go`: CLI entrypoint with demo mode, file mode, screen-reader mode, reduced motion, and no-color support
- `internal/audio/ffmpeg.go`: ffmpeg-based mono float decode path for real audio files
- `internal/analysis/analysis.go`: BPM estimation, eight proxy dimensions, hotness ranking, and segment summaries
- `internal/ui/app.go`: Bubble Tea dashboard with textual duplication of critical signals
- `internal/demo/demo.go`: deterministic synthetic dance track generator for repeatable local tests
- `research/python/`: research package scaffold with canonical dimension contracts and tests
- `research/julia/`: Julia project scaffold for scientific verification
- `research/lisp/`: symbolic research lane placeholder
- `VISION.md`, `ROADMAP.md`, `TECHSTACK.md`: product, execution, and stack docs

## Constraints

- Accessibility is a hard requirement from day one.
- Product heuristics must not silently become scientific truth.
- Terminal output must degrade cleanly for screen readers, no-color terminals, and reduced-motion preferences.
- Core metrics should be compared across lanes before they are treated as validated.
- The repo should remain useful before any future appliance or OS hardening work.

## Verification Commands

- `go test ./...`
- `go run ./cmd/artist-os-audio -demo -screen-reader`
- `python3 -m pytest research/python/tests`
- `julia --project=research/julia -e 'println(Base.active_project())'`

## Execution Model

The umbrella OpenSpec change for the bootstrap is `bootstrap-scientific-audio-workstation`.

Use it this way:

1. Review the capability boundaries in the bootstrap proposal and design.
2. Land implementation chunks that map to one capability lane at a time.
3. Prefer validation work that tightens the contract between Go and Julia before adding speculative AI layers.
4. Keep AI-assisted workflows explicitly separated from validated signal metrics.

## Parallel Lanes

- Lane A: Go runtime, decode, analysis, and accessible terminal surface
- Lane B: Julia validation metrics and fixture parity
- Lane C: Python experiments, evaluators, DSPy, LangChain, and LangSmith
- Lane D: symbolic research, ontology work, and language-driven operator semantics

These lanes are guidance, not hard isolation. If two chunks need the same files, land them sequentially.
