"""Fetch behaviour against a fake server: caching, budget, retries and key safety."""

from __future__ import annotations

import json
from pathlib import Path

import pytest

import fetch

KEY = "not-a-real-key-" + "x" * 20


class FakeServer:
    """Answers from a list of statuses, then 200, with made-up Example State data."""

    def __init__(self, *statuses: int) -> None:
        self.statuses = list(statuses)
        self.urls: list[str] = []

    def __call__(self, url: str, headers: dict[str, str]) -> tuple[int, bytes]:
        assert headers["Authorization"] == f"Bearer {KEY}"
        self.urls.append(url)
        status = self.statuses.pop(0) if self.statuses else 200
        game = {"id": 1, "week": 2, "seasonType": "regular", "completed": True}
        unplayed = game | {"id": 2, "completed": False}
        body = [game, unplayed] if "/games?" in url else [{"team": "Example State"}]
        return status, json.dumps(body).encode()


def client(
    folder: Path, server: FakeServer, budget: int = 80, refresh: bool = False
) -> fetch.Client:
    return fetch.Client(folder, KEY, budget, refresh, server, lambda _: None)


def test_second_run_costs_nothing(tmp_path: Path) -> None:
    server = FakeServer()
    first = client(tmp_path, server)
    fetch.run(first)
    assert first.calls == 9  # 7 season requests, then plays and win probability for one game
    second = client(tmp_path, server)
    fetch.run(second)
    assert second.calls == 0


def test_tampered_cache_is_downloaded_again(tmp_path: Path) -> None:
    server = FakeServer()
    fetch.run(client(tmp_path, server))
    (tmp_path / "roster.json").write_text("[]", encoding="utf-8")
    again = client(tmp_path, server)
    fetch.run(again)
    assert again.calls == 1


def test_budget_stops_the_run(tmp_path: Path) -> None:
    limited = client(tmp_path, FakeServer(), budget=3)
    with pytest.raises(fetch.FetchError, match="budget"):
        fetch.run(limited)
    assert limited.calls == 3


def test_busy_server_is_retried(tmp_path: Path) -> None:
    retried = client(tmp_path, FakeServer(429, 503))
    retried.get("roster", "/roster", {})
    assert retried.calls == 3


def test_rejected_key_is_not_retried_or_printed(tmp_path: Path) -> None:
    refused = client(tmp_path, FakeServer(401))
    with pytest.raises(fetch.FetchError) as caught:
        refused.get("roster", "/roster", {})
    assert refused.calls == 1
    assert KEY not in str(caught.value)
    assert not list(tmp_path.iterdir())


def test_key_never_reaches_disk(tmp_path: Path) -> None:
    fetch.run(client(tmp_path, FakeServer()))
    assert all(KEY.encode() not in f.read_bytes() for f in tmp_path.iterdir())


def test_key_is_only_sent_to_cfbd() -> None:
    with pytest.raises(fetch.FetchError):
        fetch.http_transport("https://example.invalid/games", {})


def test_dry_run_makes_no_calls(tmp_path: Path, capsys: pytest.CaptureFixture[str]) -> None:
    server = FakeServer()
    fetch.dry_run(client(tmp_path, server))
    assert server.urls == []
    assert "0 made" in capsys.readouterr().out
