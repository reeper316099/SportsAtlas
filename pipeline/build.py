"""Compile raw responses into one compact, versioned, validated dataset."""

from __future__ import annotations

import argparse
import gzip
import json
import sys
from pathlib import Path

import parse
from jsonutil import DataError, Row, as_row, as_rows, flag, load, text, whole
from validate import DEMO_TEAM, SCHEMA_VERSION, validate
from vocab import Unmapped

ROOT = Path(__file__).resolve().parents[1]
DEMO_RAW = ROOT / "fixtures/synthetic/api"
DEMO_OUT = ROOT / "internal/data/demo/season.json.gz"
REAL_RAW = ROOT / "pipeline/cache/raw"
REAL_OUT = ROOT / "internal/data/real/season.json.gz"
DEMO_REFRESHED = "2099-12-01"


def optional_rows(raw: Path, name: str) -> list[Row] | None:
    """Load a response that may not exist; None means 'not available'."""
    path = raw / f"{name}.json"
    return as_rows(load(path), name) if path.exists() else None


def rows(raw: Path, name: str) -> list[Row]:
    """Load a response that must exist."""
    found = optional_rows(raw, name)
    if found is None:
        raise DataError(f"missing {name}.json; run fetch.py first")
    return found


def cancelled_ids(path: Path) -> set[int]:
    """CFBD has no 'cancelled' field, so cancellations are listed by hand."""
    if not path.exists():
        return set()
    ids = as_row(load(path), "overrides").get("cancelledGameIds", [])
    if not isinstance(ids, list) or not all(isinstance(i, int) for i in ids):
        raise DataError("cancelledGameIds must be a list of game ids")
    return set(ids)


def refreshed_at(raw: Path) -> str:
    """The newest fetch date recorded in the manifest."""
    manifest = as_row(load(raw / "manifest.json"), "manifest")
    dates = [text(as_row(entry, "entry"), "fetchedAt") for entry in manifest.values()]
    if not dates:
        raise DataError("manifest is empty")
    return max(dates)[:10]


def build(raw: Path, team: str, refreshed: str, overrides: Path, unmapped: Unmapped) -> Row:
    """Assemble the dataset from a folder of raw responses."""
    cancelled = cancelled_ids(overrides)
    schedule = rows(raw, "games")
    drives = [(whole(r, "gameId"), parse.drive(r, unmapped)) for r in rows(raw, "drives")]
    boxes = {whole(r, "id"): parse.team_stats(r) for r in rows(raw, "games_teams")}
    players = {whole(r, "id"): parse.player_stats(r) for r in rows(raw, "games_players")}

    plays: dict[int, list[Row]] = {}
    for path in sorted(raw.glob("plays_*.json")):
        for row in as_rows(load(path), path.name):
            plays.setdefault(whole(row, "gameId"), []).append(parse.play(row, unmapped))

    games: list[Row] = []
    for row in sorted(schedule, key=lambda r: (text(r, "startDate"), whole(r, "id"))):
        game = parse.game(row)
        game_id = whole(row, "id")
        game_plays = sorted(
            plays.get(game_id, []),
            key=lambda p: (whole(p, "driveNumber"), whole(p, "playNumber")),
        )
        if game_id in cancelled:
            status = "cancelled"
        elif flag(row, "completed"):
            status = "final"
        else:
            status = "in_progress" if game_plays else "scheduled"
        wp = optional_rows(raw, f"wp_{game_id}")
        game |= {
            "status": status,
            "plays": game_plays,
            "drives": sorted(
                (d for owner, d in drives if owner == game_id), key=lambda d: whole(d, "number")
            ),
            "teamStats": boxes.get(game_id),
            "playerStats": players.get(game_id),
            "winProbability": parse.win_probability(wp) if wp else None,
        }
        games.append(game)

    return {
        "schemaVersion": SCHEMA_VERSION,
        "demo": team == DEMO_TEAM,
        "team": team,
        "season": whole(schedule[0], "season"),
        "refreshedAt": refreshed,
        "games": games,
        "roster": [parse.roster_entry(r) for r in optional_rows(raw, "roster") or []],
        "playerSeasonStats": [
            parse.season_stat(r) for r in optional_rows(raw, "stats_player_season") or []
        ],
        "rankings": parse.rankings(optional_rows(raw, "rankings") or []),
    }


def encode(dataset: Row) -> bytes:
    """Serialise the same way every time: sorted keys and no timestamp inside the gzip."""
    body = json.dumps(dataset, sort_keys=True, separators=(",", ":"), ensure_ascii=False)
    return gzip.compress(body.encode("utf-8"), compresslevel=9, mtime=0)


def write_atomically(path: Path, data: bytes) -> None:
    """Never leave a half-written dataset behind."""
    path.parent.mkdir(parents=True, exist_ok=True)
    partial = path.with_name(path.name + ".partial")
    partial.write_bytes(data)
    partial.replace(path)


def main(argv: list[str] | None = None) -> int:
    """Build the demo or the real dataset."""
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--demo", action="store_true", help="build from the made-up fixtures")
    parser.add_argument("--out", type=Path, help="write somewhere else (used by tests)")
    args = parser.parse_args(argv)
    raw = DEMO_RAW if args.demo else REAL_RAW
    out = args.out or (DEMO_OUT if args.demo else REAL_OUT)
    unmapped = Unmapped()
    try:
        dataset = build(
            raw,
            DEMO_TEAM if args.demo else "Utah",
            DEMO_REFRESHED if args.demo else refreshed_at(raw),
            raw / "overrides.json" if args.demo else ROOT / "pipeline/overrides.json",
            unmapped,
        )
    except DataError as error:
        print(f"build: {error}", file=sys.stderr)
        return 1
    problems = validate(dataset)
    for problem in problems:
        print(f"validate: {problem}", file=sys.stderr)
    if problems:
        return 1
    for label, count in sorted(unmapped.seen.items()):
        print(f"unmapped {label} ({count})", file=sys.stderr)
    data = encode(dataset)
    write_atomically(out, data)
    games = as_rows(dataset["games"], "games")
    total = sum(len(as_rows(g["plays"], "plays")) for g in games)
    print(f"built {out.name}: {len(games)} games, {total} plays, {len(data)} bytes")
    return 0


if __name__ == "__main__":
    sys.exit(main())
