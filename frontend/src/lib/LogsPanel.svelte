<script lang="ts">
  import { onMount } from 'svelte'
  import { X, Copy, Check, Search } from '@lucide/svelte'
  import { EventsOn } from '../../wailsjs/runtime/runtime'
  import { api, type Container } from './api'

  let { c, onclose }: { c: Container; onclose: () => void } = $props()

  // c is replaced with a fresh copy on every refresh; only these matter here.
  let id = $derived(c.id)
  let running = $derived(c.state === 'running')

  const CAP = 5000 // lines kept, as in internal/docker
  type Chunk = { n: number; lines: string[] }

  // Lines stay in the batches they arrived in, so a new batch adds one element
  // rather than re-rendering everything.
  let chunks = $state.raw<Chunk[]>([])
  let err = $state('')
  let ended = $state(false)
  let follow = $state(true)
  let copied = $state(false)
  let find = $state('')
  let term = $derived(find.trim().toLowerCase())
  const match = (lines: string[], t: string) => (t ? lines.filter((l) => l.toLowerCase().includes(t)) : lines)
  const count = (list: Chunk[]) => list.reduce((n, k) => n + k.lines.length, 0)
  let total = $derived(count(chunks))
  let shown = $derived(chunks.map((k) => ({ n: k.n, lines: match(k.lines, term) })).filter((k) => k.lines.length))
  let hits = $derived(count(shown))
  let pre: HTMLPreElement | undefined = $state()

  // Stream numbers only go up, across reloads too; see logStream in Go.
  let stream = 0
  let seq = 0
  // A new stream starts with the last 500 lines again, so its first batch
  // replaces what is shown.
  let fresh = true

  function start(of: string) {
    stream = Math.max(Date.now(), stream + 1)
    fresh = true
    ended = false
    err = ''
    api.FollowLogs(stream, of)
  }

  function trim(list: Chunk[]): Chunk[] {
    let over = count(list) - CAP
    let i = 0
    while (over >= list[i]?.lines.length) over -= list[i++].lines.length
    const out = list.slice(i)
    if (over > 0) out[0] = { n: seq++, lines: out[0].lines.slice(over) }
    return out
  }

  onMount(() =>
    EventsOn('docko:logs', (b: { stream: number; lines: string[]; end: boolean; error: string }) => {
      if (b.stream !== stream) return
      if (b.lines.length) {
        chunks = trim([...(fresh ? [] : chunks), { n: seq++, lines: b.lines }])
        fresh = false
      }
      if (b.end) {
        ended = true
        err = b.error
      }
    }),
  )

  $effect(() => {
    id
    chunks = []
    find = ''
    follow = true
  })
  $effect(() => {
    if (!follow) return
    start(id)
    return () => api.StopLogs(stream)
  })
  // The stream ends when the container stops. Pick it up again once it runs;
  // the delay also covers a restart too quick for us to have seen it stop.
  $effect(() => {
    if (!ended || !follow || !running) return
    const t = setTimeout(() => start(id), 1000)
    return () => clearTimeout(t)
  })
  $effect(() => {
    shown
    if (follow && pre) pre.scrollTop = pre.scrollHeight
  })

  async function copy() {
    await navigator.clipboard.writeText(shown.flatMap((k) => k.lines).join('\n'))
    copied = true
    setTimeout(() => (copied = false), 1200)
  }

  function key(e: KeyboardEvent) {
    if (e.key !== 'Escape') return
    if (find) find = ''
    else onclose()
  }
</script>

<svelte:window onkeydown={key} />

<aside class="panel">
  <header>
    <div class="title">
      <h3>{c.name}</h3>
      <span class="mono faint">{term ? `${hits} of ${total} lines` : `${total} lines`}</span>
    </div>
    <label class="find">
      <Search size={13} />
      <input id="logsearch" bind:value={find} placeholder="Find" spellcheck="false" autocomplete="off" />
    </label>
    <label class="follow faint"><input type="checkbox" bind:checked={follow} /> Follow</label>
    <button class="icon-btn" title="Copy" onclick={copy}>
      {#if copied}<Check size={15} />{:else}<Copy size={15} />{/if}
    </button>
    <button class="icon-btn" title="Close (Esc)" onclick={onclose}><X size={16} /></button>
  </header>
  {#if err}
    <div class="err">{err}</div>
  {/if}
  <pre bind:this={pre} class="mono">{#each shown as k (k.n)}<div>{k.lines.join('\n') + '\n'}</div>{:else}{err ? '' : term ? 'No matching lines.' : 'No output yet.'}{/each}</pre>
</aside>

<style>
  .panel {
    position: fixed; top: 51px; right: 0; bottom: 0; width: min(620px, 62vw); z-index: 20;
    background: var(--surface); border-left: 1px solid var(--line);
    box-shadow: -24px 0 48px -24px rgba(0, 0, 0, .25);
    display: flex; flex-direction: column;
    animation: slide .16s ease-out;
  }
  @keyframes slide { from { transform: translateX(24px); opacity: 0; } }
  header { display: flex; align-items: center; gap: 6px; padding: 8px 12px 10px 18px; border-bottom: 1px solid var(--line); }
  .title { flex: 1; min-width: 0; }
  h3 { font-size: 15px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .find {
    display: flex; align-items: center; gap: 6px; height: 28px; padding: 0 9px; width: 150px; flex: 0 1 150px; min-width: 80px; margin-right: 6px;
    border: 1px solid var(--line); border-radius: 8px; background: var(--bg); color: var(--ink-3);
  }
  .find:focus-within { border-color: var(--ink-2); }
  .find input { border: 0; outline: 0; background: transparent; flex: 1; min-width: 0; font-size: 13px; color: var(--ink); }
  .follow { display: flex; gap: 6px; align-items: center; font-size: 13px; margin-right: 6px; cursor: pointer; }
  .err { padding: 10px 18px; color: var(--danger); font-size: 13px; }
  pre {
    flex: 1; margin: 0; padding: 14px 18px; overflow: auto;
    font-size: 11.5px; line-height: 1.55; white-space: pre-wrap; word-break: break-all;
    user-select: text; -webkit-user-select: text; background: var(--bg);
  }
</style>
