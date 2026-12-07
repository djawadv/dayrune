<script lang="ts">
  import NumberField from "../components/NumberField.svelte";
  import Slider from "../components/Slider.svelte";
  import Toggle from "../components/Toggle.svelte";
  import { api } from "../lib/api";
  import { applyMotionSettings, settings, systemFonts } from "../lib/stores";
  import type { Settings } from "../lib/types";

  async function patch<K extends keyof Settings>(key: K, val: Settings[K]) {
    const next = { ...$settings, [key]: val };
    settings.set(next);
    applyMotionSettings(next);
    const saved = await api.updateSettings(next);
    settings.set(saved);
  }
</script>

<div class="settings-page">
  <div class="page-head">
    <h1>Settings</h1>
  </div>

  <h2 class="group-label">Timer</h2>
  <div class="group-card">
    <div class="row">
      <label for="nFoc">Focus length</label>
      <NumberField
        id="nFoc"
        value={$settings.focusMinutes}
        min={1}
        max={180}
        unit="min"
        onChange={(v) => patch("focusMinutes", v)}
      />
    </div>
    <div class="row border-top">
      <label for="nSho">Short break</label>
      <NumberField
        id="nSho"
        value={$settings.shortBreakMinutes}
        min={1}
        max={60}
        unit="min"
        onChange={(v) => patch("shortBreakMinutes", v)}
      />
    </div>
    <div class="row border-top">
      <label for="nLon">Long break</label>
      <NumberField
        id="nLon"
        value={$settings.longBreakMinutes}
        min={1}
        max={90}
        unit="min"
        onChange={(v) => patch("longBreakMinutes", v)}
      />
    </div>
    <div class="row border-top">
      <label for="nSes">Sessions before a long break</label>
      <NumberField
        id="nSes"
        value={$settings.sessionsBeforeLongBreak}
        min={1}
        max={12}
        unit=""
        onChange={(v) => patch("sessionsBeforeLongBreak", v)}
      />
    </div>
  </div>

  <h2 class="group-label">General</h2>
  <div class="group-card">
    <div class="row">
      <label for="gAutoBreak">Start breaks automatically</label>
      <Toggle
        id="gAutoBreak"
        checked={$settings.autoStartBreaks}
        onChange={(v) => patch("autoStartBreaks", v)}
      />
    </div>
    <div class="row border-top">
      <label for="gAutoFocus">Start focus automatically</label>
      <Toggle
        id="gAutoFocus"
        checked={$settings.autoStartFocus}
        onChange={(v) => patch("autoStartFocus", v)}
      />
    </div>
    <div class="row border-top">
      <label for="gSound">Play a sound when time is up</label>
      <Toggle
        id="gSound"
        checked={$settings.playSound}
        onChange={(v) => patch("playSound", v)}
      />
    </div>
    <div class="row border-top">
      <label for="gNotif">Desktop notification</label>
      <Toggle
        id="gNotif"
        checked={$settings.desktopNotification}
        onChange={(v) => patch("desktopNotification", v)}
      />
    </div>
    <div class="row border-top">
      <label for="gFont">Font</label>
      <select
        id="gFont"
        class="font-select"
        value={$settings.fontFamily}
        on:change={(e) => patch("fontFamily", e.currentTarget.value)}
      >
        {#each $systemFonts as font (font)}
          <option value={font}>{font === "Inter" ? "Inter (Default)" : font}</option>
        {/each}
      </select>
    </div>
  </div>

  <h2 class="group-label">Motion</h2>
  <div class="group-card">
    <div class="row">
      <label for="mSpeed">Animation speed</label>
      <Slider
        id="mSpeed"
        value={$settings.animationSpeed}
        min={0.5}
        max={2}
        step={0.05}
        onChange={(v) => patch("animationSpeed", v)}
      />
    </div>
    <div class="row border-top">
      <label for="mReduce">Reduce motion</label>
      <Toggle
        id="mReduce"
        checked={$settings.reduceMotion}
        onChange={(v) => patch("reduceMotion", v)}
      />
    </div>
  </div>
</div>

<style>
  .settings-page {
    height: 100%;
    overflow-y: auto;
    padding-right: 4px;
  }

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

  .group-label {
    margin: 0 0 8px 4px;
    font-size: 13px;
    font-weight: 600;
    color: var(--text-2);
  }

  .group-card {
    background: var(--mantle);
    border: 1px solid var(--surface-0);
    border-radius: 14px;
    margin-bottom: 22px;
  }

  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 48px;
    padding: 0 16px;
  }

  .row.border-top {
    border-top: 1px solid var(--surface-0);
  }

  .row label {
    font-size: 14px;
    cursor: pointer;
  }

  .font-select {
    min-height: 34px;
    max-width: 220px;
    padding: 0 10px;
    border-radius: 8px;
    border: 1px solid var(--surface-0);
    background: var(--base);
    color: var(--text);
    font-family: inherit;
    font-size: 14px;
    outline: none;
    cursor: pointer;
    transition: border-color var(--dur-micro) var(--ease-standard);
  }

  .font-select:focus {
    border-color: var(--accent);
  }
</style>
