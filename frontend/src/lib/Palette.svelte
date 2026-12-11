<script lang="ts" module>
  import type { Component } from 'svelte'

  export type Action = {
    id: string
    label: string
    hint?: string // image, stack or shortcut, shown faint on the right
    icon: Component<any>
    run: () => void
  }
</script>

<script lang="ts">
  // Cmd+K: type to find a container, stack, image or command; arrows move,
  // Enter runs, Escape or a click outside closes. Every word typed must
  // appear somewhere in the label or hint, so "stop web" or "logs api" work.
  import { tick } from 'svelte'
  import { Search, CornerDownLeft } from '@lucide/svelte'

  let { actions, onclose }: { actions: Action[]; onclose: () => void } = $props()

  let q = $state('')
  let idx = $state(0)
  let input: HTMLInputElement | undefined = $state()
  let list: HTMLDivElement | undefined = $state()

  let terms = $derived(q.trim().toLowerCase().split(/\s+/).filter(Boolean))
  let results = $derived(
    actions.filter((a) => {
      const hay = `${a.label} ${a.hint ?? ''}`.toLowerCase()
      return terms.every((t) => hay.includes(t))
    }),
  )

  $effect(() => {
    input?.focus()
  })
  $effect(() => {
    terms
    idx = 0
    if (list) list.scrollTop = 0
  })

  // Scroll the list itself, and only for arrow keys. scrollIntoView also moves
  // outer containers, and doing it on hover made the list creep under the cursor.
  function reveal() {
    tick().then(() => {
      const el = list?.querySelector<HTMLElement>(`[data-i="${idx}"]`)
      if (!list || !el) return
      if (idx === 0) list.scrollTop = 0
      else if (el.offsetTop < list.scrollTop) list.scrollTop = el.offsetTop - 6
      else if (el.offsetTop + el.offsetHeight > list.scrollTop + list.clientHeight)
        list.scrollTop = el.offsetTop + el.offsetHeight - list.clientHeight + 6
    })
  }

  function pick(a?: Action) {
    if (!a) return
    onclose()
    a.run()
  }

  function key(e: KeyboardEvent) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      idx = Math.min(idx + 1, results.length - 1)
      reveal()
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      idx = Math.max(idx - 1, 0)
      reveal()
    } else if (e.key === 'Enter') {
      e.preventDefault()
      pick(results[idx])
    } else if (e.key === 'Escape') {
      e.preventDefault()
      onclose()
    }
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="wrap" onmousedown={onclose}>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="spot" role="dialog" aria-label="Search and actions" tabindex="-1" onmousedown={(e) => e.stopPropagation()}>
    <label class="input">
      <Search size={18} />
      <input bind:this={input} bind:value={q} onkeydown={key} placeholder="Search containers, stacks, images or actions" spellcheck="false" autocomplete="off" />
      <kbd>esc</kbd>
    </label>
    <div class="list" bind:this={list}>
      {#each results as a, i (a.id)}
        {@const Icon = a.icon}
        <button data-i={i} class="item" class:on={i === idx} onmousemove={() => (idx = i)} onclick={() => pick(a)}>
          <span class="ic"><Icon size={15} /></span>
          <span class="label">{a.label}</span>
          {#if a.hint}<span class="hint mono">{a.hint}</span>{/if}
          <span class="enter">{#if i === idx}<CornerDownLeft size={13} />{/if}</span>
        </button>
      {/each}
      {#if results.length === 0}
        <div class="empty faint">Nothing matches "{q.trim()}".</div>
      {/if}
    </div>
  </div>
</div>

<style>
  .wrap { position: fixed; inset: 0; z-index: 50; background: var(--scrim); display: flex; justify-content: center; align-items: flex-start; padding-top: 13vh; animation: fade .1s; }
  @keyframes fade { from { opacity: 0; } }
  .spot {
    width: min(580px, calc(100% - 48px)); max-height: 62vh; display: flex; flex-direction: column;
    background: var(--surface); border: 1px solid var(--line); border-radius: 14px;
    box-shadow: 0 30px 80px -30px rgba(0, 0, 0, .5); overflow: hidden; outline: none;
  }
  .input { display: flex; align-items: center; gap: 10px; flex: none; height: 52px; padding: 0 16px; border-bottom: 1px solid var(--line); color: var(--ink-3); }
  .input input { flex: 1; min-width: 0; border: 0; outline: 0; background: transparent; font-size: 15px; color: var(--ink); }
  kbd { font-family: var(--mono); font-size: 10.5px; padding: 2px 6px; border-radius: 5px; border: 1px solid var(--line); color: var(--ink-2); }
  .list { position: relative; min-height: 0; overflow: auto; overscroll-behavior: contain; padding: 6px; display: flex; flex-direction: column; gap: 1px; }
  .item {
    display: flex; align-items: center; gap: 10px; width: 100%; padding: 8px 10px; border: 0; border-radius: 8px;
    background: transparent; text-align: left; cursor: pointer; font-size: 13.5px;
  }
  .item.on { background: var(--surface-2); }
  .ic { display: grid; place-items: center; width: 26px; height: 26px; border-radius: 7px; background: var(--bg); color: var(--ink-2); flex: none; }
  .item.on .ic { color: var(--ink); }
  .label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .hint { font-size: 11px; color: var(--ink-3); flex: none; max-width: 40%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .enter { width: 14px; color: var(--ink-2); flex: none; display: grid; place-items: center; }
  .empty { padding: 16px 12px; font-size: 13px; }
</style>
