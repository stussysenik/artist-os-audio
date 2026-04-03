# OpenSpec Planning

This repository uses OpenSpec as the planning surface for the scientific-first buildout of `artist-os-audio`.

## Entry Points

- Project context: [`project.md`](./project.md)
- OpenSpec config: [`config.yaml`](./config.yaml)
- Active bootstrap change: [`changes/bootstrap-scientific-audio-workstation`](./changes/bootstrap-scientific-audio-workstation)
- Execution tasks: [`changes/bootstrap-scientific-audio-workstation/tasks.md`](./changes/bootstrap-scientific-audio-workstation/tasks.md)

## Working Model

- Repo docs such as `VISION.md`, `ROADMAP.md`, and `TECHSTACK.md` describe the product and research direction.
- OpenSpec turns that direction into explicit capabilities, architecture decisions, and executable tasks.
- The first change captures the workstation bootstrap that now exists in code plus the immediate next validation work.
- Future implementation chunks should map cleanly back to one or more OpenSpec tasks.

## Current Focus

The active bootstrap change defines four initial capability lanes:

- `terminal-analysis-runtime`
- `accessibility-contracts`
- `scientific-validation-lanes`
- `research-orchestration`
