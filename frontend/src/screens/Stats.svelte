<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import BarChart from "../components/BarChart.svelte";
  import Heatmap from "../components/Heatmap.svelte";
  import SegmentedControl from "../components/SegmentedControl.svelte";
  import StatStrip from "../components/StatStrip.svelte";
  import { api } from "../lib/api";
  import { refreshStats, stats, statsRange, timerState } from "../lib/stores";
  import type { StatsRange } from "../lib/types";

  const rangeOptions = [
    { id: "week", label: "Week" },
    { id: "month", label: "Month" },
    { id: "all", label: "All time" },
  ];

  let confirmingReset = false;
  let confirmTimer: ReturnType<typeof setTimeout> | undefined;

  async function handleResetClick() {
    if (!confirmingReset) {
      confirmingReset = true;
      if (confirmTimer) clearTimeout(confirmTimer);
      confirmTimer = setTimeout(() => {
        confirmingReset = false;
      }, 3000);
      return;
    }

    if (confirmTimer) clearTimeout(confirmTimer);
    confirmingReset = false;
    await api.resetStats();
    timerState.update((t) => ({ ...t, todayFocusSec: 0 }));
    await refreshStats($statsRange);
  }

  onMount(() => {
    void refreshStats($statsRange);
  });

  onDestroy(() => {
    if (confirmTimer) clearTimeout(confirmTimer);
  });
</script>

<div class="stats-page">
  <div class="page-head">
    <h1>Stats</h1>
    <div class="head-actions">
      <button
        type="button"
        class="reset-btn"
        class:confirm={confirmingReset}
        on:click={handleResetClick}
      >
        {confirmingReset ? "Confirm reset?" : "Reset data"}
      </button>
      <SegmentedControl
        ariaLabel="Stats range"
        options={rangeOptions}
        value={$statsRange}
        onChange={(r) => refreshStats(r as StatsRange)}
      />
    </div>
  </div>

  <StatStrip
    todaySec={$stats.todaySec}
    weekSec={$stats.weekSec}
    monthSec={$stats.monthSec}
    allTimeSec={$stats.allTimeSec}
  />

  <div class="charts-row">
    <BarChart bars={$stats.bars} range={$statsRange} />
    <Heatmap cells={$stats.heatmap} />
  </div>
</div>

<style>
  .page-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 22px;
  }

  h1 {
    margin: 0;
    font-size: 22px;
    font-weight: 600;
    letter-spacing: -0.01em;
  }

  .head-actions {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .reset-btn {
    all: unset;
    box-sizing: border-box;
    cursor: pointer;
    min-height: 36px;
    padding: 0 14px;
    border-radius: 10px;
    background: var(--mantle);
    border: 1px solid var(--surface-0);
    color: var(--text-2);
    font-size: 13px;
    font-weight: 500;
    display: inline-flex;
    align-items: center;
    transition:
      color var(--dur-micro) var(--ease-standard),
      border-color var(--dur-micro) var(--ease-standard),
      background-color var(--dur-micro) var(--ease-standard);
  }

  .reset-btn:hover {
    color: var(--text);
    border-color: var(--surface-1);
  }

  .reset-btn.confirm {
    color: var(--danger);
    border-color: var(--danger);
  }

  .reset-btn:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .charts-row {
    display: flex;
    gap: 16px;
    flex-wrap: wrap;
  }

  @media (max-width: 640px) {
    .page-head {
      flex-wrap: wrap;
      gap: 12px;
    }
  }
</style>
