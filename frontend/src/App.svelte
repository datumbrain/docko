<script lang="ts">
  import { onMount } from 'svelte'
  import { Search, Plus, X, Play, Square, RotateCw, ScrollText, ArrowUpRight, Boxes, HardDrive, Layers, ListFilter, Box, SquareTerminal, Copy } from '@lucide/svelte'
  import Logo from './lib/Logo.svelte'
  import Containers from './lib/Containers.svelte'
  import Simple from './lib/Simple.svelte'
  import RemoveButton from './lib/RemoveButton.svelte'
  import LogsPanel from './lib/LogsPanel.svelte'
  import RunDialog from './lib/RunDialog.svelte'
  import Palette, { type Action } from './lib/Palette.svelte'
  import { EventsOn } from '../wailsjs/runtime/runtime'
  import { api, errText, openURL, copyText, type Container, type Image, type Reclaimable, type Volume, type Status, type Stat, type Disk, usage } from './lib/api'

  type Tab = 'containers' | 'images' | 'volumes'

  let tab = $state<Tab>('containers')
  let query = $state('')
  let status = $state<Status | null>(null)

  let containers = $state<Container[]>([])
  let images = $state<Image[]>([])
  let reclaim = $state<Reclaimable | null>(null)
  let cleaning = $state(false)
  let volumes = $state<Volume[]>([])
  let sizes = $state<Record<string, string>>({})
  let stats = $state<Record<string, Stat>>({})
  let loaded = $state({ containers: false, images: false, volumes: false })
  let busy = $state<Record<string, string>>({})
  let disk = $state<Disk | null>(null)
  let version = $state('')

  let logsFor = $state<Container | null>(null)
  let runOpen = $state(false)
  let runImage = $state('')
  let paletteOpen = $state(false)
  let update = $state<{ version: string; url: string } | null>(null)
const SKIP = 'docko:skip-update'
function dismissUpdate() {
  if (update) localStorage.setItem(SKIP, update.version)
  update = null
}

