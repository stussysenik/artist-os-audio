# Julia Lane

Julia is the primary executable scientific verification lane for this repo.

Responsibilities:

- independent implementations of core metrics
- comparison against Go outputs on shared fixtures
- numerical experiments that are rigorous enough to challenge product heuristics

Expected near-term targets:

- BPM estimation
- bass energy
- beat strength
- spectral flux
- segment ranking

Suggested bootstrap:

```bash
cd research/julia
julia --project=. bootstrap.jl
```
