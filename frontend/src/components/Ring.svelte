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

  $: clampedProgress = Math.min(1, Math.max(0, progress));
  $: dashOffset = C * (1 - clampedProgress);
  $: isBreak = mode !== "focus";
  $: isPaused = runState === "paused";
  $: isRunning = runState === "running";

  // Leading-edge tip position (starts at 12 o'clock, runs clockwise)
  $: tipAngle = -Math.PI / 2 + clampedProgress * 2 * Math.PI;
  $: tipX = 150 + R * Math.cos(tipAngle);
  $: tipY = 150 + R * Math.sin(tipAngle);
  $: showEmber = isRunning && clampedProgress > 0.002 && clampedProgress < 0.998;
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

    <!-- Burning ember & sparks at leading edge while running -->
    {#if showEmber}
      <g transform="translate({tipX} {tipY})">
        <circle
          class="ember-halo"
          r="10"
          fill={isBreak ? "var(--ok)" : "var(--warn)"}
        />
        <circle
          class="ember-core"
          r="4.5"
          fill="var(--text)"
        />
        <circle class="spark s1" r="2" fill={isBreak ? "var(--ok)" : "var(--warn)"} />
        <circle class="spark s2" r="1.6" fill={isBreak ? "var(--ok)" : "var(--accent-3)"} />
        <circle class="spark s3" r="1.8" fill={isBreak ? "var(--ok)" : "var(--accent)"} />
        <circle class="spark s4" r="1.4" fill="var(--text)" />
      </g>
    {/if}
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

  .ember-halo {
    opacity: 0.45;
    transform-origin: center;
    animation: ember-pulse calc(900ms / var(--speed)) ease-in-out infinite alternate;
  }

  .ember-core {
    opacity: 0.95;
    transform-origin: center;
    animation: core-flicker calc(450ms / var(--speed)) ease-in-out infinite alternate;
  }

  .spark {
    opacity: 0;
  }

  .s1 {
    animation: spark-fly-1 calc(750ms / var(--speed)) var(--ease-out) infinite;
  }

  .s2 {
    animation: spark-fly-2 calc(900ms / var(--speed)) var(--ease-out) infinite;
    animation-delay: calc(180ms / var(--speed));
  }

  .s3 {
    animation: spark-fly-3 calc(820ms / var(--speed)) var(--ease-out) infinite;
    animation-delay: calc(360ms / var(--speed));
  }

  .s4 {
    animation: spark-fly-4 calc(680ms / var(--speed)) var(--ease-out) infinite;
    animation-delay: calc(520ms / var(--speed));
  }

  @keyframes ember-pulse {
    from {
      transform: scale(0.85);
      opacity: 0.3;
    }
    to {
      transform: scale(1.25);
      opacity: 0.55;
    }
  }

  @keyframes core-flicker {
    from {
      transform: scale(0.9);
      opacity: 0.85;
    }
    to {
      transform: scale(1.12);
      opacity: 1;
    }
  }

  @keyframes spark-fly-1 {
    0% {
      transform: translate(0, 0) scale(1);
      opacity: 0.95;
    }
    100% {
      transform: translate(-10px, -16px) scale(0.2);
      opacity: 0;
    }
  }

  @keyframes spark-fly-2 {
    0% {
      transform: translate(0, 0) scale(1);
      opacity: 0.9;
    }
    100% {
      transform: translate(11px, -14px) scale(0.2);
      opacity: 0;
    }
  }

  @keyframes spark-fly-3 {
    0% {
      transform: translate(0, 0) scale(1);
      opacity: 0.85;
    }
    100% {
      transform: translate(6px, -20px) scale(0.15);
      opacity: 0;
    }
  }

  @keyframes spark-fly-4 {
    0% {
      transform: translate(0, 0) scale(1);
      opacity: 0.9;
    }
    100% {
      transform: translate(-6px, -12px) scale(0.2);
      opacity: 0;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .ember-halo,
    .ember-core,
    .spark {
      display: none;
    }
  }

  :global(:root[data-reduced-motion="true"]) .ember-halo,
  :global(:root[data-reduced-motion="true"]) .ember-core,
  :global(:root[data-reduced-motion="true"]) .spark {
    display: none;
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
