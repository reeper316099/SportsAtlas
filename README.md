# SportsAtlas

A newcomer's guide to sports, plus a play-by-play explorer for one University of Utah football
season. Desktop app built with Go and Wails.

**Status:** in development. Sports guides and a play-by-play viewer work; no release is published yet.
See [docs/INSTALL.md](docs/INSTALL.md) for how downloads are installed.

Unofficial fan project. Not affiliated with or endorsed by the University of Utah, the NCAA,
any conference, or ESPN.

## Develop

Needs Go, Node.js, Python 3.11+, the Wails CLI (v2.17.1), golangci-lint, govulncheck and gitleaks.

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

On Ubuntu 24.04 add `-tags webkit2_41` to `wails build`.

## Data and licensing

The repository contains no real game data. See [DATA-SOURCES.md](DATA-SOURCES.md) and
[docs/LICENSING.md](docs/LICENSING.md).

## CI notes

The workflow uses only official `actions/*` steps. On Gitea Actions (act_runner), Linux should
port as is; the macOS and Windows jobs need self-hosted runners.
