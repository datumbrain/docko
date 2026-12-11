<script lang="ts">
  import { untrack } from 'svelte'
  import { X, LoaderCircle, Play } from '@lucide/svelte'
  import { api, errText } from './api'

  let { onclose, ondone, image: initial = '' }: { onclose: () => void; ondone: (label: string) => void; image?: string } = $props()

  let image = $state(untrack(() => initial))
  let name = $state('')
  let ports = $state('')
  let env = $state('')
  let volumes = $state('')
  let command = $state('')
  let busy = $state(false)
  let imageEl: HTMLInputElement | undefined = $state()

  // autofocus does not fire for elements mounted after load.
  $effect(() => {
    imageEl?.focus()
  })
  let err = $state('')

  const split = (s: string, sep: RegExp) => s.split(sep).map((x) => x.trim()).filter(Boolean)

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    busy = true
    err = ''
    try {
      const id = await api.Run({ image, name, ports: split(ports, /[,\s]+/), env: split(env, /\n/), volumes: split(volumes, /\n/), command })
      ondone(name.trim() || `${image.trim()} (${id.slice(0, 12)})`)
    } catch (e) {
      err = errText(e)
    } finally {
      busy = false
    }
  }

  function key(e: KeyboardEvent) {
    if (e.key === 'Escape' && !busy) onclose()
  }
</script>

<svelte:window onkeydown={key} />

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="scrim" onclick={() => !busy && onclose()}></div>
<form class="dialog" onsubmit={submit}>
  <header>
    <h2>Run a container</h2>
    <button type="button" class="icon-btn" title="Close" onclick={onclose} disabled={busy}><X size={16} /></button>
  </header>

  <label>
    <span>Image</span>
    <input class="mono" bind:this={imageEl} bind:value={image} placeholder="nginx:alpine" required spellcheck="false" autocomplete="off" />
  </label>
  <div class="two">
    <label>
      <span>Name <em>optional</em></span>
      <input bind:value={name} placeholder="web" spellcheck="false" autocomplete="off" />
    </label>
    <label>
      <span>Ports <em>host:container</em></span>
      <input class="mono" bind:value={ports} placeholder="8080:80" spellcheck="false" autocomplete="off" />
    </label>
  </div>
  <label>
    <span>Environment <em>one KEY=value per line</em></span>
    <textarea class="mono" rows="3" bind:value={env} placeholder="TZ=UTC" spellcheck="false"></textarea>
  </label>
  <label>
    <span>Volumes <em>one name:/path or /host/path:/path per line</em></span>
    <textarea class="mono" rows="2" bind:value={volumes} placeholder="pgdata:/var/lib/postgresql/data" spellcheck="false"></textarea>
  </label>
  <label>
    <span>Command <em>optional</em></span>
    <input class="mono" bind:value={command} placeholder={`sh -c "echo hi"`} spellcheck="false" autocomplete="off" />
  </label>

  {#if err}<div class="err">{err}</div>{/if}

  <footer>
    <span class="faint hint">{busy ? 'Pulling the image if needed, this can take a while.' : 'Runs detached, like docker run -d.'}</span>
    <button type="button" class="btn" onclick={onclose} disabled={busy}>Cancel</button>
    <button type="submit" class="btn primary" disabled={busy || !image.trim()}>
      {#if busy}<LoaderCircle size={14} class="spin" /> Starting{:else}<Play size={13} /> Run{/if}
    </button>
  </footer>
</form>

<style>
  .scrim { position: fixed; inset: 0; background: var(--scrim); z-index: 30; animation: fade .12s; }
  @keyframes fade { from { opacity: 0; } }
  .dialog {
    position: fixed; z-index: 31; top: 12vh; left: 50%; transform: translateX(-50%);
    width: min(520px, 92vw); padding: 20px 22px 18px;
    max-height: calc(88vh - 16px); overflow-y: auto;
    background: var(--surface); border: 1px solid var(--line); border-radius: 16px;
    box-shadow: 0 30px 80px -30px rgba(0, 0, 0, .45);
    display: flex; flex-direction: column; gap: 14px;
  }
  header { display: flex; align-items: center; justify-content: space-between; }
  h2 { font-size: 18px; }
  label { display: flex; flex-direction: column; gap: 5px; }
  label span { font-size: 12.5px; font-weight: 500; }
  label em { font-style: normal; color: var(--ink-3); font-weight: 400; margin-left: 4px; }
  input, textarea {
    border: 1px solid var(--line); background: var(--bg); border-radius: 8px;
    padding: 7px 10px; outline: none; resize: vertical;
  }
  input:focus, textarea:focus { border-color: var(--ink-2); }
  input.mono, textarea.mono { font-size: 12.5px; }
  .two { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
  .err { color: var(--danger); background: var(--danger-soft); border-radius: 8px; padding: 8px 10px; font-size: 12.5px; white-space: pre-wrap; user-select: text; }
  footer { display: flex; align-items: center; gap: 8px; margin-top: 4px; }
  .hint { flex: 1; font-size: 12px; }
</style>
