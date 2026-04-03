"""Shared research contracts for cross-language validation.

These names are the canonical analysis dimensions the product and research
lanes should agree on before cross-language comparisons are trusted.
"""

CANONICAL_DIMENSIONS = (
    "bpm_stability",
    "bass_energy",
    "vocal_presence",
    "beat_strength",
    "spectral_flux",
    "rhythm_complexity",
    "harmonic_richness",
    "dynamic_range",
    "hotness",
)


def canonical_dimension_set() -> set[str]:
    """Return the canonical dimension names as a set."""

    return set(CANONICAL_DIMENSIONS)
