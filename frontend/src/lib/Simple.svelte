<script lang="ts" generics="T">
  // A plain table card for images and volumes: a few columns and a remove
  // button per row.
  import type { Snippet } from 'svelte'
  import RemoveButton from './RemoveButton.svelte'

  let {
    rows,
    key,
    loaded,
    empty,
    cols,
    cells,
    onremove,
    busy,
  }: {
    rows: T[]
    key: (r: T) => string
    loaded: boolean
    empty: string
    cols: string
    cells: Snippet<[T]>
    onremove: (r: T) => void
    busy: Record<string, string>
  } = $props()
</script>

{#if !loaded}
  <div class="empty faint">Loading</div>
{:else if rows.length === 0}
  <div class="empty faint">{empty}</div>
{:else}
  <div class="card">
    {#each rows as r (key(r))}
      <div class="row" style:grid-template-columns="{cols} auto">
        {@render cells(r)}
        <div class="actions">
          <RemoveButton disabled={!!busy[key(r)]} onconfirm={() => onremove(r)} />
        </div>
      </div>
    {/each}
  </div>
{/if}

<style>
  .card { background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius); box-shadow: var(--shadow); overflow: hidden; }
  .row { display: grid; align-items: center; gap: 14px; padding: 9px 10px 9px 16px; border-top: 1px solid var(--line); min-height: 46px; }
  .row:first-child { border-top: 0; }
  .row :global(> div) { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .actions { display: flex; justify-content: flex-end; }
  .empty { padding: 90px 0; text-align: center; }
</style>
