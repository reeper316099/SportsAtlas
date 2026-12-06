# SportsAtlas

A newcomer's guide to seven sports, plus a play-by-play explorer for one University of Utah
football season. A desktop app for Windows, macOS and Linux, built with Go and
[Wails](https://wails.io). It works fully offline.

Unofficial fan project. Not affiliated with or endorsed by the University of Utah, the NCAA,
any conference, or ESPN.

![The game viewer: scoreboard, animated stadium and play list](docs/screenshots/game.png)

*All screenshots use the made-up "Example State" demo season. No real data is in this repository.*

## What it does

- **Atlas:** original beginner guides for football (the deepest), basketball, baseball, soccer,
  ice hockey, volleyball and tennis. Each has how it works, the field, rules and fouls, how to
  watch, a quiz, a cheat sheet you can save as a web page, and a searchable glossary.
- **Game viewer:** every play of every game on an animated field, with filters, drives, win
  probability (a model estimate), a box score and key plays. A "New to football?" mode explains
  each play in plain words.
- **Highlights, players, compare:** season highlights with "how was this calculated?", players
  with leaders, trends and the plays that name them (names in play text link to profiles), and a
  side-by-side comparison of two games.

| Schedule | Players |
|---|---|
| ![Schedule](docs/screenshots/schedule.png) | ![Players](docs/screenshots/players.png) |

## Download

Downloads are **demo-data only** and unsigned. Links will appear on the Releases page once a
release is published: `RELEASE LINK PLACEHOLDER`. How to install, check the checksum and get past
the macOS and Windows warnings: [docs/INSTALL.md](docs/INSTALL.md).

## Real data: bring your own key

The real Utah season is not in this repository and is not in public downloads. The data comes
from [CollegeFootballData.com](https://collegefootballdata.com) under its terms, which do not
allow publishing the data as a standalone dataset. To see it in the app you build it yourself,
privately, with your own free key:

1. Put `CFBD_API_KEY=your-key` in a file named `.env` in the project folder (git ignores it).
2. Run `pipeline/fetch.py`, then `pipeline/build.py`, then `wails build -tags realdata`.

The exact commands and the refresh steps are in [docs/RELEASING.md](docs/RELEASING.md). Do not
share the resulting app publicly until CFBD has given permission. See
[DATA-SOURCES.md](DATA-SOURCES.md) and [docs/LICENSING.md](docs/LICENSING.md).

Data provided by CollegeFootballData.com.

## Develop

Needs Go, Node.js, Python 3.11+, the Wails CLI (v2.17.1), golangci-lint, govulncheck and
gitleaks.

```bash
python3 -m venv .venv && .venv/bin/pip install -r pipeline/requirements.txt
```

```bash
git config core.hooksPath .githooks
```

```bash
scripts/check.sh
```

```bash
wails build
```

On Ubuntu 24.04 add `-tags webkit2_41` to `wails build`. How the pieces fit together:
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). Writing or checking a guide:
[docs/CONTENT-GUIDE.md](docs/CONTENT-GUIDE.md). Data fields and every statistic's definition:
[docs/DATA_FORMAT.md](docs/DATA_FORMAT.md). Manual test list: [docs/CLICK-THROUGH.md](docs/CLICK-THROUGH.md).

## Licensing

Code is MIT. The original guide text in `content/` is CC BY 4.0. Third-party packages are listed in
[THIRD-PARTY-LICENSES.md](THIRD-PARTY-LICENSES.md). Team names appear only as facts; the project
uses no logos, wordmarks, fonts or imagery from any team, league or broadcaster.

## Limitations

Honest list of what is not done or not verified:

- Scope is one team and one season (2026) on purpose. No live data, no other teams, no betting.
- Guides cover one rule set each (for example NCAA college rules) and were checked against the
  official rulebook by section, not line by line. They have not had an outside review.
- Statistics use the definitions in `docs/DATA_FORMAT.md`. Play totals often differ from the
  official box score; both are shown. Win probability is a provider model estimate.
- Player links in play text match jersey number and name, so some plays are missed.
- Builds are unsigned. The Windows and Linux downloads have been built by CI but not launched
  by the author.
- Not done: real list virtualization (the play list uses lazy drawing), a bundled fallback
  font, remembering window position.
- The packaged app has no automatic update.

## What I learned

TODO (yours to write): a few honest sentences about what you learned building this.
