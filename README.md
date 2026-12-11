<p align="center"><img src="build/logo/docko-icon.svg" width="112" alt="docko"></p>

# docko

A stupidly simple Docker manager for macOS. It lists your containers (grouped by
compose project), shows whether they run, their ports, CPU and memory, and lets you
start, stop, restart, remove, read and search logs, open a shell, and `docker run`
an image. Crashed containers float to the top. Images and volumes get a list and a
remove button, and one button clears build cache and untagged images. That is all.

Keyboard: Cmd+K search and actions (including copying `docker exec`, `logs` and
`inspect` commands with the name filled in), Cmd+N run a container, Cmd+F filter, Esc
closes panels.

<p align="center"><img src="docs/images/screenshot.svg" width="840" alt="docko showing a compose stack with three containers and one standalone container"></p>

## Install

    brew install --cask datumbrain/tap/docko

Or download the DMG for your Mac (Apple Silicon or Intel) from the
[latest release](https://github.com/datumbrain/docko/releases/latest) or the
[website](https://datumbrain.github.io/docko/), open it and drag docko to
Applications. Builds are signed and notarized.

docko drives the `docker` CLI, so it needs Docker Desktop, OrbStack, colima or
similar. It does not poll Docker: one `docker events` stream tells it when
something changes.

## Build

Needs Go, Node and the [Wails](https://wails.io) v2 CLI.

    make dev     # run with live reload
    make test    # go vet, go test, svelte-check
    make build   # build/bin/docko.app

The screenshot above is drawn, not captured: `scripts/make-screenshot-svg.py`
regenerates `docs/images/screenshot.svg` from the app's colours, icons and fonts,
and it follows your light or dark mode. The website (https://datumbrain.github.io/docko/)
is `site/`, built by `scripts/build-site.sh` and deployed by GitHub Actions whenever a
release is published.

## License

MIT, see [LICENSE](LICENSE). The bundled fonts are under the SIL Open Font
License; see `frontend/src/assets/fonts`.
