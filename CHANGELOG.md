# Changelog

## v0.1.0 (not released yet)

The first release: a desktop app with sports guides and a play-by-play explorer for one season.

### New
- **Atlas:** original beginner guides for football, basketball, baseball, soccer, ice hockey,
  volleyball and tennis, each checked against its official rulebook, with glossary, quiz,
  cheat sheet and original diagram. Cheat sheets save as a web page.
- **Game viewer:** scoreboard, animated stadium replay with a following camera, scrub bar and
  speed control; play filters and in-game search; drives and a drive chart; win probability
  chart (a model estimate); box score; key plays; a "New to football?" mode.
- **Schedule:** season record, venue, conference flag, AP poll and points totals.
- **Highlights:** season highlights with "How was this calculated?" drawers.
- **Players:** season leaders, search, unit groups, per-game trend and the plays that name each
  player. Player names in play descriptions and box scores link to profiles.
- **Compare:** two finished games side by side.
- Dark and light themes, keyboard shortcuts, an original app icon, window size memory.
- Downloads for macOS, Windows and Linux (demo data only) with checksums and install steps.
- Offline by design, with tests that fail if network code is added.

### Fixed
- The green full-screen button on macOS was greyed out.
- The Schedule's season totals tiles had picked up the Players styling.
- Game screens now have a heading for screen readers.
- The player search box was too narrow to show its hint.

### Under the hood
- A pipeline that downloads and validates one season; a made-up "Example State" demo season.
- Guards and secret scanning that stop real data and API keys reaching the repository.
- CI on Linux, macOS and Windows running the same checks as the local script.
