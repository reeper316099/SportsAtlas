# Releasing and refreshing

## Public releases are demo-only

Until CollegeFootballData.com says in writing that real data may be built into a downloadable
installer, **public downloads contain only the made-up Example State season**. The release
workflow never uses an API key and never builds with `-tags realdata`. See `DATA-SOURCES.md`.

## Making a release

1. On your machine: `git checkout main && git pull`, then `scripts/check.sh` must pass.
2. Choose a version, for example `v0.1.0`. Move the notes in `CHANGELOG.md` under that version
   and commit them through a pull request.
3. Tag the merged commit and push the tag:
   ```bash
   git tag v0.1.0
   ```
   ```bash
   git push origin v0.1.0
   ```
4. GitHub Actions (the "release" workflow, Actions tab) builds macOS, Windows and Linux
   downloads, writes `SHA256SUMS` and saves a **draft** release. The tag must be on `main`.
5. Open the repository's Releases page, open the draft, download one file and check it against
   `SHA256SUMS`, then press Publish. The release text is `docs/INSTALL.md` (unsigned-app steps).
6. Put the download links in the README.

The workflow can be tested without a tag: a pull request that changes it runs the builds and
uploads them as workflow artifacts only.

## Your own real-data build (private)

You need your own CFBD key. It goes only in `.env` (git ignores it) as `CFBD_API_KEY=...`.

```bash
.venv/bin/python pipeline/fetch.py --dry-run
```
```bash
.venv/bin/python pipeline/fetch.py
```
```bash
.venv/bin/python pipeline/build.py
```
```bash
wails build -tags realdata
```

`--dry-run` lists the calls without making them. The fetch has a call budget (80 by default,
`--max-calls`) and caches responses in `pipeline/cache/`, which git ignores. Do not share the
resulting app or `season.json.gz` publicly until CFBD has given permission.

## Refreshing after a bowl game or a schedule change

1. Run `pipeline/fetch.py --refresh` (downloads again, ignoring the cache), then
   `pipeline/build.py`, then `wails build -tags realdata`.
2. If a game was cancelled, add its id to `pipeline/overrides.json` (`cancelledGameIds`),
   because CFBD has no cancelled flag.
3. Open the Schedule and a new game, and compare a few numbers with the official box score.

The season year is the constant `YEAR` in `pipeline/fetch.py`. Changing the team or adding
seasons is out of scope without the owner's written OK.

## Using a CI secret later (only with CFBD's written permission)

If CFBD allows it: GitHub repository, Settings, Secrets and variables, Actions, New repository
secret named `CFBD_API_KEY`; then a separate private workflow can run the pipeline. Today no
workflow reads that secret, and none should be added to the public release workflow.
