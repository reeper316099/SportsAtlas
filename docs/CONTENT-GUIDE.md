# Writing guide content

Each sport is two files plus a diagram:

- `content/sports/<id>.json` — the guide (fields are defined in `internal/guide/schema.go`).
- `content/glossary/<id>.json` — a list of terms: `id`, `term`, `definition`, `example`, `aliases`.
- `content/diagrams/<diagramId>.svg` — an original drawing with a `<title>` and `<desc>`.

## Rules

1. Write in your own words. Never copy from rulebooks, Wikipedia, ESPN or league sites.
2. Check every rule against the official rulebook, then cite it in `refs` (source id and rule number).
3. Add the source URL and access date to `content/SOURCES.md`.
4. Say which level the guide covers in `levelCovered`.
5. Plain language, high-school reading level. Define a term the first time.
6. Link terms with `[[term-id]]` or `[[term-id|other words]]`.
7. Each quiz question has one correct answer and an explanation.

## Checking

```bash
go test ./internal/guide
```

This fails on broken glossary links, missing citations, bad quiz answers, missing diagrams,
sources not listed in `SOURCES.md`, and play-explanation terms missing from the football glossary.
