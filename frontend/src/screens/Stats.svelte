<script lang="ts">
  import BarChart from "../components/BarChart.svelte";
  import Heatmap from "../components/Heatmap.svelte";
  import SegmentedControl from "../components/SegmentedControl.svelte";
  import StatStrip from "../components/StatStrip.svelte";
  import { refreshStats, stats, statsRange } from "../lib/stores";
  import type { StatsRange } from "../lib/types";

  const rangeOptions = [
    { id: "week", label: "Week" },
    { id: "month", label: "Month" },
    { id: "all", label: "All time" },
  ];
</script>

<div class="stats-page">
  <div class="page-head">
    <h1>Stats</h1>
    <SegmentedControl
      ariaLabel="Stats range"
      options={rangeOptions}
      value={$statsRange}
      onChange={(r) => refreshStats(r as StatsRange)}
    />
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

  .charts-row {
    display: flex;
    gap: 16px;
  }
</style>
