<script lang="ts">
  import { onMount, tick } from "svelte";

  export let options: { id: string; label: string }[];
  export let value: string;
  export let onChange: (id: string) => void;
  export let ariaLabel: string = "Options";

  let btnEls: Record<string, HTMLButtonElement> = {};
  let pillX = 0;
  let pillW = 0;
  let ready = false;

  async function updatePill() {
    await tick();
    const el = btnEls[value];
    if (el) {
      pillX = el.offsetLeft;
      pillW = el.offsetWidth;
      ready = true;
    }
  }

  $: value, options, updatePill();

  onMount(() => {
    updatePill();
  });
</script>

<div class="seg" role="group" aria-label={ariaLabel}>
  {#if ready}
    <div
      class="seg-pill"
      aria-hidden="true"
      style="transform: translateX({pillX}px); width: {pillW}px;"
    ></div>
  {/if}
  {#each options as opt (opt.id)}
    <button
      type="button"
      bind:this={btnEls[opt.id]}
      class="seg-item"
      class:active={value === opt.id}
      aria-pressed={value === opt.id}
      on:click={() => onChange(opt.id)}
    >
      {opt.label}
    </button>
  {/each}
</div>

<style>
  .seg {
    position: relative;
    display: inline-flex;
    background: var(--mantle);
    border-radius: 10px;
    padding: 3px;
    gap: 2px;
  }

  .seg-pill {
    position: absolute;
    top: 3px;
    bottom: 3px;
    left: 0;
    border-radius: 8px;
    background: var(--surface-1);
    transition:
      transform var(--dur-base) var(--ease-out),
      width var(--dur-base) var(--ease-out);
    pointer-events: none;
    z-index: 0;
  }

  .seg-item {
    all: unset;
    box-sizing: border-box;
    position: relative;
    z-index: 1;
    cursor: pointer;
    min-height: 36px;
    padding: 0 16px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 8px;
    font-size: 14px;
    font-weight: 500;
    color: var(--text-2);
    white-space: nowrap;
    transition: color var(--dur-fast) var(--ease-standard);
  }

  .seg-item:hover {
    color: var(--text);
  }

  .seg-item.active {
    color: var(--text);
  }

  .seg-item:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
