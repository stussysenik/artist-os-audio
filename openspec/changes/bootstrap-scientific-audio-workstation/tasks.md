# Tasks: Bootstrap Scientific Audio Workstation

## Phase 1: Terminal Analysis Runtime

### 1.1 Add a runnable CLI bootstrap
- [x] Create a Go CLI entrypoint with demo mode and real-file mode
- [x] Support screen-reader-safe report output
- [x] Support reduced-motion and no-color runtime options

### 1.2 Add local audio analysis primitives
- [x] Add ffmpeg-based mono decode support for real audio files
- [x] Add a deterministic synthetic demo track generator
- [x] Add BPM estimation, proxy dimensions, hotness scoring, and segment summaries

### 1.3 Add an interactive terminal dashboard
- [x] Render live diagrams for hotness, bass, beat, and flux
- [x] Duplicate critical visual signals with textual summaries
- [x] Keep keyboard-only navigation and pause/scrub controls

## Phase 2: Accessibility Contracts

### 2.1 Make accessibility a first-class system surface
- [x] Add `--screen-reader` linear-report mode
- [x] Add `--reduced-motion` support
- [x] Add `--no-color` support
- [x] Honor `NO_COLOR` and dumb-terminal fallbacks

### 2.2 Document the accessibility position
- [x] Describe accessibility constraints in `README.md`
- [x] Record accessibility as a stack constraint in `TECHSTACK.md`
- [x] Record accessibility as a product principle in `VISION.md`

## Phase 3: Scientific Validation Lanes

### 3.1 Establish lane ownership and scaffolding
- [x] Define lane ownership in `TECHSTACK.md`
- [x] Add the Julia research scaffold
- [x] Add the Python research scaffold
- [x] Add the Common Lisp research scaffold
- [x] Add the optional MATLAB parity scaffold

### 3.2 Create the first validation contract
- [x] Define canonical analysis dimension names in the Python lane
- [x] Add a minimal Python test for the canonical contract
- [ ] Add shared fixture output contracts for Go and Julia
- [ ] Implement the first independent Julia metric checks

## Phase 4: Research Orchestration

### 4.1 Establish AI-assisted research boundaries
- [x] Document DSPy, LangChain, and LangSmith as part of the Python lane
- [x] State that AI tooling cannot define signal truth
- [x] Add a Python project scaffold with the intended dependencies

### 4.2 Tighten experiment workflow
- [ ] Add the first Python validation script that reads shared fixture outputs
- [ ] Add evaluator/report output conventions for future experiments

## Phase 5: OpenSpec Planning Surface

### 5.1 Add OpenSpec structure
- [x] Add `openspec/README.md`
- [x] Add `openspec/config.yaml`
- [x] Add `openspec/project.md`
- [x] Add the bootstrap proposal, design, and tasks

### 5.2 Keep execution pressure on validation
- [ ] Add the next OpenSpec change for cross-language metric parity
- [ ] Land the first Julia-vs-Go comparison work against that change

## Phase 6: Verification

### 6.1 Verify current bootstrap
- [x] `go test ./...`
- [x] `go run ./cmd/artist-os-audio -demo -screen-reader`
- [x] `python3 -m pytest research/python/tests`
- [x] `julia --project=research/julia -e 'println(Base.active_project())'`
