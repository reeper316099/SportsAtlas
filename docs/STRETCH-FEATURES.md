# Stretch features, ranked

Ranked by value for the effort. Nothing here adds other teams or other seasons.

| # | Feature | Impact | Effort | Notes |
|---|---|---|---|---|
| 1 | Signed and notarized builds | High | Medium | Removes the macOS and Windows warnings. Needs paid developer accounts (Apple, and a Windows signing certificate); auto-update needs signing first. |
| 2 | Printable game summaries | Medium | Low | Same approach as the cheat sheet export: a standalone page the user can print to PDF. Reuses `internal/export` and the existing game views. |
| 3 | Bowl game and schedule refresh polish | Medium | Low | A one-command script for the refresh steps in `docs/RELEASING.md`, plus a visible "last refreshed" prompt. Pure scripting. |
| 4 | A small command-line tool sharing `internal/` | Medium | Low | For example `sportsatlas stats` to print season statistics. Useful for checking numbers and for the interview; no new data. |
| 5 | More sports guides (rugby, golf, cricket) | Low to medium | Medium each | Each guide needs its own rulebook, sources and review. Do this only after you have reviewed the current seven. |

Auto-update is deliberately not first: it needs signing, a place to host updates and extra
security care, and the app currently makes no network requests at all.
