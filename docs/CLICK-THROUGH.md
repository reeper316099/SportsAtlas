# Manual click-through checklist

Automated tests cannot open the real window or judge how things look. Run this on each of your
Windows, macOS and Linux machines with a release build. Write PASS or FAIL next to each line
and the date; fix every FAIL before a release.

Machine: ______  Build: ______  Date: ______

## Start and window
- [ ] The app opens within a few seconds and shows the Atlas.
- [ ] The window resizes, goes full screen and remembers its size after closing.
- [ ] Menu button collapses the sidebar; Theme switches dark and light; `?` shows shortcuts.

## Atlas and glossary
- [ ] Each of the seven guides opens; all six tabs show text and a diagram that fits the window.
- [ ] A glossary term inside guide text opens a pop-up with an "Open in the glossary" link.
- [ ] A quiz can be answered and graded; each question shows an explanation afterwards.
- [ ] "Save as a web page" on a Cheat sheet opens the system save window and the saved file opens
      in a browser.
- [ ] `/` jumps to glossary search; searching "snap" finds the football term.

## Team screens (demo build: the DEMO DATA banner is visible; real build: it is not)
- [ ] Schedule shows every game with a score, result word and venue.
- [ ] A game opens; play, pause, step with the arrow keys and drag the slider all work.
- [ ] Filters and "Search this game" narrow the play list and the count updates.
- [ ] "New to football?" mode shows explanations and their terms open pop-ups.
- [ ] Drives, Win probability, Box score and Key plays tabs show data or say "not available".
- [ ] Highlights opens a card, "How was this calculated?" and a play on the field.
- [ ] Players: leaders, search, a profile with a trend chart, and a play opens in its game.
- [ ] A player's name in a play description opens that player's page.
- [ ] Compare shows two games side by side.
- [ ] About shows the unofficial notice and the data credit.

## Looks
- [ ] Nothing is cut off at the smallest window size, in both themes.
- [ ] Text stays readable; the keyboard Tab key reaches every button and link.
