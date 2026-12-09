# Vendored fonts

docko runs offline, so its three typefaces are committed here rather than
loaded from a CDN. Vite fingerprints them into `frontend/dist` and `main.go`
embeds that, so nothing is fetched at runtime. The website and the README
screenshot (`scripts/make-screenshot-svg.py`) use the same files.

- **Space Grotesk** (headings): `space-grotesk-latin-{500,700}-normal.woff2`,
  latin subset, from the `@fontsource/space-grotesk` package. By Florian Karsten.
- **Work Sans** (text): `WorkSans-{Regular,Medium,SemiBold}-latin.woff2`,
  latin subset, from the `@fontsource/work-sans` package. By Wei Huang.
- **Space Mono** (ports, sizes, ids): `SpaceMono-{Regular,Bold}-latin.woff2`,
  latin subset of the Google Fonts release. By Colophon Foundry.

All three are under the SIL Open Font License 1.1; see `OFL.txt`.
