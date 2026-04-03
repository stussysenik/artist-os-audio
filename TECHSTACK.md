# Tech Stack

## Stack Philosophy

This project uses multiple languages on purpose.

If one language owns product delivery, scientific validation, experimentation, and symbolic reasoning all at once, it usually becomes a mess. `artist-os-audio` keeps those responsibilities split.

## Current Lane Ownership

### Go

Role: operator runtime and terminal product surface.

Why:

- fast startup
- portable CLI distribution
- strong fit for terminal tooling
- good control over low-latency streaming flows
- practical path toward BSD and appliance packaging later

Current responsibilities:

- CLI entrypoint
- audio decoding integration
- live TUI
- accessible linear reporting
- first-pass product heuristics

### Julia

Role: primary scientific verification lane.

Why:

- excellent fit for signal processing and numerical work
- high-performance scientific computing without dropping into C for every experiment
- practical bridge between prototyping and production-grade numerical work

Current expectation:

- re-implement core metrics independently from the Go lane
- serve as the executable truth check for tempo, energy, flux, segmentation, and related metrics

### MATLAB

Role: optional parity and research-reference lane.

Why:

- still valuable for signal-processing exploration and comparison when available
- useful as a reference environment for algorithms already explored there

Constraint:

- verified locally on April 3, 2026: `matlab` is not installed in this workspace
- because of that, MATLAB is documented as a supported research lane, not the primary executable lane right now

### Python

Role: experimentation, validation harnesses, ML-assisted workflows, and ecosystem leverage.

Why:

- strongest general scientific and ML package ecosystem
- practical evaluation tooling
- easiest home for orchestration, experiments, and dataset workflows

Core responsibilities:

- reproducible research scripts
- fixture generation and validation reports
- AI-assisted annotation or retrieval experiments
- experiment tracking and evaluation

### Common Lisp

Role: symbolic reasoning and NLP-oriented research.

Why:

- strong fit for symbolic systems and language-heavy exploratory work
- useful for designing semantic structures, rule systems, and operator vocabularies

Expected responsibilities:

- symbolic annotation schemes
- music ontology work
- rule-driven interpretation and mapping layers

## Python Research Tooling

These tools are part of the intended Python research lane:

### DSPy

Use for:

- declarative LM programs
- optimization and evaluation of AI sub-pipelines
- model-portable prompt/program experiments

### LangChain

Use for:

- selective orchestration where agent/tool graphs are actually justified
- retrieval, tool wiring, and structured app glue when DSPy is not the right abstraction

### LangSmith

Use for:

- experiment traces
- evaluator datasets
- prompt or pipeline comparison
- auditability for AI-assisted workflows

Rule:

LLM tooling assists metadata, retrieval, explanation, and operator workflows. It does not define signal truth.

## Scientific Packages

### Python packages to include

- `dspy`
- `langchain`
- `langsmith`
- `numpy`
- `scipy`
- `pandas`
- `librosa`
- `soundfile`
- `pytest`

### Julia package direction

- FFT and DSP tooling
- statistics and plotting support
- explicit test fixtures and comparison scripts

### MATLAB package direction

- Signal Processing Toolbox when available
- parity scripts for independently checking validated metrics

## Data and Contracts

Canonical artifacts should be language-neutral where possible:

- JSON for metadata and contracts
- CSV or Parquet for tabular experiment exports
- WAV for reference fixtures where lossless comparison matters
- plain text and Markdown for reports and specs

## Accessibility Constraints

Accessibility is a stack concern, not a frontend concern.

That means:

- CLI output must have screen-reader-safe modes
- visual-only charts must have textual equivalents
- ANSI styling cannot carry meaning by itself
- motion must have a reduced-motion path
- research outputs should be serializable to simple textual reports

## Current Local Availability

Verified in this workspace on April 3, 2026:

- Python: available
- Julia: available
- SBCL: available
- Go: available
- ffmpeg: available
- MATLAB: not installed

That availability means the immediate executable stack is:

1. Go for product runtime
2. Julia for scientific verification
3. Python for research and AI tooling
4. Common Lisp for symbolic work

MATLAB remains a planned parity lane rather than a present dependency.
