"""Hand-checkable parsing cases, including unusual and missing values."""

from __future__ import annotations

import pytest
from hypothesis import given
from hypothesis import strategies as st

import parse
from jsonutil import DataError, Row
from vocab import PLAY_TYPES, Unmapped

PLAY: Row = {
    "id": "p1",
    "driveId": "d1",
    "driveNumber": 1,
    "playNumber": 2,
    "period": 1,
    "clock": {"minutes": 2, "seconds": 5},
    "offense": "Sample Tech",
    "defense": "Example State",
    "home": "Example State",
    "offenseScore": 7,
    "defenseScore": 3,
    "down": 3,
    "distance": 7,
    "yardline": 40,
    "yardsToGoal": 40,
    "yardsGained": 11,
    "scoring": False,
    "playType": "Pass Reception",
    "playText": "made up",
    "ppa": None,
}


def test_scores_are_stored_as_home_and_away() -> None:
    parsed = parse.play(PLAY, Unmapped())
    assert (parsed["homeScore"], parsed["awayScore"]) == (3, 7)
    assert parsed["clockSeconds"] == 125


def test_down_zero_means_no_down_and_missing_stays_missing() -> None:
    parsed = parse.play(PLAY | {"down": 0, "distance": 10, "playText": None}, Unmapped())
    assert parsed["down"] is None
    assert parsed["distance"] is None
    assert parsed["text"] is None
    assert parsed["ppa"] is None


def test_unknown_play_type_is_logged_not_guessed() -> None:
    unmapped = Unmapped()
    parsed = parse.play(PLAY | {"playType": "Flea Flicker Deluxe"}, unmapped)
    assert parsed["category"] == "other"
    assert unmapped.seen == {"play type: Flea Flicker Deluxe": 1}


@pytest.mark.parametrize("field", ["id", "offense", "period", "scoring"])
def test_missing_required_field_fails_loudly(field: str) -> None:
    broken = {k: v for k, v in PLAY.items() if k != field}
    with pytest.raises(DataError):
        parse.play(broken, Unmapped())


def test_betting_spread_and_hometown_are_dropped() -> None:
    points = parse.win_probability([{"playId": "p1", "homeWinProbability": 0.5, "spread": -7}])
    assert points == [{"playId": "p1", "home": 0.5}]
    entry = parse.roster_entry({"id": "1", "firstName": "A", "lastName": "B", "homeCity": "X"})
    assert set(entry) == {"id", "name", "jersey", "position", "year"}


@given(
    minutes=st.integers(0, 15),
    seconds=st.integers(0, 59),
    label=st.sampled_from(sorted(PLAY_TYPES)),
)
def test_any_known_play_parses(minutes: int, seconds: int, label: str) -> None:
    unmapped = Unmapped()
    row = PLAY | {"clock": {"minutes": minutes, "seconds": seconds}, "playType": label}
    parsed = parse.play(row, unmapped)
    assert parsed["clockSeconds"] == minutes * 60 + seconds
    assert not unmapped.seen
