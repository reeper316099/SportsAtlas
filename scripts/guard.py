"""Block real CFBD data, private files and the API key from being committed."""

from __future__ import annotations

import argparse
import gzip
import subprocess
import sys
from pathlib import Path, PurePosixPath

FORBIDDEN_DIRS = ("pipeline/cache/", "internal/data/real/", "scratch/")
ARCHIVES = (".zip", ".tar", ".tgz", ".7z", ".rar")
DATA_SUFFIXES = (".json", ".jsonl", ".ndjson", ".csv", ".gz", ".txt")
SYNTHETIC_DIRS = ("fixtures/synthetic/", "internal/data/demo/", "pipeline/tests/fixtures/")
SYNTHETIC_MARKER = b"Example State"
# Field names that appear in CFBD responses; two or more in a data file means "looks like CFBD".
SIGNATURES = (
    b"yardsToGoal",
    b"playText",
    b"offenseConference",
    b"startYardsToGoal",
    b"homeWinProbability",
    b"homeConference",
    b"homeLineScores",
)


def path_problem(path: str) -> str | None:
    """Return why a path may never be committed, judged by its name alone."""
    lower = path.lower()
    name = PurePosixPath(lower).name
    if lower.startswith(FORBIDDEN_DIRS):
        return "private data directory"
    if name == ".env" or (name.startswith(".env.") and name != ".env.example"):
        return "environment file that may hold the API key"
    if lower.endswith(ARCHIVES):
        return "archive files cannot be inspected"
    return None


def content_problem(path: str, data: bytes, key: bytes | None) -> str | None:
    """Return why a file's contents may never be committed."""
    if path.lower().endswith(".gz"):
        try:
            data = gzip.decompress(data)
        except (OSError, EOFError):
            return "unreadable gzip file"
    if key and key in data:
        return "contains the CFBD API key"
    if not path.lower().endswith(DATA_SUFFIXES):
        return None
    if sum(signature in data for signature in SIGNATURES) < 2:
        return None
    if path.startswith(SYNTHETIC_DIRS) and SYNTHETIC_MARKER in data:
        return None
    return "looks like CFBD data"


def read_key(root: Path) -> bytes | None:
    """Read the local API key, if any, so the guard can search for it without printing it."""
    env = root / ".env"
    if not env.is_file():
        return None
    for line in env.read_text(encoding="utf-8").splitlines():
        name, _, value = line.partition("=")
        if name.strip() == "CFBD_API_KEY":
            cleaned = value.strip().strip("\"'")
            return cleaned.encode() if len(cleaned) >= 16 else None
    return None


def git(root: Path, *args: str) -> bytes:
    """Run a git command and return its raw output, failing loudly on errors."""
    return subprocess.run(["git", "-C", str(root), *args], check=True, capture_output=True).stdout


def check(root: Path, staged_only: bool) -> list[str]:
    """Check staged (or all tracked) files, reading what git would commit, not the working copy."""
    if staged_only:
        listing = git(root, "diff", "--cached", "--name-only", "-z", "--diff-filter=ACMR")
    else:
        listing = git(root, "ls-files", "-z")
    key = read_key(root)
    problems = []
    for raw in listing.split(b"\0"):
        if not raw:
            continue
        path = raw.decode("utf-8", errors="surrogateescape")
        reason = path_problem(path) or content_problem(path, git(root, "show", f":{path}"), key)
        if reason:
            problems.append(f"{path}: {reason}")
    return problems


def main(argv: list[str] | None = None) -> int:
    """Command-line entry point; a non-zero exit blocks the commit or fails CI."""
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--all", action="store_true", help="check every tracked file")
    parser.add_argument("--root", type=Path, default=Path.cwd())
    args = parser.parse_args(argv)
    problems = check(args.root, staged_only=not args.all)
    for problem in problems:
        print(f"guard: BLOCKED {problem}", file=sys.stderr)
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
