<script lang="ts">
  import { X, Copy, Check, Search } from '@lucide/svelte'
  import { api, errText, type Container } from './api'

  let { c, onclose }: { c: Container; onclose: () => void } = $props()

  let text = $state('')
  let err = $state('')
  let follow = $state(true)
  let copied = $state(false)
  let find = $state('')
  let term = $derived(find.trim().toLowerCase())
  let lines = $derived(text.replace(/\n$/, '').split('\n'))
  let hits = $derived(term ? lines.filter((l) => l.toLowerCase().includes(term)) : lines)
  let shown = $derived(hits.join('\n'))
  let pre: HTMLPreElement | undefined = $state()

  async function load() {
    try {
      text = await api.Logs(c.id, 500)
      err = ''
    } catch (e) {
      err = errText(e)
    }
  }

  // Reload when the container changes, then every two seconds while following.
  $effect(() => {
    c.id
    text = ''
    find = ''
    load()
  })
  $effect(() => {
    if (!follow) return
    const t = setInterval(load, 2000)
    return () => clearInterval(t)
  })
  $effect(() => {
    shown
    if (follow && pre) pre.scrollTop = pre.scrollHeight
  })

  async function copy() {
    await navigator.clipboard.writeText(shown)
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
      <span class="mono faint">{term ? `${hits.length} of ${lines.length} lines` : 'last 500 lines'}</span>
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
  <pre bind:this={pre} class="mono">{shown || (err ? '' : term ? 'No matching lines.' : 'No output yet.')}</pre>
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
