<script lang="ts">
  // Two-step delete without a modal: the first click arms the button, the
  // second within four seconds confirms. A double-click does not count.
  import { Trash2 } from '@lucide/svelte'

  let { onconfirm, disabled = false, title = 'Remove', label = '', confirm = 'Remove?' }: {
    onconfirm: () => void
    disabled?: boolean
    title?: string
    label?: string // text instead of the bin icon
    confirm?: string
  } = $props()
  let armed = $state(false)
  let timer: ReturnType<typeof setTimeout>
  let armedAt = 0

  function click() {
    if (armed) {
      if (Date.now() - armedAt < 400) return
      clearTimeout(timer)
      armed = false
      onconfirm()
      return
    }
    armed = true
    armedAt = Date.now()
    timer = setTimeout(() => (armed = false), 4000)
  }
</script>

<button class="icon-btn danger" class:text={!!label} class:armed {title} {disabled} onclick={click}>
  {#if armed}{confirm}{:else if label}{label}{:else}<Trash2 size={15} />{/if}
</button>
