# Design notes

- Purpose: show less than Docker Desktop. One window, three tabs, a status bar.
- Data comes from `docker ... --format '{{json .}}'`.
- No polling of the engine for changes. `watcher.go` keeps one `docker events`
  stream open (containers, images, volumes; health-check `exec_*` noise dropped),
  debounces bursts by 250 ms and emits `docko:changed` with the kinds that changed;
  the frontend refetches only those lists. When the stream ends (engine stopped)
  it emits `docko:status` and re-checks every 3 s until the engine is back.
- Still sampled: CPU/memory (`docker stats --no-stream`) every 5 s, and the list
  every 30 s so docker's relative "Up 3 minutes" text stays current. Both only
  while the window is visible and something is running.
- Cmd+K palette: start/stop/restart/logs per container, start/stop per stack,
  open a shell, copy a ready-made docker command, open published ports, run a local image, switch tabs. Remove is deliberately
  not in it.
- The app finds `docker` on PATH or in the usual install dirs (Finder-launched apps
  get a bare PATH), and adds those dirs to the child PATH for credential helpers.
- Arguments that start with `-` are refused so an id or image can never become a flag.
- Remove is a two-click button (arm, then confirm), no modal.
- Logo: three stacked containers; the top one carries the accent (Catppuccin peach, #fe640b).
- Theme: Catppuccin Latte (light) and Frappé (dark), following the system setting.
- Shell: writes a self-deleting `.command` file and `open`s it. No AppleScript, so
no automation permission prompt, and the user's own terminal app is respected.
- Clean up (Images tab): `docker image prune` plus `docker builder prune`, never
`-a`, never volumes.
- Failed means restarting, dead, or a non-zero exit other than 130/137/143 (what a
plain stop leaves behind). Failed containers float to the top, in red.
