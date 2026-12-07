<script lang="ts">
  import { onMount, tick } from "svelte";
  import { formatDurationCompact, formatTimerMMSS, remainingMs, timerState } from "../lib/stores";
  import type { ScreenId } from "../lib/types";

  export let activeScreen: ScreenId;
  export let todayFocusSec: number = 0;
  export let onSelect: (id: ScreenId) => void;

  const items: { id: ScreenId; label: string }[] = [
    { id: "focus", label: "Focus" },
    { id: "stats", label: "Stats" },
    { id: "themes", label: "Themes" },
    { id: "settings", label: "Settings" },
  ];

  let navEl: HTMLElement;
  let btnEls: Record<string, HTMLButtonElement> = {};
  let pillY = 0;
  let pillH = 38;
  let ready = false;

  async function updatePill() {
    await tick();
    const activeBtn = btnEls[activeScreen];
    if (activeBtn && navEl) {
      pillY = activeBtn.offsetTop;
      pillH = activeBtn.offsetHeight;
      ready = true;
    }
  }

  $: showMiniTimer = activeScreen !== "focus" && $timerState.state !== "idle";
  $: miniModeLabel =
    $timerState.mode === "short_break"
      ? "Short break"
      : $timerState.mode === "long_break"
        ? "Long break"
        : "Focus";

  $: activeScreen, updatePill();

  onMount(() => {
    updatePill();
  });
</script>

<nav aria-label="Main" class="sidebar" bind:this={navEl}>
  <div class="brand">
    <svg
      width="18"
      height="24"
      viewBox="0 0 22 28"
      fill="none"
      stroke="url(#rune-lg)"
      stroke-width="3"
      stroke-linecap="round"
      aria-hidden="true"
    >
      <defs>
        <linearGradient id="rune-lg" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0.00" stop-color="var(--accent-2)" />
          <stop offset="0.17" stop-color="var(--accent)" />
          <stop offset="0.33" stop-color="var(--accent-3)" />
          <stop offset="0.50" stop-color="var(--accent)" />
          <stop offset="0.67" stop-color="var(--accent-2)" />
          <stop offset="0.83" stop-color="var(--accent-3)" />
          <stop offset="1.00" stop-color="var(--accent)" />
        </linearGradient>
      </defs>
      <path d="M5 2v24M5 5h8l6 6-6 6H5" />
    </svg>
    <span class="brand-name">Day Rune</span>
  </div>

  <div class="nav-list">
    {#if ready}
      <div
        class="nav-pill"
        aria-hidden="true"
        style="transform: translateY({pillY}px); height: {pillH}px;"
      ></div>
    {/if}
    {#each items as item (item.id)}
      <button
        type="button"
        bind:this={btnEls[item.id]}
        class="nav-item"
        class:active={activeScreen === item.id}
        aria-current={activeScreen === item.id ? "page" : undefined}
        on:click={() => onSelect(item.id)}
      >
        {item.label}
      </button>
    {/each}
  </div>

  <div class="sidebar-bottom">
    {#if showMiniTimer}
      <button
        type="button"
        class="mini-timer"
        class:paused={$timerState.state === "paused"}
        class:is-break={$timerState.mode !== "focus"}
        on:click={() => onSelect("focus")}
        title="Return to Focus timer"
      >
        <span class="mini-dot" aria-hidden="true"></span>
        <span class="mini-mode">{miniModeLabel}</span>
        <span class="mini-time">{formatTimerMMSS($remainingMs)}</span>
      </button>
    {/if}

    <div class="footer">
      {formatDurationCompact(todayFocusSec)} focused today
    </div>
  </div>
</nav>

<style>
  .sidebar {
    width: 208px;
    flex-shrink: 0;
    padding: 22px 12px;
    display: flex;
    flex-direction: column;
    position: relative;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 0 12px 24px;
    --wails-draggable: drag;
  }

  .brand-name {
    font-size: 17px;
    font-weight: 600;
    letter-spacing: -0.01em;
    color: var(--text);
  }

  .nav-list {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .nav-pill {
    position: absolute;
    left: 0;
    right: 0;
    top: 0;
    border-radius: 8px;
    background: var(--surface-0);
    transition: transform var(--dur-base) var(--ease-out);
    pointer-events: none;
    z-index: 0;
  }

  .nav-item {
    all: unset;
    box-sizing: border-box;
    position: relative;
    z-index: 1;
    cursor: pointer;
    padding: 9px 12px;
    border-radius: 8px;
    font-size: 14px;
    font-weight: 500;
    color: var(--text-2);
    transition: color var(--dur-fast) var(--ease-standard);
  }

  .nav-item:hover {
    color: var(--text);
  }

  .nav-item.active {
    color: var(--text);
  }

  .nav-item:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .sidebar-bottom {
    margin-top: auto;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .mini-timer {
    all: unset;
    box-sizing: border-box;
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    border-radius: 10px;
    background: var(--mantle);
    border: 1px solid var(--surface-0);
    font-size: 13px;
    color: var(--text);
    transition: border-color var(--dur-micro) var(--ease-standard);
  }

  .mini-timer:hover {
    border-color: var(--surface-1);
  }

  .mini-timer:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .mini-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--accent);
    flex-shrink: 0;
  }

  .mini-timer.is-break .mini-dot {
    background: var(--ok);
  }

  .mini-timer.paused .mini-dot {
    opacity: 0.5;
  }

  .mini-mode {
    color: var(--text-2);
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .mini-time {
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    color: var(--text);
  }

  .footer {
    padding: 0 12px;
    font-size: 13px;
    color: var(--text-2);
  }

  @media (max-width: 900px) {
    .sidebar {
      width: 176px;
    }
  }

  @media (max-width: 760px) {
    .sidebar {
      width: 100%;
      flex-direction: row;
      align-items: center;
      justify-content: space-between;
      padding: 12px 16px;
      gap: 12px;
    }

    .brand {
      padding: 0;
    }

    .nav-list {
      flex-direction: row;
      gap: 4px;
    }

    .nav-pill {
      display: none;
    }

    .nav-item.active {
      background: var(--surface-0);
    }

    .sidebar-bottom {
      display: none;
    }
  }
</style>
