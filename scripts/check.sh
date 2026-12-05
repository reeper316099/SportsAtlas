#!/usr/bin/env bash
# One command that runs every check; CI runs the same script so local and CI cannot drift.
set -euo pipefail
cd "$(dirname "$0")/.."

PY="${PY:-.venv/bin/python}"
# Name the Go folders explicitly: "./..." would also compile Go files inside node_modules.
PACKAGES=(. ./cmd/... ./content/... ./internal/...)
TAGS=""
if [ "$(uname -s)" = "Linux" ]; then TAGS="webkit2_41"; fi

echo "== frontend"
(cd frontend && npm ci && npm run build && npm run lint && npm test)

echo "== go"
unformatted="$(gofmt -l ./*.go cmd content internal)"
if [ -n "$unformatted" ]; then echo "gofmt needed: $unformatted"; exit 1; fi
go vet -tags "$TAGS" "${PACKAGES[@]}"
golangci-lint run --build-tags "$TAGS" "${PACKAGES[@]}"
go test -race -tags "$TAGS" "${PACKAGES[@]}"
govulncheck -tags "$TAGS" "${PACKAGES[@]}"

echo "== python"
"$PY" -m ruff check --config pipeline/pyproject.toml scripts pipeline
"$PY" -m ruff format --check --config pipeline/pyproject.toml scripts pipeline
"$PY" -m mypy --config-file pipeline/pyproject.toml scripts
"$PY" -m mypy --config-file pipeline/pyproject.toml pipeline
"$PY" -m pytest -q scripts/tests
"$PY" -m pytest -q -c pipeline/pyproject.toml pipeline/tests
"$PY" pipeline/validate.py internal/data/demo/season.json.gz

echo "== guards"
"$PY" scripts/guard.py --all
gitleaks git --redact --no-banner --config .gitleaks.toml
