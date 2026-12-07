<script lang="ts">
  import type { ThemeCardDef } from "../lib/themes";

  export let card: ThemeCardDef;
  export let selected: boolean = false;
  export let onSelect: (id: string, origin: { x: number; y: number }) => void;

  function handleClick(e: MouseEvent) {
    const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
    const x = e.clientX || rect.left + rect.width / 2;
    const y = e.clientY || rect.top + rect.height / 2;
    onSelect(card.id, { x, y });
  }
</script>

<button
  type="button"
  class="theme-card"
  class:selected
  aria-pressed={selected}
  on:click={handleClick}
>
  <div class="preview" style="background: {card.crust};">
    <div class="preview-inner" style="background: {card.base};">
      <span class="preview-pill" style="background: {card.accent};"></span>
      <span class="preview-line" style="background: {card.text};"></span>
    </div>
  </div>
  <div class="meta">
    <span class="name">{card.name}</span>
    <span class="dots" aria-hidden="true">
      {#each card.dots as hex}
        <span class="dot" style="background: {hex};"></span>
      {/each}
    </span>
  </div>
</button>

<style>
  .theme-card {
    all: unset;
    box-sizing: border-box;
    cursor: pointer;
    padding: 10px;
    border-radius: 12px;
    background: var(--mantle);
    border: 1.5px solid var(--surface-0);
    display: flex;
    flex-direction: column;
    gap: 10px;
    transition: border-color var(--dur-fast) var(--ease-standard);
  }

  .theme-card.selected {
    border-color: var(--accent);
  }

  .theme-card:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .preview {
    border-radius: 8px;
    padding: 8px;
    height: 64px;
    box-sizing: border-box;
  }

  .preview-inner {
    height: 100%;
    border-radius: 6px;
    padding: 0 10px;
    display: flex;
    flex-direction: column;
    gap: 6px;
    justify-content: center;
  }

  .preview-pill {
    width: 30px;
    height: 6px;
    border-radius: 3px;
  }

  .preview-line {
    width: 64px;
    height: 5px;
    border-radius: 3px;
    opacity: 0.5;
  }

  .meta {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .name {
    font-size: 14px;
    font-weight: 500;
    color: var(--text);
  }

  .dots {
    display: flex;
    gap: 4px;
  }

  .dot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
  }
</style>
