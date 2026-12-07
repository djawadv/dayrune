<script lang="ts">
  import { formatDurationCompact } from "../lib/stores";
  import type { HeatmapCell } from "../lib/types";

  export let cells: HeatmapCell[] = [];

  function tileDelay(idx: number): number {
    const col = Math.floor(idx / 7);
    const row = idx % 7;
    return Math.min(400, (col + row) * 8);
  }
</script>

<div class="heat-card">
  <h2>Last 12 weeks</h2>
  <div class="grid">
    {#each cells as cell, idx (cell.date)}
      <span
        class="tile lvl-{cell.level}"
        title="{cell.date}: {formatDurationCompact(cell.seconds)}"
        style="animation-delay: calc({tileDelay(idx)}ms / var(--speed));"
      ></span>
    {/each}
  </div>
  <p class="caption">Brighter tiles mean more focus time.</p>
</div>

<style>
  .heat-card {
    background: var(--mantle);
    border: 1px solid var(--surface-0);
    border-radius: 14px;
    padding: 18px 20px;
    flex: 1;
  }

  h2 {
    margin: 0 0 14px;
    font-size: 13px;
    font-weight: 600;
    color: var(--text-2);
  }

  .grid {
    display: grid;
    grid-template-rows: repeat(7, 15px);
    grid-auto-flow: column;
    gap: 4px;
  }

  .tile {
    width: 15px;
    height: 15px;
    border-radius: 3px;
    box-shadow: inset 0 1px 0 var(--tile-highlight);
    animation: tile-in var(--dur-base) var(--ease-out) both;
  }

  .lvl-0 {
    background: var(--mantle);
  }

  .lvl-1 {
    background: color-mix(in srgb, var(--accent) 28%, var(--mantle));
  }

  .lvl-2 {
    background: color-mix(in srgb, var(--accent) 55%, var(--mantle));
  }

  .lvl-3 {
    background: var(--accent);
  }

  .lvl-4 {
    background: var(--text);
  }

  .caption {
    margin: 14px 0 0;
    font-size: 12px;
    color: var(--text-2);
  }

  @keyframes tile-in {
    from {
      opacity: 0;
      transform: scale(0.6);
    }
    to {
      opacity: 1;
      transform: scale(1);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .tile {
      animation: none;
    }
  }

  :global(:root[data-reduced-motion="true"]) .tile {
    animation: none;
  }
</style>
