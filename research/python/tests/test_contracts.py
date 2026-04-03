from artist_os_audio_research import CANONICAL_DIMENSIONS, canonical_dimension_set


def test_canonical_dimensions_are_unique() -> None:
    assert len(CANONICAL_DIMENSIONS) == len(set(CANONICAL_DIMENSIONS))


def test_hotness_dimension_is_present() -> None:
    assert "hotness" in canonical_dimension_set()
