<script lang="ts">
  import { fade } from "svelte/transition";
  import { formatDurationCompact } from "../lib/stores";
  import type { BarPoint, StatsRange } from "../lib/types";

  export let bars: BarPoint[] = [];
  export let range: StatsRange = "week";

  $: title =
    range === "month"
      ? "Focus time this month"
      : range === "all"
        ? "Focus time (last 6 months)"
        : "Focus time this week";

  $: baselineSec =
    range === "month"
      ? 20 * 3600
      : range === "all"
        ? 60 * 3600
        : 4 * 3600;

  $: maxSec = Math.max(baselineSec, ...bars.map((b) => b.seconds));
</script>

<div class="chart-card">
  <h2>{title}</h2>
  {#key range}
    <div class="bars" in:fade={{ duration: 220 }}>
      {#each bars as bar, i (bar.label)}
        {@const h = bar.seconds > 0 ? Math.max(4, Math.round((bar.seconds / maxSec) * 125)) : 0}
        <div class="bar-col">
          <span class="bar-val">{bar.seconds > 0 ? formatDurationCompact(bar.seconds) : ""}</span>
          <div
            class="bar"
            class:today={bar.isToday}
            style="height: {h}px; animation-delay: calc({i * 40}ms / var(--speed));"
          ></div>
          <span class="bar-lbl">{bar.label}</span>
        </div>
      {/each}
    </div>
  {/key}
</div>

<style>
  .chart-card {
    background: var(--mantle);
    border: 1px solid var(--surface-0);
    border-radius: 14px;
    padding: 18px 20px;
    flex: 1.3;
  }

  h2 {
    margin: 0 0 14px;
    font-size: 13px;
    font-weight: 600;
    color: var(--text-2);
  }

  .bars {
    display: flex;
    gap: 12px;
    height: 190px;
    align-items: flex-end;
  }

  .bar-col {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    justify-content: flex-end;
    height: 100%;
  }

  .bar-val {
    font-size: 12px;
    color: var(--text-2);
    min-height: 17px;
    white-space: nowrap;
  }

  .bar {
    width: 100%;
    border-radius: 6px;
    background: var(--surface-1);
    transform-origin: bottom center;
    animation: bar-grow var(--dur-slow) var(--ease-out) both;
  }

  .bar.today {
    background: linear-gradient(180deg, var(--accent), var(--accent-2));
  }

  .bar-lbl {
    font-size: 12px;
    color: var(--text-2);
  }

  @keyframes bar-grow {
    from {
      transform: scaleY(0);
    }
    to {
      transform: scaleY(1);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .bar {
      animation: none;
    }
  }

  :global(:root[data-reduced-motion="true"]) .bar {
    animation: none;
  }
</style>