let toast = $state<{ text: string; bad: boolean } | null>(null)
  let toastTimer: ReturnType<typeof setTimeout>

  function say(text: string, bad = false) {
    clearTimeout(toastTimer)
    toast = { text, bad }
    toastTimer = setTimeout(() => (toast = null), bad ? 7000 : 2500)
  }

  async function refreshContainers() {
    if (!status?.ok) return
    try {
      containers = (await api.Containers()) ?? []
      loaded.containers = true
      // Keep the logs panel pointed at the fresh copy of its container.
      if (logsFor) logsFor = containers.find((c) => c.id === logsFor!.id) ?? { ...logsFor, state: 'removed' } as Container
    } catch (e) {
      say(errText(e), true)
    }
  }

  async function refreshStats() {
    if (!status?.ok || !containers.some((c) => c.state === 'running')) return
    try {
      stats = (await api.Stats()) ?? {}
    } catch {
      // stats are a nicety; the list still works without them
    }
  }

  // One `system df` at a time; it can be slow.
  let measuring = false
  async function refreshDisk() {
    if (!status?.ok || measuring) return
    measuring = true
    try {
      disk = await api.DiskUsage()
    } catch {
      disk = null // a nicety, like stats
    } finally {
      measuring = false
    }
  }

  async function refreshImages() {
    if (!status?.ok) return
    try {
      images = (await api.Images()) ?? []
      loaded.images = true
    } catch (e) {
      say(errText(e), true)
    }
  }

  async function refreshReclaim() {
    if (!status?.ok) return
    try {
      reclaim = await api.Reclaimable()
    } catch {
      reclaim = null // a nicety, like stats
    }
  }

  async function cleanUp() {
    cleaning = true
    try {
      await api.CleanUp()
      say('Cleaned up')
    } catch (e) {
      say(errText(e), true)
    } finally {
      await refreshReclaim()
      cleaning = false
      refreshImages()
      refreshDisk()
    }
  }

  async function openShell(c: Container) {
    try {
      await api.OpenShell(c.id)
    } catch (e) {
      say(errText(e), true)
    }
  }

  async function copyCmd(cmd: string) {
    if (await copyText(cmd)) say(`Copied ${cmd}`)
    else say('Could not copy to the clipboard', true)
  }

  async function refreshVolumes() {
    if (!status?.ok) return
    try {
      volumes = (await api.Volumes()) ?? []
      loaded.volumes = true
    } catch (e) {
      say(errText(e), true)
    }
  }

  // Sizes can take docker a while, so they fill in after the list, and one
  // request at a time.
  let sizing = false
  async function refreshSizes() {
    if (!status?.ok || sizing) return
    sizing = true
    try {
      sizes = (await api.VolumeSizes()) ?? {}
    } catch {
      // a nicety, like stats
    } finally {
      sizing = false
    }
  }

  // The Go side keeps one `docker events` stream open and tells us when the
  // engine comes or goes and what kind of thing changed; nothing here polls
  // for that. Only live CPU/memory needs sampling, and only while visible.
  const visible = () => document.visibilityState === 'visible'

  onMount(() => {
    api.Status().then((s) => {
      status = s
      refreshDisk()
    })
    api.Version().then((v) => (version = v))
    api.CheckUpdate().then((r) => {
      if (r && localStorage.getItem(SKIP) !== r.version) update = r
    }).catch(() => {})
    const offStatus = EventsOn('docko:status', (s: Status) => {
      status = s
      if (s.ok) {
        refreshContainers()
        refreshDisk()
      }
    })
    const offChanged = EventsOn('docko:changed', (kinds: string[]) => {
      refreshDisk()
      if (kinds.includes('container')) refreshContainers().then(refreshStats)
      if (kinds.includes('image') && loaded.images) refreshImages()
      if (kinds.includes('image') && tab === 'images' && !cleaning) refreshReclaim()
      // which containers use a volume changes with the containers
      if (loaded.volumes && (kinds.includes('volume') || (kinds.includes('container') && tab === 'volumes'))) refreshVolumes()
      if (kinds.includes('volume') && tab === 'volumes') refreshSizes()
    })
    // "Up 3 minutes" is relative text from docker; refresh it now and then.
    const clock = setInterval(() => {
      if (!visible()) return
      refreshContainers()
      refreshDisk() // build cache grows without an event
    }, 30000)
    const sample = setInterval(() => visible() && refreshStats(), 5000)
    const onVisible = () => visible() && refreshContainers().then(refreshStats)
    document.addEventListener('visibilitychange', onVisible)
    return () => {
      offStatus()
      offChanged()
      clearInterval(clock)
      clearInterval(sample)
      document.removeEventListener('visibilitychange', onVisible)
    }
  })

  $effect(() => {
    if (!status?.ok) return
    if (tab === 'images') {
      refreshImages()
      refreshReclaim()
    }
    if (tab === 'volumes') {
      refreshVolumes()
      refreshSizes()
    }
    if (tab === 'containers') refreshContainers()
  })

  const verbs: Record<string, string> = { start: 'Starting', stop: 'Stopping', restart: 'Restarting', remove: 'Removing' }
  const done: Record<string, string> = { start: 'Started', stop: 'Stopped', restart: 'Restarted', remove: 'Removed' }

  async function act(verb: string, ids: string[]) {
    for (const id of ids) busy[id] = verbs[verb]
    try {
      await api.Act(verb, ids)
      const one = containers.find((c) => c.id === ids[0])?.name
      say(`${done[verb]} ${ids.length === 1 ? one : `${ids.length} containers`}`)
      if (verb === 'remove' && logsFor && ids.includes(logsFor.id)) logsFor = null
    } catch (e) {
      say(errText(e), true)
    } finally {
      for (const id of ids) delete busy[id]
      await refreshContainers()
      refreshStats()
    }
  }

  async function removeImage(i: Image) {
    busy[i.id] = 'Removing'
    try {
      await api.RemoveImage(i.repo && i.repo !== '<none>' ? `${i.repo}:${i.tag}` : i.id)
      say(`Removed ${i.repo}:${i.tag}`)
    } catch (e) {
      say(errText(e), true)
    } finally {
      delete busy[i.id]
      refreshImages()
    }
  }

  async function removeVolume(v: Volume) {
    busy[v.name] = 'Removing'
    try {
      await api.RemoveVolume(v.name)
      say(`Removed ${v.name}`)
    } catch (e) {
      say(errText(e), true)
    } finally {
      delete busy[v.name]
      refreshVolumes()
    }
  }

  function openRun(image = '') {
    runImage = image
    runOpen = true
  }

  async function ran(label: string) {
    runOpen = false
    tab = 'containers'
    say(`Started ${label}`)
    await refreshContainers()
  }

  const q = $derived(query.trim().toLowerCase())
  const has = (...s: string[]) => !q || s.some((x) => x?.toLowerCase().includes(q))
  let shownContainers = $derived(containers.filter((c) => has(c.name, c.image, c.project, c.service)))
  let shownImages = $derived(images.filter((i) => has(i.repo, i.tag, i.id)))
  let shownVolumes = $derived(volumes.filter((v) => has(v.name, ...(v.usedBy ?? []).map((u) => u.name))))

  let live = $derived(containers.filter((c) => c.state === 'running'))
  let total = $derived(usage(live.filter((c) => stats[c.id]).map((c) => stats[c.id])))
  let sampled = $derived(live.some((c) => stats[c.id]))
  const gib = (bytes: number) => `${(bytes / 1024 ** 3).toFixed(1)} GiB`

  const counts = $derived({ containers: containers.length, images: images.length, volumes: volumes.length })
  const tabs: { id: Tab; label: string }[] = [
    { id: 'containers', label: 'Containers' },
    { id: 'images', label: 'Images' },
    { id: 'volumes', label: 'Volumes' },
  ]

  function openPalette() {
    if (!status?.ok) return
    if (!loaded.images) refreshImages()
    paletteOpen = true
  }

  // Everything Cmd+K can do. Removing is left out on purpose: it stays behind
  // the two-click button in the list.
  let actions = $derived.by((): Action[] => {
    const out: Action[] = [
      { id: 'run', label: 'Run a container', hint: '⌘N', icon: Plus, run: () => openRun() },
      { id: 'go:containers', label: 'Go to Containers', icon: Box, run: () => (tab = 'containers') },
      { id: 'go:images', label: 'Go to Images', icon: Layers, run: () => (tab = 'images') },
      { id: 'go:volumes', label: 'Go to Volumes', icon: HardDrive, run: () => (tab = 'volumes') },
      { id: 'filter', label: 'Filter the list', hint: '⌘F', icon: ListFilter, run: () => setTimeout(() => document.getElementById('search')?.focus()) },
    ]
    const stacks = new Map<string, Container[]>()
    for (const c of containers) if (c.project) stacks.set(c.project, [...(stacks.get(c.project) ?? []), c])
    for (const [name, items] of stacks) {
      const down = items.filter((c) => c.state !== 'running').map((c) => c.id)
      const up = items.filter((c) => c.state === 'running').map((c) => c.id)
      if (down.length) out.push({ id: `stack:start:${name}`, label: `Start stack ${name}`, hint: `${down.length} stopped`, icon: Boxes, run: () => act('start', down) })
      if (up.length) out.push({ id: `stack:stop:${name}`, label: `Stop stack ${name}`, hint: `${up.length} running`, icon: Boxes, run: () => act('stop', up) })
    }
    for (const c of containers) {
      const on = c.state === 'running'
      const hint = c.project ? `${c.project} · ${c.image}` : c.image
      const n = c.name
      out.push(
        on
          ? { id: `stop:${c.id}`, label: `Stop ${n}`, hint, icon: Square, run: () => act('stop', [c.id]) }
          : { id: `start:${c.id}`, label: `Start ${n}`, hint, icon: Play, run: () => act('start', [c.id]) },
        { id: `restart:${c.id}`, label: `Restart ${n}`, hint, icon: RotateCw, run: () => act('restart', [c.id]) },
        { id: `logs:${c.id}`, label: `Logs of ${n}`, hint, icon: ScrollText, run: () => { tab = 'containers'; logsFor = c } },
      )
      if (on) out.push({ id: `shell:${c.id}`, label: `Open a shell in ${n}`, hint, icon: SquareTerminal, run: () => openShell(c) })
      if (on) for (const p of c.ports ?? []) {
        if (p.proto === 'tcp') out.push({ id: `open:${c.id}:${p.host}`, label: `Open ${n} on localhost:${p.host}`, hint, icon: ArrowUpRight, run: () => openURL(`http://localhost:${p.host}`) })
      }
    }
    // The cheatsheet: the command with the real name filled in, ready to paste.
    for (const c of containers) {
      const cmds = [`docker logs -f ${c.name}`, `docker inspect ${c.name}`]
      if (c.state === 'running') cmds.unshift(`docker exec -it ${c.name} sh`)
      for (const cmd of cmds) out.push({ id: `copy:${cmd}`, label: `Copy ${cmd}`, icon: Copy, run: () => copyCmd(cmd) })
    }
    for (const i of images) {
      if (i.repo === '<none>') continue
      const ref = `${i.repo}:${i.tag}`
      out.push({ id: `runimg:${i.id}:${ref}`, label: `Run ${ref}`, hint: i.size, icon: Play, run: () => openRun(ref) })
    }
    return out
  })

  function keys(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
      e.preventDefault()
      if (paletteOpen) paletteOpen = false
      else openPalette()
      return
    }
    if ((e.metaKey || e.ctrlKey) && e.key === 'f') {
      e.preventDefault()
      // with the logs open, find in the logs
      document.getElementById(logsFor ? 'logsearch' : 'search')?.focus()
    }
    if ((e.metaKey || e.ctrlKey) && e.key === 'n') {
      e.preventDefault()
      openRun()
    }
  }
