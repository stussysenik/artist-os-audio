# Python Lane

Purpose:

- scientific validation helpers
- experiment orchestration
- dataset and evaluation tooling
- DSPy, LangChain, and LangSmith integration

This lane should own:

- reproducible experiment scripts
- evaluation datasets and reports
- AI-assisted but non-authoritative workflows

This lane should not quietly become the only truth source for DSP metrics. Validated signal metrics still need independent comparison against the Julia lane.

Suggested setup:

```bash
cd research/python
python3 -m venv .venv
source .venv/bin/activate
pip install -e .
pytest
```
