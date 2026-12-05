"""Controlled vocabularies: CFBD's free-form labels mapped to the app's few categories."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class PlayKind:
    """What a play type means: its category and whether it was a turnover or touchdown."""

    category: str  # run, pass, special, penalty, admin or other
    turnover: bool = False
    touchdown: bool = False


# Taken from CFBD's /plays/types list plus the labels seen in real play data (December 2026).
PLAY_TYPES: dict[str, PlayKind] = {
    "Rush": PlayKind("run"),
    "Rushing Touchdown": PlayKind("run", touchdown=True),
    "Pass": PlayKind("pass"),
    "Pass Completion": PlayKind("pass"),
    "Pass Reception": PlayKind("pass"),
    "Pass Incompletion": PlayKind("pass"),
    "Passing Touchdown": PlayKind("pass", touchdown=True),
    "Sack": PlayKind("pass"),
    "Pass Interception": PlayKind("pass", turnover=True),
    "Interception": PlayKind("pass", turnover=True),
    "Pass Interception Return": PlayKind("pass", turnover=True),
    "Interception Return Touchdown": PlayKind("pass", turnover=True, touchdown=True),
    "Fumble": PlayKind("other"),
    "Fumble Recovery (Own)": PlayKind("other"),
    "Fumble Recovery (Opponent)": PlayKind("other", turnover=True),
    "Fumble Return Touchdown": PlayKind("other", turnover=True, touchdown=True),
    "Kickoff": PlayKind("special"),
    "Kickoff Return (Offense)": PlayKind("special"),
    "Kickoff Return (Defense)": PlayKind("special"),
    "Kickoff Return Touchdown": PlayKind("special", touchdown=True),
    "Punt": PlayKind("special"),
    "Punt Return": PlayKind("special"),
    "Punt Return Touchdown": PlayKind("special", touchdown=True),
    "Blocked Punt": PlayKind("special"),
    "Blocked Punt Touchdown": PlayKind("special", touchdown=True),
    "Field Goal Good": PlayKind("special"),
    "Field Goal Missed": PlayKind("special"),
    "Blocked Field Goal": PlayKind("special"),
    "Blocked Field Goal Touchdown": PlayKind("special", touchdown=True),
    "Missed Field Goal Return": PlayKind("special"),
    "Missed Field Goal Return Touchdown": PlayKind("special", touchdown=True),
    "Extra Point Good": PlayKind("special"),
    "Extra Point Missed": PlayKind("special"),
    "Two Point Rush": PlayKind("run"),
    "Two Point Pass": PlayKind("pass"),
    "Safety": PlayKind("other"),
    "Penalty": PlayKind("penalty"),
    "Timeout": PlayKind("admin"),
    "End Period": PlayKind("admin"),
    "End of Half": PlayKind("admin"),
    "End of Game": PlayKind("admin"),
    "End of Regulation": PlayKind("admin"),
    "Start of Period": PlayKind("admin"),
}

DRIVE_RESULTS: dict[str, str] = {
    "TD": "touchdown",
    "FG": "field_goal",
    "MISSED FG": "missed_field_goal",
    "PUNT": "punt",
    "DOWNS": "downs",
    "INT": "interception",
    "INT TD": "interception",
    "FUMBLE": "fumble",
    "FUMBLE RETURN TD": "fumble",
    "END OF HALF": "end_half",
    "END OF GAME": "end_game",
    "Uncategorized": "other",
}

POLLS = ("AP Top 25", "Coaches Poll", "Playoff Committee Rankings")


class Unmapped:
    """Collects labels we do not recognise, so they are reported instead of guessed."""

    def __init__(self) -> None:
        self.seen: dict[str, int] = {}

    def add(self, kind: str, label: str) -> None:
        """Count one unrecognised label."""
        name = f"{kind}: {label}"
        self.seen[name] = self.seen.get(name, 0) + 1


def play_kind(label: str, unmapped: Unmapped) -> PlayKind:
    """Classify a play type; unknown ones become 'other' and are logged."""
    if label not in PLAY_TYPES:
        unmapped.add("play type", label)
    return PLAY_TYPES.get(label, PlayKind("other"))


def drive_outcome(label: str, unmapped: Unmapped) -> str:
    """Classify a drive result; unknown ones become 'other' and are logged."""
    if label not in DRIVE_RESULTS:
        unmapped.add("drive result", label)
    return DRIVE_RESULTS.get(label, "other")
