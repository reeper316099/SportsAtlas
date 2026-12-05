# Data format (schema version 1)

The pipeline writes one gzip-compressed JSON file. The demo copy is
`internal/data/demo/season.json.gz`; a real one stays in `internal/data/real/` on your machine.
`null` always means "not available". Nothing is estimated or filled in.

## Top level

`schemaVersion`, `demo`, `team`, `season`, `refreshedAt` (date of the newest download),
`games`, `roster`, `playerSeasonStats`, `rankings` (AP, Coaches and Playoff Committee polls).

## Game

`id`, `week`, `seasonType`, `date` (UTC), `neutralSite`, `conferenceGame`, `venue`,
`home` and `away` (`team`, `conference`, `points`, `lineScores`), `status`, `plays`, `drives`,
`teamStats` (the official box score, values as text), `playerStats`, `winProbability`.

`status`: `final`, `scheduled`, `in_progress` (not complete but has plays) or `cancelled`.
CFBD has no cancelled field, so cancelled games are listed by id in `pipeline/overrides.json`.

`lineScores` has one entry per period; more than four means overtime.

## Play

| Field | Meaning |
|---|---|
| `homeScore`, `awayScore` | score after the play |
| `down`, `distance` | `null` for kickoffs and breaks (CFBD sends down 0) |
| `yardLine` | yards from the **home** team's goal line |
| `yardsToGoal` | yards from the opponent's goal line, from the offense's view |
| `clockSeconds` | seconds left in the period |
| `type` | CFBD's own label |
| `category` | `run`, `pass`, `special`, `penalty`, `admin` or `other` (`pipeline/vocab.py`) |
| `turnover`, `touchdown` | derived from `type` only |
| `ppa` | CFBD's predicted points added; often `null` |

Sacks are in the `pass` category because the team called a pass. Official college box scores
count sack yards as **rushing** yards, so category totals are not the same as box score totals.

## Drive

`points` and `opponentPoints` come from the score before and after the drive. `result` is CFBD's
label; `outcome` is the mapped value. `yards` is as reported and need not equal the play sum.

## Win probability

A list of `{playId, home}` where `home` is CFBD's model estimate from 0 to 1.

## Deliberately dropped

Betting spread, hometowns and coordinates, height and weight, ratings and highlight links.

## Known gaps

- Summed play yards often differ from the official box score. The box score is shown as official.
- Some plays have no `ppa`; some drives are `Uncategorized`.
- Advanced box scores are not downloaded: no planned screen uses them.

Explosive-play and other statistic definitions are added with the statistics code (Phase 4).
