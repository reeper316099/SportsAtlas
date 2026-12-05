"""Typed, strict access to parsed JSON, so a changed API fails loudly instead of silently."""

from __future__ import annotations

import json
from pathlib import Path

Row = dict[str, object]


class DataError(Exception):
    """The input does not look the way the pipeline expects."""


def as_row(value: object, what: str) -> Row:
    """Require a JSON object."""
    if not isinstance(value, dict):
        raise DataError(f"{what}: expected an object, got {type(value).__name__}")
    return value


def as_rows(value: object, what: str) -> list[Row]:
    """Require a JSON list of objects."""
    if not isinstance(value, list):
        raise DataError(f"{what}: expected a list, got {type(value).__name__}")
    return [as_row(item, what) for item in value]


def text(row: Row, key: str) -> str:
    """Read a required string field."""
    value = row.get(key)
    if not isinstance(value, str):
        raise DataError(f"field {key!r}: expected text, got {type(value).__name__}")
    return value


def whole(row: Row, key: str) -> int:
    """Read a required whole number (JSON true/false does not count)."""
    value = row.get(key)
    if not isinstance(value, int) or isinstance(value, bool):
        raise DataError(f"field {key!r}: expected a whole number, got {type(value).__name__}")
    return value


def flag(row: Row, key: str) -> bool:
    """Read a required true/false field."""
    value = row.get(key)
    if not isinstance(value, bool):
        raise DataError(f"field {key!r}: expected true or false, got {type(value).__name__}")
    return value


def opt_text(row: Row, key: str) -> str | None:
    """Read a string that may be missing; missing stays missing."""
    return None if row.get(key) is None else text(row, key)


def opt_whole(row: Row, key: str) -> int | None:
    """Read a whole number that may be missing; missing stays missing."""
    return None if row.get(key) is None else whole(row, key)


def opt_number(row: Row, key: str) -> float | None:
    """Read a decimal that may be missing; missing stays missing."""
    value = row.get(key)
    if value is None:
        return None
    if not isinstance(value, int | float) or isinstance(value, bool):
        raise DataError(f"field {key!r}: expected a number, got {type(value).__name__}")
    return float(value)


def load(path: Path) -> object:
    """Read a JSON file."""
    try:
        parsed: object = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError) as error:
        raise DataError(f"cannot read {path.name}: {error}") from error
    return parsed
