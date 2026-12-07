<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import Sidebar from "./components/Sidebar.svelte";
  import {
    initApp,
    resetTimer,
    screen,
    statsRange,
    refreshStats,
    timerAnnouncement,
    timerState,
    toastMessage,
    toggleStartPause,
  } from "./lib/stores";
  import type { ScreenId } from "./lib/types";
  import Focus from "./screens/Focus.svelte";
  import Settings from "./screens/Settings.svelte";
  import Stats from "./screens/Stats.svelte";
  import Themes from "./screens/Themes.svelte";

  let focusScreenRef: Focus | undefined;
  let cleanup: (() => void) | undefined;

  function switchScreen(next: ScreenId) {
    if (next === $screen) return;
    screen.set(next);
    if (next === "stats") {
      void refreshStats($statsRange);
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    const target = e.target as HTMLElement | null;
    const tag = target?.tagName ?? "";
    if (tag === "INPUT" || tag === "TEXTAREA" || target?.isContentEditable) {
      if (e.key === "Escape") {
        target?.blur();
      }
      return;
    }

    if (e.metaKey || e.ctrlKey || e.altKey) return;

    switch (e.key) {
      case " ":
        e.preventDefault();
        void toggleStartPause();
        break;
      case "r":
      case "R":
        e.preventDefault();
        void resetTimer();
        break;
      case "n":
      case "N":
        e.preventDefault();
        if ($screen !== "focus") {
          switchScreen("focus");
          setTimeout(() => focusScreenRef?.focusAddTask(), 120);
        } else {
          focusScreenRef?.focusAddTask();
        }
        break;
      case "1":
        switchScreen("focus");
        break;
      case "2":
        switchScreen("stats");
        break;
      case "3":
        switchScreen("themes");
        break;
      case "4":
        switchScreen("settings");
        break;
    }
  }

  onMount(async () => {
    cleanup = await initApp();
  });

  onDestroy(() => {
    cleanup?.();
  });
</script>

<svelte:window on:keydown={handleKeydown} />

<div class="shell">
  <Sidebar
    activeScreen={$screen}
    todayFocusSec={$timerState.todayFocusSec}
    onSelect={switchScreen}
  />

  <main class="panel">
    {#key $screen}
      <div class="screen-wrap">
        {#if $screen === "focus"}
          <Focus bind:this={focusScreenRef} />
        {:else if $screen === "stats"}
          <Stats />
        {:else if $screen === "themes"}
          <Themes />
        {:else if $screen === "settings"}
          <Settings />
        {/if}
      </div>
    {/key}
  </main>

  <div class="sr-only" aria-live="polite" aria-atomic="true">
    {$timerAnnouncement}
  </div>

  {#if $toastMessage}
    <div class="toast" role="status">
      <div class="toast-title">{$toastMessage.title}</div>
      <div class="toast-body">{$toastMessage.body}</div>
    </div>
  {/if}
</div>

<style>
  .shell {
    width: 100vw;
    height: 100vh;
    display: flex;
    background: var(--crust);
    color: var(--text);
    overflow: hidden;
  }

  .panel {
    flex: 1;
    margin: 12px 12px 12px 0;
    background: var(--base);
    border: 1px solid var(--surface-0);
    border-radius: 16px;
    padding: clamp(20px, 2.8vw, 28px) clamp(20px, 3.2vw, 32px);
    overflow-y: auto;
    overflow-x: hidden;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .screen-wrap {
    flex: 1;
    min-height: 100%;
    animation: screen-in var(--dur-base) var(--ease-out) both;
  }

  @media (max-width: 760px) {
    .shell {
      flex-direction: column;
    }

    .panel {
      margin: 0 12px 12px 12px;
    }
  }

  .screen-wrap > :global(*) > :global(*) {
    animation: child-stagger var(--dur-base) var(--ease-out) both;
  }

  .screen-wrap > :global(*) > :global(*:nth-child(2)) {
    animation-delay: calc(30ms / var(--speed));
  }

  .screen-wrap > :global(*) > :global(*:nth-child(3)) {
    animation-delay: calc(60ms / var(--speed));
  }

  .screen-wrap > :global(*) > :global(*:nth-child(4)) {
    animation-delay: calc(90ms / var(--speed));
  }

  @keyframes screen-in {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }

  @keyframes child-stagger {
    from {
      opacity: 0;
      transform: translateY(8px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .screen-wrap > :global(*) > :global(*) {
      animation: none;
    }
  }

  :global(:root[data-reduced-motion="true"]) .screen-wrap > :global(*) > :global(*) {
    animation: none;
  }

  .sr-only {
    position: absolute;
    left: -9999px;
    width: 1px;
    height: 1px;
    overflow: hidden;
  }

  .toast {
    position: fixed;
    top: 24px;
    right: 24px;
    z-index: 200;
    background: var(--mantle);
    border: 1px solid var(--accent);
    border-radius: 12px;
    padding: 12px 16px;
    animation: child-stagger var(--dur-fast) var(--ease-out) both;
  }

  .toast-title {
    font-size: 14px;
    font-weight: 600;
    color: var(--text);
  }

  .toast-body {
    font-size: 13px;
    color: var(--text-2);
    margin-top: 2px;
  }
</style>
