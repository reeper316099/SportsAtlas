"""Tests for the commit guard, using throwaway git repositories and made-up data."""

from __future__ import annotations

import gzip
import json
import subprocess
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import guard

PLAY = {"yardsToGoal": 10, "playText": "made up", "offense": "Nobody"}
FAKE_KEY = "k" * 40


def stage(root: Path, name: str, data: bytes) -> None:
    """Write a file and force it into the index, as a careless commit would."""
    target = root / name
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_bytes(data)
    subprocess.run(["git", "-C", str(root), "add", "-f", name], check=True)


@pytest.fixture
def repo(tmp_path: Path) -> Path:
    """An empty git repository."""
    subprocess.run(["git", "init", "-q", str(tmp_path)], check=True)
    return tmp_path


@pytest.mark.parametrize(
    "name",
    [".env", ".env.local", "pipeline/cache/a.json", "internal/data/real/s.gz", "x/data.zip"],
)
def test_forbidden_paths_are_blocked(repo: Path, name: str) -> None:
    stage(repo, name, b"harmless")
    assert guard.main(["--root", str(repo)]) == 1


@pytest.mark.parametrize("name", ["season.json", "docs/dump.json.gz", "fixtures/synthetic/a.json"])
def test_cfbd_shaped_data_is_blocked(repo: Path, name: str) -> None:
    body = json.dumps([PLAY]).encode()
    stage(repo, name, gzip.compress(body) if name.endswith(".gz") else body)
    assert guard.main(["--root", str(repo)]) == 1


def test_marked_synthetic_fixture_is_allowed(repo: Path) -> None:
    stage(
        repo,
        "fixtures/synthetic/a.json",
        json.dumps([PLAY | {"offense": "Example State"}]).encode(),
    )
    assert guard.main(["--root", str(repo)]) == 0


def test_source_code_naming_the_fields_is_allowed(repo: Path) -> None:
    stage(repo, "parse.py", b'FIELDS = ["yardsToGoal", "playText"]\n')
    assert guard.main(["--root", str(repo)]) == 0


def test_api_key_is_blocked_and_never_printed(
    repo: Path, capsys: pytest.CaptureFixture[str]
) -> None:
    (repo / ".env").write_text(f"CFBD_API_KEY={FAKE_KEY}\n", encoding="utf-8")
    stage(repo, "notes.md", f"token {FAKE_KEY}".encode())
    assert guard.main(["--root", str(repo), "--all"]) == 1
    output = capsys.readouterr()
    assert FAKE_KEY not in output.out + output.err
