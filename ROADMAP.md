# Roadmap

## Stage 0: Scientific Grounding

Goal: make the repo honest about where truth comes from.

- define canonical audio dimensions and metric contracts
- separate product heuristics from validation-grade computation
- establish Julia as the executable scientific verification lane
- document MATLAB parity as an optional research lane when available
- establish Python as the experiment and evaluation layer
- establish Common Lisp as the symbolic research lane

Exit criteria:

- shared metric vocabulary across Go, Julia, Python, and docs
- at least one reproducible end-to-end validation fixture
- stack docs and architecture docs match the repo reality

## Stage 1: Single-Track Analysis Workstation

Goal: make one track deeply inspectable from the terminal.

- decode local audio reliably
- compute BPM and first-pass feature dimensions
- render live terminal diagrams and linear accessible reports
- expose hot segments, dominant dimensions, and structural cues
- make color and motion optional rather than required

Exit criteria:

- one-command analysis of a local track
- screen-reader-safe report mode
- stable CLI contract for later automation

## Stage 2: Scientific Verification Loop

Goal: stop trusting one implementation.

- implement the same core metrics in Julia
- compare Go outputs against Julia validation outputs on shared fixtures
- add optional MATLAB scripts for parity tests where available
- create fixture reports showing drift, error bounds, and failure modes
- promote only metrics that survive cross-lane comparison

Exit criteria:

- cross-language validation suite for core metrics
- documented acceptable error thresholds
- visible distinction between experimental and validated metrics

## Stage 3: Crates, Sets, and Compatibility

Goal: move from single tracks to operator decisions.

- analyze folders, crates, and playlists
- estimate cross-track compatibility
- rank blend points and transition candidates
- surface intro/outro windows, lift zones, and clash risks
- persist derived metadata locally

Exit criteria:

- useful batch mode for real DJ prep
- searchable local index of analyzed music
- repeatable compatibility scoring on a real library subset

## Stage 4: Breaking Mode

Goal: connect the audio analysis to embodied training workflows.

- annotate songs with movement-oriented landmarks
- detect and rank practice-friendly loops or phrases
- expose session plans for drills, combos, and tempo progression
- integrate with breaking projects as a music-intelligence backend

Exit criteria:

- at least one breaking workflow that is genuinely easier than the current fragmented stack
- audio outputs usable inside practice sessions, not just post-hoc analysis

## Stage 5: AI Research Layer

Goal: use LLM tooling where it helps, without confusing it with signal truth.

- use DSPy for compile-and-evaluate style prompt/program experiments
- use LangChain for selective orchestration where tool graphs are justified
- use LangSmith for traces, datasets, evaluators, and experiment review
- keep model-generated annotations clearly separated from validated DSP metrics

Exit criteria:

- experiment tracking for AI-assisted pipelines
- evaluator datasets for annotation, segmentation, or retrieval tasks
- no silent mixing of symbolic/LLM guesses with validated signal measurements

## Stage 6: Appliance Hardening

Goal: turn the workstation into a tighter operating environment.

- package the runtime and scientific lanes into a reproducible environment
- reduce dependency on general desktop workflows
- evaluate FreeBSD or similar substrate for the dedicated appliance form
- lock the scope around audio intelligence only

Exit criteria:

- reproducible install or image
- restricted single-purpose workflow
- hard boundary against generic-computing drift
