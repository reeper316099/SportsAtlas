#!/usr/bin/env bash
# Builds the demo-only app for this operating system and packs it into dist/ for a release.
# It never uses the realdata build tag: public downloads must not contain real data.
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1:?usage: scripts/package.sh VERSION}
docs=(LICENSE THIRD-PARTY-LICENSES.md docs/LICENSING.md docs/INSTALL.md)
mkdir -p dist
stage=$(mktemp -d)
folder="SportsAtlas-$version"
mkdir "$stage/$folder"
cp "${docs[@]}" "$stage/$folder/"

case "$(uname -s)" in
Darwin)
  wails build -clean -trimpath -platform darwin/universal
  ditto --norsrc --noextattr build/bin/SportsAtlas.app "$stage/$folder/SportsAtlas.app"
  # Ad-hoc signature: it lets the app run on Apple silicon but does not identify a developer.
  codesign --force --deep --sign - "$stage/$folder/SportsAtlas.app"
  codesign --verify --deep --strict "$stage/$folder/SportsAtlas.app"
  ditto -c -k --norsrc --noextattr --keepParent "$stage/$folder" "dist/$folder-macos-universal.zip"
  ;;
Linux)
  wails build -clean -trimpath -platform linux/amd64 -tags webkit2_41
  cp build/bin/SportsAtlas "$stage/$folder/"
  tar -czf "dist/$folder-linux-amd64.tar.gz" -C "$stage" "$folder"
  ;;
MINGW* | MSYS*)
  # "-webview2 error": if Windows lacks WebView2, say so instead of downloading it.
  wails build -clean -trimpath -platform windows/amd64 -webview2 error
  cp build/bin/SportsAtlas.exe "$stage/$folder/"
  out="$PWD/dist/$folder-windows-amd64.zip"
  (cd "$stage" && 7z a -tzip "$out" "$folder")
  ;;
*)
  echo "unsupported system: $(uname -s)" >&2
  exit 1
  ;;
esac
rm -rf "$stage"
