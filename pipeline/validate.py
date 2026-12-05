"""Fail loudly on an impossible dataset. The Go loader must enforce these same rules."""

from __future__ import annotations

import argparse
import gzip
import json
import sys
from pathlib import Path

from jsonutil import DataError, Row, as_row, as_rows, opt_whole, text, whole

SCHEMA_VERSION = 1
DEMO_TEAM = "Example State"
STATUSES = ("final", "scheduled", "in_progress", "cancelled")


def _in_range(row: Row, key: str, low: int, high: int, where: str, problems: list[str]) -> None:
    """Record a problem if a present number is out of range."""
    value = opt_whole(row, key)
    if value is not None and not low <= value <= high:
        problems.append(f"{where}: {key}={value} outside {low}..{high}")


def _check_final(game: Row, where: str, problems: list[str]) -> None:
    """A finished game needs a score that matches its quarter scores."""
    for prefix in ("home", "away"):
        half = as_row(game[prefix], prefix)
        points, quarters = opt_whole(half, "points"), half.get("lineScores")
        if points is None or points < 0:
            problems.append(f"{where}: final game without a valid {prefix} score")
        elif isinstance(quarters, list) and sum(quarters) != points:
            problems.append(f"{where}: {prefix} quarter scores do not add up to the final")


def _check_game(game: Row, team: str, problems: list[str]) -> None:
    """Check one game and everything inside it."""
    where = f"game {whole(game, 'id')}"
    status = text(game, "status")
    if status not in STATUSES:
        problems.append(f"{where}: unknown status {status!r}")
    sides = [text(as_row(game[p], p), "team") for p in ("home", "away")]
    if sides.count(team) != 1:
        problems.append(f"{where}: {team} must be exactly one of the two sides")
    if status == "final":
        _check_final(game, where, problems)

    plays = as_rows(game.get("plays"), "plays")
    if status in ("scheduled", "cancelled") and plays:
        problems.append(f"{where}: a {status} game cannot have plays")
    drive_ids = {text(d, "id") for d in as_rows(game.get("drives"), "drives")}
    play_ids: set[str] = set()
    for play in plays:
        here = f"{where} play {text(play, 'id')}"
        if text(play, "id") in play_ids:
            problems.append(f"{here}: duplicate id")
        play_ids.add(text(play, "id"))
        if text(play, "driveId") not in drive_ids:
            problems.append(f"{here}: unknown drive")
        if {text(play, "offense"), text(play, "defense")} != set(sides):
            problems.append(f"{here}: teams do not match the game")
        _in_range(play, "period", 1, 20, here, problems)
        _in_range(play, "clockSeconds", 0, 900, here, problems)
        _in_range(play, "down", 1, 4, here, problems)
        _in_range(play, "distance", 0, 100, here, problems)
        _in_range(play, "yardLine", 0, 100, here, problems)
        _in_range(play, "yardsToGoal", 0, 100, here, problems)
        _in_range(play, "yardsGained", -100, 100, here, problems)
        _in_range(play, "homeScore", 0, 250, here, problems)
        _in_range(play, "awayScore", 0, 250, here, problems)

    if game.get("winProbability") is not None:
        for point in as_rows(game["winProbability"], "winProbability"):
            chance = point.get("home")
            if not isinstance(chance, int | float) or not 0 <= chance <= 1:
                problems.append(f"{where}: win probability outside 0..1")
                break


def validate(dataset: Row) -> list[str]:
    """Return every problem found; an empty list means the dataset is usable."""
    problems: list[str] = []
    try:
        if whole(dataset, "schemaVersion") != SCHEMA_VERSION:
            problems.append("unsupported schemaVersion")
        team = text(dataset, "team")
        if dataset.get("demo") is not (team == DEMO_TEAM):
            problems.append("the demo flag must be set exactly for the made-up team")
        text(dataset, "refreshedAt")
        games = as_rows(dataset.get("games"), "games")
        if not games:
            problems.append("no games")
        ids = [whole(g, "id") for g in games]
        if len(ids) != len(set(ids)):
            problems.append("duplicate game ids")
        for game in games:
            _check_game(game, team, problems)
    except (DataError, KeyError) as error:
        problems.append(f"malformed dataset: {error}")
    return problems


def main(argv: list[str] | None = None) -> int:
    """Validate a built dataset file."""
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("dataset", type=Path)
    args = parser.parse_args(argv)
    dataset = as_row(json.loads(gzip.decompress(args.dataset.read_bytes())), "dataset")
    problems = validate(dataset)
    for problem in problems:
        print(f"validate: {problem}", file=sys.stderr)
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
