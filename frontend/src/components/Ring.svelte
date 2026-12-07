<script lang="ts">
  import type { TimerMode, TimerRunState } from "../lib/types";

  export let progress: number = 0; // 0..1
  export let mode: TimerMode = "focus";
  export let runState: TimerRunState = "idle";
  export let pulseToken: number = 0;
  export let taskLabel: string = "";

  const R = 128;
  const C = 2 * Math.PI * R; // ~804.2477

  let ringEl: HTMLDivElement;
  let lastPulse = 0;

  // Trigger single spring completion pulse (scale 1 -> 1.03 -> 1 over 600ms)
  $: if (pulseToken > lastPulse && ringEl) {
    lastPulse = pulseToken;
    const reduced =
      document.documentElement.getAttribute("data-reduced-motion") === "true" ||
      window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (!reduced) {
      const speed =
        parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--speed") || "1") || 1;
      ringEl.animate(
        [{ transform: "scale(1)" }, { transform: "scale(1.03)" }, { transform: "scale(1)" }],
        {
          duration: 600 / speed,
          easing: "cubic-bezier(0.34, 1.56, 0.64, 1)",
        }
      );
    }
  }

  $: dashOffset = C * (1 - Math.min(1, Math.max(0, progress)));
  $: isBreak = mode !== "focus";
  $: isPaused = runState === "paused";
</script>

<div class="ring-wrap" class:paused={isPaused} bind:this={ringEl}>
  <svg width="300" height="300" viewBox="0 0 300 300" fill="none" aria-hidden="true">
    <defs>
      <linearGradient id="ring-focus-grad" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0.00" stop-color="var(--accent-2)" />
        <stop offset="0.17" stop-color="var(--accent)" />
        <stop offset="0.33" stop-color="var(--accent-3)" />
        <stop offset="0.50" stop-color="var(--accent)" />
        <stop offset="0.67" stop-color="var(--accent-2)" />
        <stop offset="0.83" stop-color="var(--accent-3)" />
        <stop offset="1.00" stop-color="var(--accent)" />
      </linearGradient>
    </defs>

    <!-- Track -->
    <circle cx="150" cy="150" r={R} stroke="var(--surface-0)" stroke-width="16" />

    <!-- Focus arc -->
    <circle
      class="arc"
      class:hidden={isBreak}
      cx="150"
      cy="150"
      r={R}
      stroke="url(#ring-focus-grad)"
      stroke-width="16"
      stroke-linecap="round"
      stroke-dasharray={C}
      stroke-dashoffset={dashOffset}
      transform="rotate(-90 150 150)"
    />

    <!-- Break arc (--ok) -->
    <circle
      class="arc"
      class:hidden={!isBreak}
      cx="150"
      cy="150"
      r={R}
      stroke="var(--ok)"
      stroke-width="16"
      stroke-linecap="round"
      stroke-dasharray={C}
      stroke-dashoffset={dashOffset}
      transform="rotate(-90 150 150)"
    />
  </svg>

  <div class="center">
    <slot />
    {#if taskLabel}
      <span class="task-label">{taskLabel}</span>
    {/if}
  </div>
</div>

<style>
  .ring-wrap {
    position: relative;
    width: 300px;
    height: 300px;
    transition: opacity var(--dur-fast) var(--ease-standard);
  }

  .ring-wrap.paused {
    opacity: 0.6;
  }

  .arc {
    transition: opacity var(--dur-base) var(--ease-standard);
  }

  .arc.hidden {
    opacity: 0;
  }

  .center {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 2px;
  }

  .task-label {
    color: var(--text-2);
    font-size: 13px;
    max-width: 210px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    text-align: center;
  }
</style>