</script>

<svelte:window onkeydown={keys} />

<div class="shell">
  <header class="top" style="--wails-draggable: drag">
    <div class="brand"><Logo size={22} /><span>docko</span></div>

    <nav class="tabs">
      {#each tabs as t}
        <button class:on={tab === t.id} onclick={() => (tab = t.id)}>
          {t.label}
          {#if loaded[t.id]}<span class="mono count">{counts[t.id]}</span>{/if}
        </button>
      {/each}
    </nav>

    <div class="right">
      <button class="btn ghost kbd" title="Search and actions" onclick={openPalette} disabled={!status?.ok}>
        <Search size={14} /><span class="lbl">Actions</span> <kbd>⌘K</kbd>
      </button>
      <label class="search">
        <Search size={14} />
        <input id="search" bind:value={query} placeholder="Filter" spellcheck="false" autocomplete="off" />
        {#if query}<button class="icon-btn clear" title="Clear" onclick={() => (query = '')}><X size={13} /></button>{/if}
      </label>
      <button class="btn primary" onclick={() => openRun()} disabled={!status?.ok}><Plus size={15} /> Run</button>
    </div>
  </header>

  <main>
    {#if status && !status.ok}
      <div class="down">
        <span class="dot dead"></span>
        <div>
          <h2>{status.error === 'docker CLI not found' ? 'Docker is not installed' : 'Docker is not running'}</h2>
          <p class="faint">
            {#if status.error === 'docker CLI not found'}
              docko drives the <span class="mono">docker</span> command and could not find it.
            {:else}
              Start Docker Desktop, OrbStack or colima. docko checks again every few seconds.
            {/if}
          </p>
          {#if status.error && status.error !== 'Docker is not running' && status.error !== 'docker CLI not found'}
            <pre class="mono faint">{status.error}</pre>
          {/if}
        </div>
      </div>
    {:else if tab === 'containers'}
      <Containers list={shownContainers} {stats} {busy} loaded={loaded.containers} onact={act} onlogs={(c) => (logsFor = c)} onshell={openShell} />
    {:else if tab === 'images'}
      {#if cleaning || (reclaim && (reclaim.buildCache || reclaim.images))}
        <div class="reclaim faint">
          <span>
            {#if reclaim?.buildCache}<span class="mono">{reclaim.buildCache}</span> build cache{/if}{#if reclaim?.buildCache && reclaim.images},{' '}{/if}{#if reclaim?.images}<span class="mono">{reclaim.images}</span> untagged {reclaim.images === 1 ? 'image' : 'images'}{/if}
          </span>
          <RemoveButton
            label={cleaning ? 'Cleaning up…' : 'Clean up'}
            confirm="Remove these?"
            title="Remove build cache and untagged images. Volumes are not touched."
            disabled={cleaning}
            onconfirm={cleanUp}
          />
        </div>
      {/if}
      <Simple
        rows={shownImages}
        key={(i) => i.id}
        loaded={loaded.images}
        empty="No images"
        cols="minmax(160px, 2fr) minmax(80px, 1fr) 110px 80px 130px"
        {busy}
        onremove={removeImage}
      >
        {#snippet cells(i: Image)}
          <div class="strong">{i.repo}</div>
          <div class="mono faint">{i.tag}</div>
          <div class="mono faint">{i.id.replace('sha256:', '').slice(0, 12)}</div>
          <div class="mono">{i.size}</div>
          <div class="faint small">
            {i.created}
            {#if i.repo !== '<none>'}
              <button class="icon-btn inline" title="Run this image" onclick={() => openRun(`${i.repo}:${i.tag}`)}><Play size={14} /></button>
            {/if}
          </div>
        {/snippet}
      </Simple>
    {:else}
      <Simple rows={shownVolumes} key={(v) => v.name} loaded={loaded.volumes} empty="No volumes" cols="minmax(150px, 1fr) minmax(150px, 1.2fr) 70px 80px" {busy} onremove={removeVolume}>
        {#snippet cells(v: Volume)}
          <div class="mono" title={v.name}>
            {#if /^[0-9a-f]{64}$/.test(v.name)}{v.name.slice(0, 12)} <span class="faint">unnamed</span>{:else}{v.name}{/if}
          </div>
          <div class="used" title={(v.usedBy ?? []).map((u) => u.name + (u.running ? '' : ' (not running)')).join('\n')}>
            {#each v.usedBy ?? [] as u, i}{i ? ', ' : ''}{u.name}{#if !u.running}<span class="faint">{' (not running)'}</span>{/if}{:else}<span class="faint">Unused</span>{/each}
          </div>
          <div class="faint small">{v.driver}</div>
          <div class="mono">{sizes[v.name] ?? ''}</div>
        {/snippet}
      </Simple>
    {/if}
  </main>

  <footer class="bar faint">
    {#if status === null}
      <span class="dot ring"></span> Connecting
    {:else if status.ok}
      <span class="dot running"></span> Docker <span class="mono">{status.version}</span>
      {#if status.context}<span class="sep">·</span> context <span class="mono">{status.context}</span>{/if}
    {:else}
      <span class="dot dead"></span> {status.error}
    {/if}
    <span class="end">
      {#if update}
        <span class="update">
          docko <span class="mono">{update.version}</span> is available
          <button class="btn ghost" onclick={() => { openURL(update!.url); dismissUpdate() }}>Download</button>
          <button class="btn ghost" onclick={dismissUpdate}>Dismiss</button>
        </span>
      {:else}
        {#if status?.ok}
          <span><span class="mono">{live.length}/{containers.length}</span> running</span>
          {#if sampled}
            <span class="sep">·</span>
            <span title="CPU used by containers, where 100% is one core{status.cpus ? `; the engine has ${status.cpus}` : ''}">CPU <span class="mono">{total.cpu}</span></span>
            <span class="sep">·</span>
            <span title="Memory used by containers, of what the engine has">memory <span class="mono">{total.mem}{status.memory ? ` / ${gib(status.memory)}` : ''}</span></span>
          {/if}
          {#if disk}
            <span class="sep wide">·</span>
            <span class="wide" title={disk.detail}>disk <span class="mono">{disk.total}</span></span>
          {/if}
          {#if version}<span class="sep wide">·</span>{/if}
        {/if}
        {#if version}<span class="wide" title="docko version">docko <span class="mono">{version}</span></span>{/if}
      {/if}
    </span>
  </footer>
</div>

{#if logsFor}
  <LogsPanel c={logsFor} onclose={() => (logsFor = null)} />
{/if}

{#if paletteOpen}
  <Palette {actions} onclose={() => (paletteOpen = false)} />
{/if}

{#if runOpen}
  <RunDialog image={runImage} onclose={() => (runOpen = false)} ondone={ran} />
{/if}

{#if toast}
  <div class="toast" class:bad={toast.bad}>{toast.text}</div>
{/if}

<style>
  .shell { height: 100%; display: flex; flex-direction: column; }
  .top {
    display: grid; grid-template-columns: auto auto minmax(0, 1fr); align-items: center; gap: 18px;
    padding: 0 12px 0 88px; height: 51px; flex: none; border-bottom: 1px solid var(--line);
  }
  /* Only the controls opt out of dragging: .right spans most of the header. */
  .top :global(:is(button, label)), .tabs { --wails-draggable: no-drag; }
  /* nudged 1px so the mark centres on the traffic lights (measured at y=25.5) */
  .brand { transform: translateY(1px); display: flex; align-items: center; gap: 8px; font-family: var(--head); font-weight: 700; font-size: 17px; letter-spacing: -0.02em; }
  .tabs { display: flex; gap: 2px; background: var(--surface-2); padding: 3px; border-radius: 10px; }
  .tabs button {
    display: flex; align-items: center; gap: 7px; height: 28px; padding: 0 12px; border: 0; border-radius: 7px;
    background: transparent; color: var(--ink-2); font-weight: 500; font-size: 13px; cursor: pointer;
  }
  .tabs button:hover { color: var(--ink); }
  .tabs button.on { background: var(--surface); color: var(--ink); box-shadow: 0 1px 2px rgba(0, 0, 0, .08); }
  .count { font-size: 11px; color: var(--ink-3); }
  .right { display: flex; gap: 8px; justify-content: flex-end; align-items: center; min-width: 0; }
  .right > :global(.btn) { flex: none; }
  .kbd { gap: 7px; }
  .kbd kbd { font-family: var(--mono); font-size: 10.5px; padding: 1px 5px; border-radius: 5px; border: 1px solid var(--line); color: var(--ink-3); }
  .search {
    display: flex; align-items: center; gap: 6px; height: 30px; padding: 0 4px 0 10px; width: 190px; flex: 0 1 190px; min-width: 90px;
    border: 1px solid var(--line); border-radius: 8px; background: var(--surface); color: var(--ink-3);
  }
  .search:focus-within { border-color: var(--ink-2); }
  .search input { border: 0; outline: 0; background: transparent; flex: 1; min-width: 0; font-size: 13px; color: var(--ink); }
  .clear { width: 22px; height: 22px; }
  /* narrow window: drop the Actions label and shortcut, let the filter shrink */
  @media (max-width: 900px) {
    .kbd kbd, .kbd .lbl { display: none; }
    .top { gap: 12px; }
  }

  main { flex: 1; overflow: auto; padding: 18px 20px 28px; }
  .reclaim { display: flex; align-items: center; gap: 8px; font-size: 13px; margin: -6px 2px 8px; min-height: 28px; }
  :global(.strong) { font-weight: 600; }
  :global(.small) { font-size: 12.5px; display: flex; align-items: center; justify-content: space-between; gap: 6px; }
  :global(.icon-btn.inline) { width: 24px; height: 24px; }

  .used { font-size: 13px; }

  .down { display: flex; gap: 14px; max-width: 480px; margin: 100px auto; align-items: baseline; }
  .down h2 { font-size: 20px; margin-bottom: 4px; }
  .down p { margin: 0; }
  .down pre { white-space: pre-wrap; margin-top: 12px; font-size: 11.5px; }

  .bar { display: flex; align-items: center; gap: 7px; padding: 0 16px; height: 28px; border-top: 1px solid var(--line); font-size: 12px; }
  .bar .mono { font-size: 11px; color: var(--ink); }
  .bar { white-space: nowrap; overflow: hidden; }
  .end { margin-left: auto; display: flex; align-items: center; gap: 7px; }
  @media (max-width: 860px) { .wide { display: none; } }
  .update { display: flex; align-items: center; gap: 4px; color: var(--ink); }
  .update .btn { height: 22px; padding: 0 8px; font-size: 12px; }
  .sep { color: var(--ink-3); }

  .toast {
    position: fixed; left: 50%; bottom: 42px; transform: translateX(-50%); z-index: 40;
    max-width: min(560px, 86vw); padding: 9px 14px; border-radius: 10px;
    background: var(--ink); color: var(--bg); font-size: 13px; box-shadow: var(--shadow);
    animation: up .16s ease-out; white-space: pre-wrap; user-select: text;
  }
  .toast.bad { background: var(--danger-soft); color: var(--danger); border: 1px solid color-mix(in srgb, var(--danger) 30%, transparent); }
  @keyframes up { from { transform: translate(-50%, 6px); opacity: 0; } }
</style>
