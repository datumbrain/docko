<script lang="ts">
  import { Play, Square, RotateCw, ScrollText, LoaderCircle, ArrowUpRight, Box, SquareTerminal } from '@lucide/svelte'
  import RemoveButton from './RemoveButton.svelte'
  import { group, shortStatus, health, failed, usage, openURL, type Container, type Stat } from './api'

  let {
    list,
    stats,
    busy,
    loaded,
    onact,
    onlogs,
    onshell,
  }: {
    list: Container[]
    stats: Record<string, Stat>
    busy: Record<string, string>
    loaded: boolean
    onact: (verb: string, ids: string[]) => void
    onlogs: (c: Container) => void
    onshell: (c: Container) => void
  } = $props()

  let groups = $derived(group(list))
  let running = $derived(list.filter((c) => c.state === 'running').length)
  let crashed = $derived(list.filter(failed).length)
  let sampled = $derived(list.filter((c) => c.state === 'running' && stats[c.id]).map((c) => stats[c.id]))
  let total = $derived(usage(sampled))
</script>

{#if !loaded}
  <div class="empty faint">Loading containers</div>
{:else if list.length === 0}
  <div class="empty">
    <Box size={28} strokeWidth={1.5} />
    <h3>No containers</h3>
    <p class="faint">Press Run to start one from an image.</p>
  </div>
{:else}
  <div class="summary faint">
    <span class="mono">{running}</span> running, <span class="mono">{list.length - running}</span> not running{#if crashed}, <span class="failed"><span class="mono">{crashed}</span> failed</span>{/if}
    {#if sampled.length}<span class="sep">·</span> <span class="mono" title="Total CPU, where 100% is one core">{total.cpu}</span> CPU <span class="sep">·</span> <span class="mono">{total.mem}</span> memory{/if}
  </div>
  {#each groups as g (g.name)}
    <section class="group">
      <header>
        <h2>{g.name || 'Standalone'}</h2>
        <span class="mono faint">{g.running}/{g.items.length}</span>
        {#if g.name && g.items.length > 1}
          <div class="gactions">
            {#if g.running < g.items.length}
              <button class="btn ghost" onclick={() => onact('start', g.items.filter((c) => c.state !== 'running').map((c) => c.id))}>
                <Play size={13} /> Start all
              </button>
            {/if}
            {#if g.running > 0}
              <button class="btn ghost" onclick={() => onact('stop', g.items.filter((c) => c.state === 'running').map((c) => c.id))}>
                <Square size={12} /> Stop all
              </button>
            {/if}
          </div>
        {/if}
      </header>
      <div class="card">
        {#each g.items as c (c.id)}
          {@const on = c.state === 'running'}
          {@const b = busy[c.id]}
          {@const h = health(c.status)}
          {@const s = stats[c.id]}
          {@const bad = failed(c)}
          <div class="row" class:off={!on}>
            <span class="dot {c.state}" class:failed={bad}></span>
            <div class="who">
              <div class="name">{c.service && g.name ? c.service : c.name}</div>
              <div class="image mono faint" title={c.image}>{c.image}</div>
            </div>
            <div class="ports">
              {#each (c.ports ?? []).slice(0, 3) as p}
                {#if on && p.proto === 'tcp'}
                  <button class="port mono" title="Open http://localhost:{p.host}" onclick={() => openURL(`http://localhost:${p.host}`)}>
                    {p.host}<ArrowUpRight size={11} />
                  </button>
                {:else}
                  <span class="port mono static">{p.host}</span>
                {/if}
              {/each}
            </div>
            <div class="state">
              {#if b}
                <span class="faint"><LoaderCircle size={13} class="spin" /> {b}…</span>
              {:else}
                <span class:failed={bad}>{shortStatus(c.status)}</span>
                {#if h}<span class="health {h.replace(' ', '-')}">{h}</span>{/if}
              {/if}
            </div>
            <div class="usage mono faint">
              {#if on && s}<span title="CPU">{s.cpu}</span><span title="Memory">{s.mem}</span>{/if}
            </div>
            <div class="actions">
              {#if on || c.state === 'restarting'}
                <button class="icon-btn" title="Stop" disabled={!!b} onclick={() => onact('stop', [c.id])}><Square size={14} /></button>
              {:else}
                <button class="icon-btn" title="Start" disabled={!!b} onclick={() => onact('start', [c.id])}><Play size={15} /></button>
              {/if}
              <button class="icon-btn" title="Restart" disabled={!!b} onclick={() => onact('restart', [c.id])}><RotateCw size={14} /></button>
              <button class="icon-btn" title="Logs" onclick={() => onlogs(c)}><ScrollText size={15} /></button>
              <button class="icon-btn" title={on ? 'Open a shell' : 'Open a shell (not running)'} disabled={!on || !!b} onclick={() => onshell(c)}><SquareTerminal size={15} /></button>
              <RemoveButton disabled={!!b} title="Remove container" onconfirm={() => onact('remove', [c.id])} />
            </div>
          </div>
        {/each}
      </div>
    </section>
  {/each}
{/if}

<style>
  .summary { font-size: 13px; margin: 0 2px 14px; }
  .sep { margin: 0 3px; color: var(--ink-3); }
  span.failed:not(.dot) { color: var(--danger); font-weight: 500; }
  .dot.failed { background: var(--danger); }
  .group { margin-bottom: 22px; }
  .group header { display: flex; align-items: baseline; gap: 10px; margin: 0 4px 8px; min-height: 30px; }
  .group h2 { font-size: 15px; }
  .gactions { margin-left: auto; display: flex; gap: 2px; align-self: center; }
  .card { background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius); box-shadow: var(--shadow); overflow: hidden; }
  .row {
    display: grid; align-items: center; gap: 14px;
    grid-template-columns: 8px minmax(140px, 1.4fr) minmax(70px, .8fr) minmax(120px, 1fr) 118px auto;
    padding: 10px 10px 10px 16px; border-top: 1px solid var(--line);
  }
  .row:first-child { border-top: 0; }
  .row:hover { background: color-mix(in srgb, var(--surface-2) 45%, transparent); }
  .who { min-width: 0; }
  .name { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .off .name { color: var(--ink-2); }
  .image { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 11.5px; }
  .ports { display: flex; gap: 4px; flex-wrap: wrap; }
  .port {
    display: inline-flex; align-items: center; gap: 2px; height: 22px; padding: 0 7px;
    border-radius: 6px; border: 1px solid var(--line); background: var(--bg); cursor: pointer; font-size: 11.5px;
  }
  .port:hover { border-color: var(--ink); }
  .port.static { cursor: default; color: var(--ink-3); }
  .state { font-size: 13px; display: flex; gap: 8px; align-items: center; min-width: 0; white-space: nowrap; overflow: hidden; }
  .state :global(.spin) { vertical-align: -2px; }
  .health { font-size: 11.5px; font-weight: 600; }
  .health.healthy { color: var(--ok); }
  .health.unhealthy { color: var(--danger); }
  .health.starting { color: var(--warn); }
  .usage { display: flex; flex-direction: column; font-size: 11px; line-height: 1.35; }
  .actions { display: flex; gap: 2px; justify-content: flex-end; min-width: 150px; }
  /* Near the minimum window width: tighter columns and the health word under the
     status, so the actions fit, even with the wider "Remove?" showing. */
  .card { container-type: inline-size; }
  @container (max-width: 820px) {
    .row { gap: 10px; grid-template-columns: 8px minmax(100px, 1.4fr) minmax(64px, .6fr) minmax(130px, 1fr) 72px auto; }
    .state { flex-direction: column; align-items: flex-start; gap: 0; }
    .state > span { max-width: 100%; overflow: hidden; text-overflow: ellipsis; }
  }
  .empty { display: grid; place-items: center; gap: 6px; padding: 90px 0; color: var(--ink-2); text-align: center; }
  .empty h3 { color: var(--ink); font-size: 17px; }
  .empty p { margin: 0; }
</style>
