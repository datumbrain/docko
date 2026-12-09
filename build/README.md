# Build directory

docko is macOS only for now.

- `appicon.png` - the app icon (rendered from `logo/docko-icon.svg`). `wails build` turns it into the `.icns`.
- `logo/` - logo sources: `docko-mark.svg` (the mark) and `docko-icon.svg` (the app icon).
- `darwin/Info.plist` - the plist for production builds (`wails build`).
- `darwin/Info.dev.plist` - the plist for development builds (`wails dev`).

`bin/` holds build output and is not committed.
