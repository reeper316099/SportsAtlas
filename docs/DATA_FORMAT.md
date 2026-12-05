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
- Play order has clock and score glitches (see below).
- Some plays have no `ppa`; some drives are `Uncategorized`.
- Advanced box scores are not downloaded: no planned screen uses them.

## Statistic definitions

Only games with status `final` count. Code: `internal/stats`.

| Statistic | Definition | Source |
|---|---|---|
| Record, points, streak | final scores; streak is the run of the latest result | scores |
| Third / fourth down | conversions out of attempts, summed | box score |
| Yards per play | total yards / (rushing attempts + pass attempts); sacks are rushing attempts | box score |
| Turnover margin | opponents' turnovers minus the team's | box score |
| Explosive play | run of 10+ yards or pass of 20+ yards, not a turnover; share of run and pass plays | plays |
| Points per drive | final score / the team's drives on offense (all of them). The score **includes defensive and special teams points**, and the app labels it so | scores, drives |
| Red zone TD % | of drives with a down played at the opponent's 20 or closer, those ending in a touchdown | plays, drives |
| Fourth-quarter points | the fourth entry of the quarter scores (overtime excluded) | scores |
| Longest plays | most yards on a run or pass without a turnover | plays |
| Biggest comeback | largest deficit at the end of a quarter in a game that was won | quarter scores |
| Win probability swing | change between neighbouring entries of CFBD's model, a **model estimate** | win probability |

A game missing a box score value is left out of that statistic only, and each ratio records how
many games counted. Penalties that cancel a play are shown as the data labels them.

The win probability feed does not say whether each value was measured before or after its play,
so a swing is described as happening "around" that play.

## Quirks seen in real data

Points worked out from each drive's before and after scores often do not add up to the final
(Utah's own total matched in 7 of 13 games in December 2026). Drive points are shown only for
games where both teams' totals match (`stats.DrivePointsReconcile`); otherwise they are "not
available".

Plays are ordered by drive number, then play number. In that order the clock or the score
sometimes moves backwards. The app does not reorder or repair them (`stats.OrderProblems`
counts them), and no statistic depends on the running score.
