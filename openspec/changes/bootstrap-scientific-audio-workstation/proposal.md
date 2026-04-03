# Bootstrap Scientific Audio Workstation

## Summary

Bootstrap `artist-os-audio` as a scientific-first music analysis workstation rather than a TUI-only toy. The repo should ship an accessible terminal runtime, explicit research lanes, and a clear contract that separates product heuristics from validated signal computation.

## Why

The core risk in this project is false confidence: terminal dashboards can look convincing long before the underlying metrics are actually trustworthy. At the same time, pure research code without an operator surface will not prove the product.

We need one bootstrap change that establishes both halves together:

- a real operator-facing runtime for immediate use
- a real validation-oriented research structure so the runtime does not drift into unverified claims

## What Changes

- Add an accessible terminal analysis runtime in Go with demo-track and real-file modes.
- Define canonical scientific and product docs: vision, roadmap, and tech stack.
- Add explicit research lanes for Julia, Python, Common Lisp, and optional MATLAB parity.
- Define the bootstrap as OpenSpec capabilities with executable tasks and near-term validation priorities.
- Keep the first shipped metrics clearly labeled as proxy dimensions pending deeper cross-lane validation.

## Capabilities

### New Capabilities

- `terminal-analysis-runtime`: local audio decoding, single-track analysis, live terminal views, and accessible linear reports
- `accessibility-contracts`: screen-reader mode, reduced-motion mode, no-color mode, and textual duplication of visual signals
- `scientific-validation-lanes`: Julia-first validation path plus optional MATLAB parity and cross-language metric contracts
- `research-orchestration`: Python-based experiment scaffolding for evaluators, datasets, DSPy, LangChain, and LangSmith

### Modified Capabilities

- None

## Impact

- Adds a runnable Go-based workstation bootstrap.
- Adds OpenSpec planning structure under `openspec/`.
- Adds research scaffolding under `research/`.
- Defines the next execution priority as metric validation, not UI inflation.
