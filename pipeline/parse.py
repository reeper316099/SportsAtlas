"""Turn raw CFBD-shaped rows into the app's own records. Only wanted fields are copied."""

from __future__ import annotations

from jsonutil import (
    DataError,
    Row,
    as_row,
    as_rows,
    flag,
    opt_number,
    opt_text,
    opt_whole,
    text,
    whole,
)
from vocab import POLLS, Unmapped, drive_outcome, play_kind


def clock_seconds(row: Row, key: str) -> int | None:
    """Convert a {minutes, seconds} clock to seconds; missing stays missing."""
    if row.get(key) is None:
        return None
    clock = as_row(row[key], key)
    minutes, seconds = opt_whole(clock, "minutes"), opt_whole(clock, "seconds")
    if minutes is None and seconds is None:
        return None
    return (minutes or 0) * 60 + (seconds or 0)


def play(row: Row, unmapped: Unmapped) -> Row:
    """Parse one play, storing the score as home/away instead of offense/defense."""
    offense_home = text(row, "offense") == text(row, "home")
    offense_score, defense_score = whole(row, "offenseScore"), whole(row, "defenseScore")
    label = text(row, "playType")
    kind = play_kind(label, unmapped)
    down = opt_whole(row, "down")
    return {
        "id": text(row, "id"),
        "driveId": text(row, "driveId"),
        "driveNumber": whole(row, "driveNumber"),
        "playNumber": whole(row, "playNumber"),
        "period": whole(row, "period"),
        "clockSeconds": clock_seconds(row, "clock"),
        "offense": text(row, "offense"),
        "defense": text(row, "defense"),
        "homeScore": offense_score if offense_home else defense_score,
        "awayScore": defense_score if offense_home else offense_score,
        # CFBD uses down 0 for kickoffs and quarter breaks: there is no down.
        "down": down or None,
        "distance": opt_whole(row, "distance") if down else None,
        "yardLine": opt_whole(row, "yardline"),  # measured from the home team's goal line
        "yardsToGoal": opt_whole(row, "yardsToGoal"),
        "yardsGained": opt_whole(row, "yardsGained"),
        "scoring": flag(row, "scoring"),
        "type": label,
        "category": kind.category,
        "turnover": kind.turnover,
        "touchdown": kind.touchdown,
        "text": opt_text(row, "playText"),
        "ppa": opt_number(row, "ppa"),
    }


def drive(row: Row, unmapped: Unmapped) -> Row:
    """Parse one drive and work out the points from the score before and after."""
    result = text(row, "driveResult")
    return {
        "id": text(row, "id"),
        "number": whole(row, "driveNumber"),
        "offense": text(row, "offense"),
        "defense": text(row, "defense"),
        "startPeriod": whole(row, "startPeriod"),
        "startClockSeconds": clock_seconds(row, "startTime"),
        "startYardsToGoal": opt_whole(row, "startYardsToGoal"),
        "endPeriod": whole(row, "endPeriod"),
        "endClockSeconds": clock_seconds(row, "endTime"),
        "endYardsToGoal": opt_whole(row, "endYardsToGoal"),
        "plays": opt_whole(row, "plays"),
        "yards": opt_whole(row, "yards"),
        "elapsedSeconds": clock_seconds(row, "elapsed"),
        "result": result,
        "outcome": drive_outcome(result, unmapped),
        "points": whole(row, "endOffenseScore") - whole(row, "startOffenseScore"),
        "opponentPoints": whole(row, "endDefenseScore") - whole(row, "startDefenseScore"),
    }


def side(row: Row, prefix: str) -> Row:
    """Parse the home or away half of a game."""
    quarters = row.get(f"{prefix}LineScores")
    if quarters is not None and (
        not isinstance(quarters, list) or not all(isinstance(q, int) for q in quarters)
    ):
        raise DataError(f"{prefix}LineScores: expected a list of whole numbers")
    return {
        "team": text(row, f"{prefix}Team"),
        "conference": opt_text(row, f"{prefix}Conference"),
        "points": opt_whole(row, f"{prefix}Points"),
        "lineScores": quarters,
    }


def game(row: Row) -> Row:
    """Parse the schedule entry for one game."""
    return {
        "id": whole(row, "id"),
        "week": whole(row, "week"),
        "seasonType": text(row, "seasonType"),
        "date": text(row, "startDate"),
        "neutralSite": flag(row, "neutralSite"),
        "conferenceGame": flag(row, "conferenceGame"),
        "venue": opt_text(row, "venue"),
        "home": side(row, "home"),
        "away": side(row, "away"),
    }


def team_stats(row: Row) -> Row:
    """Parse one game's team box score as {team: {category: value}}."""
    result: Row = {}
    for team_row in as_rows(row.get("teams"), "teams"):
        stats = as_rows(team_row.get("stats"), "stats")
        result[text(team_row, "team")] = {text(s, "category"): text(s, "stat") for s in stats}
    return result


def player_stats(row: Row) -> list[Row]:
    """Flatten one game's nested player box score into one row per number."""
    out: list[Row] = []
    for team_row in as_rows(row.get("teams"), "teams"):
        for category in as_rows(team_row.get("categories"), "categories"):
            for kind in as_rows(category.get("types"), "types"):
                for athlete in as_rows(kind.get("athletes"), "athletes"):
                    out.append(
                        {
                            "team": text(team_row, "team"),
                            "playerId": text(athlete, "id"),
                            "name": text(athlete, "name"),
                            "category": text(category, "name"),
                            "statType": text(kind, "name"),
                            "value": text(athlete, "stat"),
                        }
                    )
    return out


def win_probability(rows: list[Row]) -> list[Row]:
    """Keep only the play id and chance. The feed's betting spread is deliberately not read."""
    return [
        {"playId": text(r, "playId"), "home": opt_number(r, "homeWinProbability")}
        for r in rows
        if r.get("homeWinProbability") is not None
    ]


def roster_entry(row: Row) -> Row:
    """Parse a roster row. Hometown and body measurements are deliberately not read."""
    names = [opt_text(row, "firstName"), opt_text(row, "lastName")]
    return {
        "id": text(row, "id"),
        "name": " ".join(n for n in names if n),
        "jersey": opt_whole(row, "jersey"),
        "position": opt_text(row, "position"),
        "year": opt_whole(row, "year"),
    }


def season_stat(row: Row) -> Row:
    """Parse one season total for one player."""
    return {
        "name": text(row, "player"),
        "category": text(row, "category"),
        "statType": text(row, "statType"),
        "value": text(row, "stat"),
    }


def rankings(weeks: list[Row]) -> list[Row]:
    """Flatten the major polls into (season type, week, poll, school, rank) rows."""
    out: list[Row] = []
    for week in weeks:
        for poll in as_rows(week.get("polls"), "polls"):
            if text(poll, "poll") not in POLLS:
                continue
            for entry in as_rows(poll.get("ranks"), "ranks"):
                out.append(
                    {
                        "seasonType": text(week, "seasonType"),
                        "week": whole(week, "week"),
                        "poll": text(poll, "poll"),
                        "school": text(entry, "school"),
                        "rank": opt_whole(entry, "rank"),
                    }
                )
    return out
