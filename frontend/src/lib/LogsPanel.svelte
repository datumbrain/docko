<script lang="ts">
  import { X, Copy, Check } from '@lucide/svelte'
  import { api, errText, type Container } from './api'

  let { c, onclose }: { c: Container; onclose: () => void } = $props()

  let text = $state('')
  let err = $state('')
  let follow = $state(true)
  let copied = $state(false)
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
    load()
  })
  $effect(() => {
    if (!follow) return
    const t = setInterval(load, 2000)
    return () => clearInterval(t)
  })
  $effect(() => {
    text
    if (follow && pre) pre.scrollTop = pre.scrollHeight
  })

  async function copy() {
    await navigator.clipboard.writeText(text)
    copied = true
    setTimeout(() => (copied = false), 1200)
  }

  function key(e: KeyboardEvent) {
    if (e.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={key} />

<aside class="panel">
  <header>
    <div class="title">
      <h3>{c.name}</h3>
      <span class="mono faint">last 500 lines</span>
    </div>
    <label class="follow faint"><input type="checkbox" bind:checked={follow} /> Follow</label>
    <button class="icon-btn" title="Copy" onclick={copy}>
      {#if copied}<Check size={15} />{:else}<Copy size={15} />{/if}
    </button>
    <button class="icon-btn" title="Close (Esc)" onclick={onclose}><X size={16} /></button>
  </header>
  {#if err}
    <div class="err">{err}</div>
  {/if}
  <pre bind:this={pre} class="mono">{text || (err ? '' : 'No output yet.')}</pre>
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
  .follow { display: flex; gap: 6px; align-items: center; font-size: 13px; margin-right: 6px; cursor: pointer; }
  .err { padding: 10px 18px; color: var(--danger); font-size: 13px; }
  pre {
    flex: 1; margin: 0; padding: 14px 18px; overflow: auto;
    font-size: 11.5px; line-height: 1.55; white-space: pre-wrap; word-break: break-all;
    user-select: text; -webkit-user-select: text; background: var(--bg);
  }
</style>
