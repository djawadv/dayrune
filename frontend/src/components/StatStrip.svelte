<script lang="ts">
  import { onDestroy } from "svelte";
  import { formatDurationCompact, settings } from "../lib/stores";

  export let todaySec: number = 0;
  export let weekSec: number = 0;
  export let monthSec: number = 0;
  export let allTimeSec: number = 0;

  let dispToday = 0;
  let dispWeek = 0;
  let dispMonth = 0;
  let dispAll = 0;
  let rafId = 0;

  function easeOutCubic(t: number): number {
    return 1 - Math.pow(1 - t, 3);
  }

  function animateNumbers(t0: number, t1: number, t2: number, t3: number) {
    if (rafId) cancelAnimationFrame(rafId);

    const reduced =
      $settings.reduceMotion ||
      window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduced) {
      dispToday = t0;
      dispWeek = t1;
      dispMonth = t2;
      dispAll = t3;
      return;
    }

    const dur = 600 / ($settings.animationSpeed || 1);
    const start = performance.now();

    function frame(now: number) {
      const p = Math.min(1, (now - start) / dur);
      const e = easeOutCubic(p);
      dispToday = Math.round(t0 * e);
      dispWeek = Math.round(t1 * e);
      dispMonth = Math.round(t2 * e);
      dispAll = Math.round(t3 * e);
      if (p < 1) {
        rafId = requestAnimationFrame(frame);
      } else {
        rafId = 0;
      }
    }
    rafId = requestAnimationFrame(frame);
  }

  $: animateNumbers(todaySec, weekSec, monthSec, allTimeSec);

  onDestroy(() => {
    if (rafId) cancelAnimationFrame(rafId);
  });
</script>

<div class="strip">
  <div class="col">
    <div class="val">{formatDurationCompact(dispToday)}</div>
    <div class="lbl">Today</div>
  </div>
  <div class="col border-left">
    <div class="val">{formatDurationCompact(dispWeek)}</div>
    <div class="lbl">This week</div>
  </div>
  <div class="col border-left">
    <div class="val">{formatDurationCompact(dispMonth)}</div>
    <div class="lbl">This month</div>
  </div>
  <div class="col border-left">
    <div class="val">{formatDurationCompact(dispAll)}</div>
    <div class="lbl">All time</div>
  </div>
</div>

<style>
  .strip {
    display: flex;
    flex-wrap: wrap;
    background: var(--mantle);
    border: 1px solid var(--surface-0);
    border-radius: 14px;
    margin-bottom: 16px;
  }

  .col {
    flex: 1 1 140px;
    padding: 18px 20px;
  }

  .col.border-left {
    border-left: 1px solid var(--surface-0);
  }

  .val {
    font-size: 26px;
    font-weight: 600;
    letter-spacing: -0.02em;
    font-variant-numeric: tabular-nums;
  }

  .lbl {
    font-size: 13px;
    color: var(--text-2);
    margin-top: 2px;
  }
</style>
