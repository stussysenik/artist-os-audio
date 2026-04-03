# Vision

## One Sentence

`artist-os-audio` is an accessibility-first, terminal-native music intelligence workstation for DJs, curators, and breaking projects, backed by scientifically verified analysis rather than vibes-only heuristics.

## What We Are Building

We are building a focused operator environment for understanding music at multiple levels:

- signal level: tempo, energy, spectral movement, transients, dynamics
- structural level: intros, drops, breakdowns, transitions, blendable windows
- task level: DJ preparation, curation, set construction, sampling, movement practice
- research level: reproducible experiments, model evaluation, symbolic reasoning, and validation

The terminal interface matters, but it is not the whole product. It is the main operator surface layered on top of a deeper scientific stack.

## What We Are Not Building First

We are not starting by building a general-purpose desktop OS.

We are not starting by building a full DAW.

We are not starting by chasing generic AI chat features.

The right order is:

1. prove the analysis workflow
2. prove the accessibility model
3. prove the research and validation pipeline
4. only then harden it into a more restricted appliance or bootable environment

## Product Thesis

Most audio tools split the workflow badly:

- one tool for listening
- another for waveform editing
- another for notes
- another for research
- another for performance prep

That fragmentation is especially weak for DJs and movement-based projects where timing, feel, transitions, and embodied use matter.

`artist-os-audio` should collapse those layers into one environment where:

- the machine listens carefully
- the metrics are inspectable
- the research is reproducible
- the outputs are usable in real practice

## Core Principles

### Scientific First

Claims about music analysis should be backed by reproducible computation. Heuristics are allowed as scaffolding, but not as the final truth layer.

### Accessibility First

Accessibility is a defining system constraint, not a QA pass. Every critical visual needs a text equivalent. Motion, color, and density must degrade cleanly.

### Local First

Tracks, annotations, experiments, and evaluations should run locally by default. Cloud systems can assist, but the core workstation should not depend on them for basic use.

### Terminal Native

The terminal is not a gimmick here. It gives speed, composability, remote access, low overhead, and screen-reader friendliness when handled correctly.

### Multi-Lane Verification

No single language gets to own the truth. The product lane and the scientific lane are separate on purpose.

- Go owns the operator runtime
- Julia and optionally MATLAB own rigorous signal-validation lanes
- Python owns experimentation, orchestration, and evaluation tooling
- Common Lisp owns symbolic and NLP-oriented research

## Primary Users

### DJ / Curator

Needs fast answers about energy, pacing, blend points, compatibility, and set construction.

### Breaking Project

Needs music segmented and described in a way that supports practice, movement mapping, and session planning.

### Research Operator

Needs a reproducible lab for comparing algorithms, validating metrics, and testing model-assisted workflows.

## Long-Term Direction

If this workstation proves itself, the later `Artist OS` form can become:

- a restricted boot environment
- a dedicated FreeBSD or similarly hardened appliance
- a single-purpose analysis console with pre-loaded tooling
- no generic desktop distractions

But the OS shell only matters if the product workflow is already excellent.

The real product is the audio intelligence environment.
