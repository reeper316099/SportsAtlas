"""The demo build is deterministic, valid, matches the repo, and keeps nothing unwanted."""

from __future__ import annotations

import copy
import gzip
import json
from pathlib import Path

import pytest
from jsonutil import Row, as_row, as_rows
from validate import DEMO_TEAM, validate
from vocab import Unmapped

import build


def demo() -> Row:
    return build.build(
        build.DEMO_RAW,
        DEMO_TEAM,
        build.DEMO_REFRESHED,
        build.DEMO_RAW / "overrides.json",
        Unmapped(),
    )


def by_status(dataset: Row, status: str) -> list[Row]:
    return [g for g in as_rows(dataset["games"], "games") if g["status"] == status]


def test_same_input_gives_identical_bytes() -> None:
    assert build.encode(demo()) == build.encode(demo())


def test_committed_demo_dataset_is_current() -> None:
    committed = gzip.decompress(build.DEMO_OUT.read_bytes())
    assert committed == gzip.decompress(build.encode(demo())), "run build.py --demo"


def test_demo_covers_statuses_and_missing_data() -> None:
    dataset = demo()
    assert validate(dataset) == []
    assert dataset["demo"] is True
    assert len(by_status(dataset, "final")) == 10
    assert len(by_status(dataset, "cancelled")) == 1
    assert by_status(dataset, "scheduled")[0]["winProbability"] is None
    assert sum(g["winProbability"] is None for g in by_status(dataset, "final")) == 1


def test_unwanted_fields_never_reach_the_dataset() -> None:
    body = json.dumps(demo())
    assert "spread" not in body
    assert "homeCity" not in body


@pytest.mark.parametrize(
    ("field", "value"),
    [("down", 9), ("yardsToGoal", 101), ("driveId", "nope"), ("offense", "Somebody Else")],
)
def test_validator_rejects_impossible_plays(field: str, value: object) -> None:
    dataset = copy.deepcopy(demo())
    first = as_rows(by_status(dataset, "final")[0]["plays"], "plays")[0]
    first[field] = value
    assert validate(dataset)


def test_validator_rejects_wrong_score_and_wrong_demo_flag() -> None:
    dataset = copy.deepcopy(demo())
    as_row(by_status(dataset, "final")[0]["home"], "home")["points"] = 99
    dataset["demo"] = False
    assert len(validate(dataset)) >= 2


def test_demo_build_writes_where_asked(tmp_path: Path) -> None:
    target = tmp_path / "season.json.gz"
    assert build.main(["--demo", "--out", str(target)]) == 0
    assert target.exists()
