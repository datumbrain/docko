#!/usr/bin/env bash
# Assembles the GitHub Pages site into out/site: the pages in site/ plus the
# logo, screenshot and fonts the repo already holds, with the download buttons
# pointed at a release's DMGs.
#
#   scripts/build-site.sh [tag]                 # default: the latest release (needs gh)
#   python3 -m http.server 5300 -d out/site     # preview

set -euo pipefail
cd "$(dirname "$0")/.."

REPO="datumbrain/docko"
TAG="${1:-}"
if [ -z "$TAG" ]; then
	TAG="$(gh release view -R "$REPO" --json tagName --jq .tagName 2>/dev/null || true)"
fi

if [ -n "$TAG" ]; then
	BASE="https://github.com/${REPO}/releases/download/${TAG}"
	ARM="${BASE}/docko-${TAG}-arm64.dmg"
	INTEL="${BASE}/docko-${TAG}-amd64.dmg"
	NOTES="https://github.com/${REPO}/releases/tag/${TAG}"
	VERSION="$TAG"
else
	ARM="https://github.com/${REPO}/releases"
	INTEL="$ARM"
	NOTES="$ARM"
	VERSION="no release yet"
fi

OUT=out/site
rm -rf "$OUT"
mkdir -p "$OUT/assets/fonts"
sed -e "s|__ARM_URL__|${ARM}|g" -e "s|__INTEL_URL__|${INTEL}|g" \
	-e "s|__NOTES_URL__|${NOTES}|g" -e "s|__VERSION__|${VERSION}|g" site/index.html > "$OUT/index.html"
cp site/style.css "$OUT/"
cp build/logo/docko-icon.svg "$OUT/assets/logo.svg"
cp build/appicon.png docs/images/screenshot.svg "$OUT/assets/"
F=frontend/src/assets/fonts
cp "$F"/space-grotesk-latin-700-normal.woff2 "$F"/WorkSans-*.woff2 "$F"/SpaceMono-Regular-latin.woff2 "$F"/OFL.txt "$OUT/assets/fonts/"
echo "wrote $OUT (${VERSION})"
