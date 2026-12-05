"""Download Utah's current season from CFBD, politely and within a call budget.

Scope: one team, one season. Do not widen it without the owner's written OK.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from collections.abc import Callable
from dataclasses import dataclass, field
from datetime import UTC, datetime
from http.client import HTTPException
from pathlib import Path

from jsonutil import DataError, Row, as_row, as_rows, flag, load, text, whole

ROOT = Path(__file__).resolve().parents[1]
RAW = ROOT / "pipeline/cache/raw"
BASE = "https://api.collegefootballdata.com"
TEAM = "Utah"
YEAR = 2026
DEFAULT_BUDGET = 80
RETRY_STATUSES = (429, 500, 502, 503, 504)
ATTEMPTS = 4
PAUSE_SECONDS = 1.0

# A transport takes (url, headers) and returns (status, body). Tests pass a fake one.
Transport = Callable[[str, dict[str, str]], tuple[int, bytes]]


class FetchError(Exception):
    """A download failed or was refused. Messages never include the key."""


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    """Refuse redirects, which would otherwise resend the key to another address."""

    def redirect_request(self, *args: object, **kwargs: object) -> None:
        """Returning None turns the redirect into an error."""
        return None


def http_transport(url: str, headers: dict[str, str]) -> tuple[int, bytes]:
    """Make one real HTTPS request."""
    if not url.startswith(BASE + "/"):
        raise FetchError("refusing to send the key anywhere but CFBD")
    opener = urllib.request.build_opener(_NoRedirect)
    request = urllib.request.Request(url, headers=headers)  # noqa: S310 (https checked above)
    try:
        with opener.open(request, timeout=60) as response:
            return response.status, response.read()
    except urllib.error.HTTPError as error:
        return error.code, b""
    except (urllib.error.URLError, HTTPException, TimeoutError, ConnectionError) as error:
        raise OSError(type(error).__name__) from None


def read_key(root: Path) -> str:
    """Read the key from the environment, or from the local .env file."""
    key = os.environ.get("CFBD_API_KEY", "")
    env = root / ".env"
    if not key and env.is_file():
        for line in env.read_text(encoding="utf-8").splitlines():
            name, _, value = line.partition("=")
            if name.strip() == "CFBD_API_KEY":
                key = value.strip().strip("\"'")
    if not key:
        raise FetchError("CFBD_API_KEY is not set (environment or .env)")
    return key


def url_for(path: str, params: dict[str, str | int]) -> str:
    """Build a request address with parameters in a stable order."""
    query = urllib.parse.urlencode(sorted(params.items()))
    return f"{BASE}{path}?{query}" if query else f"{BASE}{path}"


@dataclass
class Client:
    """Cached, counted, budgeted downloads."""

    folder: Path
    key: str
    budget: int = DEFAULT_BUDGET
    refresh: bool = False
    transport: Transport = http_transport
    sleep: Callable[[float], None] = time.sleep
    calls: int = field(default=0, init=False)

    def manifest(self) -> Row:
        """What has been downloaded: URL, date, size and checksum per file."""
        path = self.folder / "manifest.json"
        return as_row(load(path), "manifest") if path.exists() else {}

    def cached(self, name: str, url: str) -> bool:
        """True only if the file on disk is exactly what we recorded for this URL."""
        entry = self.manifest().get(name)
        path = self.folder / f"{name}.json"
        if entry is None or not path.exists():
            return False
        record = as_row(entry, name)
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        return record.get("url") == url and record.get("sha256") == digest

    def get(self, name: str, path: str, params: dict[str, str | int]) -> object:
        """Return a response from the cache, downloading it only when needed."""
        url = url_for(path, params)
        target = self.folder / f"{name}.json"
        if self.refresh or not self.cached(name, url):
            self._store(name, url, self._download(url))
        return load(target)

    def _download(self, url: str) -> bytes:
        """Request with retries and growing pauses. Every attempt counts against the budget."""
        headers = {
            "Authorization": f"Bearer {self.key}",
            "Accept": "application/json",
            "User-Agent": "season-pipeline",
        }
        problem = ""
        for attempt in range(ATTEMPTS):
            if self.calls >= self.budget:
                raise FetchError(f"call budget of {self.budget} reached before {url}")
            self.sleep(PAUSE_SECONDS if attempt == 0 else PAUSE_SECONDS * 2**attempt)
            self.calls += 1
            try:
                status, body = self.transport(url, headers)
            except OSError as error:
                problem = str(error)
                continue
            if status == 200:
                return body
            problem = f"HTTP {status}"
            if status not in RETRY_STATUSES:
                break
        raise FetchError(f"{problem} for {url}")

    def _store(self, name: str, url: str, body: bytes) -> None:
        """Save a response and record where it came from."""
        try:
            json.loads(body)
        except ValueError:
            raise FetchError(f"response was not JSON for {url}") from None
        self.folder.mkdir(parents=True, exist_ok=True)
        (self.folder / f"{name}.json").write_bytes(body)
        manifest = self.manifest()
        manifest[name] = {
            "url": url,
            "fetchedAt": datetime.now(UTC).isoformat(timespec="seconds"),
            "bytes": len(body),
            "sha256": hashlib.sha256(body).hexdigest(),
        }
        (self.folder / "manifest.json").write_text(
            json.dumps(manifest, indent=1, sort_keys=True), encoding="utf-8"
        )


def season_requests() -> list[tuple[str, str, dict[str, str | int]]]:
    """The requests that do not depend on the schedule."""
    team: dict[str, str | int] = {"year": YEAR, "team": TEAM}
    both: dict[str, str | int] = team | {"seasonType": "both"}
    return [
        ("games", "/games", both),
        ("drives", "/drives", both),
        ("games_teams", "/games/teams", both),
        ("games_players", "/games/players", both),
        ("stats_player_season", "/stats/player/season", both),
        ("roster", "/roster", team),
        ("rankings", "/rankings", {"year": YEAR, "seasonType": "both"}),
    ]


def game_requests(games: list[Row]) -> list[tuple[str, str, dict[str, str | int]]]:
    """Plays and win probability, only for games that have been played."""
    out: list[tuple[str, str, dict[str, str | int]]] = []
    for game in games:
        if not flag(game, "completed"):
            continue
        week, kind, game_id = whole(game, "week"), text(game, "seasonType"), whole(game, "id")
        params: dict[str, str | int] = {
            "year": YEAR,
            "team": TEAM,
            "week": week,
            "seasonType": kind,
        }
        out.append((f"plays_{kind}_w{week:02d}", "/plays", params))
        out.append((f"wp_{game_id}", "/metrics/wp", {"gameId": game_id}))
    return out


def dry_run(client: Client) -> None:
    """Show what a run would download, without any network access."""
    wanted = season_requests()
    games_url = url_for("/games", wanted[0][2])
    known = client.cached("games", games_url)
    if known:
        wanted += game_requests(as_rows(load(client.folder / "games.json"), "games"))
    new = 0
    for name, path, params in wanted:
        url = url_for(path, params)
        hit = not client.refresh and client.cached(name, url)
        new += not hit
        print(f"{'cached ' if hit else 'would fetch'} {url}")
    if not known:
        print("plays and win probability: 2 more calls per completed game")
    print(f"dry run: {new} calls listed, budget {client.budget}, 0 made")


def run(client: Client) -> None:
    """Download everything needed for the season."""
    games: list[Row] = []
    for name, path, params in season_requests():
        body = client.get(name, path, params)
        if name == "games":
            games = as_rows(body, "games")
    for name, path, params in game_requests(games):
        client.get(name, path, params)


def main(argv: list[str] | None = None) -> int:
    """Command-line entry point."""
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--refresh", action="store_true", help="download again, ignoring cache")
    parser.add_argument("--max-calls", type=int, default=DEFAULT_BUDGET)
    args = parser.parse_args(argv)
    try:
        if args.dry_run:
            dry_run(Client(RAW, key="", budget=args.max_calls, refresh=args.refresh))
            return 0
        client = Client(RAW, read_key(ROOT), budget=args.max_calls, refresh=args.refresh)
        try:
            run(client)
        finally:
            print(f"calls made this run: {client.calls}")
    except (FetchError, DataError) as error:
        print(f"fetch: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
