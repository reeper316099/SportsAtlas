# Interview talking points

First-person notes. Change anything that is not true for you, and be ready to show the code
behind each point. Where I say a number, it comes from a test or a measurement in this repo.

## 1. What it is, in one breath
"SportsAtlas is an offline desktop app. It teaches seven sports to beginners and lets you step
through every play of one Utah football season on an animated field. I built it in Go with a
TypeScript front end, and it ships as one file per operating system."

## 2. Why Go and Wails
"I wanted one small, offline program for Windows, macOS and Linux that is not a bundled
browser. Wails gives me a native window with the system's web view, and Go does the data work.
Compared with Electron the download is much smaller, and the Go side is easy to test. The
tradeoff is that I depend on each operating system's web view, so I test on all three in CI."

## 3. The data licensing design
"The data source's terms allow private use but not publishing the data as a dataset. So the
repository has only made-up data. The real season is built on my own machine with my own key
and compiled into the app by a build tag, `realdata`. Public downloads use the demo data. A
guard script and a secret scanner run before every commit and in CI to enforce that."
Be ready to say: I asked the provider for permission and have not heard back, so I do not
publish a real-data installer.

## 4. The pipeline
"A Python script downloads one team's season within a call budget, caches the raw responses,
maps them into my own format and validates the result. `null` always means not available;
nothing is guessed. Go validates the same file again when the app starts, and rejects unknown
fields so the pipeline and the app cannot silently drift."

## 5. How I checked correctness
"Statistics have hand-checked fixtures and property tests, for example that percentages stay
between 0 and 100. I also compare totals built from the plays with the official box score. They
often disagree, so the app shows the official number and says so instead of hiding it. Utah's own
final score matched the sum of drive points in only 7 of 13 games, so drive points are shown only
when both teams' totals reconcile." Do not claim more than this; the five-number spot check
against official box scores is still on my own to-do list.

## 6. The replay viewer
"Each play has a start spot, yards gained and a result, which I turn into a ball path on a
canvas drawn like a stadium. It is an illustration: the ball's flight is not tracked data, and the
screen says so. With the largest demo game (161 plays) it opened in about 30 ms and a step took
about 5 ms in my measurement."

## 7. The plain-language explanations
"Each sentence comes from a template that only uses fields on that play, and a test covers every
play type, including missing fields. If the data does not say something, the text does not
either. Football terms in the sentences open glossary pop-ups."

## 8. Security
"The page has a strict content security policy. The front end builds the page with text-only
helpers, never HTML strings, and a test fails if `innerHTML`, `fetch` or a web address appears in the
source. Go answers are checked with zod schemas. Text from the front end never picks a file path.
The API key is read from the environment by the pipeline only. There is a test that no Go
package of mine imports a network package."

## 9. Tradeoffs I chose
- No UI framework: less to learn and ship, more hand-written DOM code.
- Hand-drawn SVG charts and a canvas replay instead of libraries.
- One team, one season, on purpose, to keep the data and the licensing simple.
- Unsigned builds: free, but users see warnings.
- Name matching for player links uses jersey number and name; I would rather miss a link than
  link the wrong person.

## 10. Limitations I would state first
"Guides were checked by section against official rulebooks and have not had an outside review.
The Windows and Linux builds are built by CI but I have not launched them myself. The play list
is lazy-drawn, not truly virtualized. Win probability is the provider's model, and I label it as
an estimate."

## Questions to practise
- Why not store data in a database? (One read-only file loaded at start; nothing to query live.)
- What happens if the data file is corrupt? (Go refuses to start with a clear error.)
- How do you know the explanations are true? (They can only use fields on the play; tests.)
- What would you do next? (See `docs/STRETCH-FEATURES.md`.)
