<script lang="ts">
  import SegmentedControl from "../components/SegmentedControl.svelte";
  import ThemeCard from "../components/ThemeCard.svelte";
  import { api } from "../lib/api";
  import { settings } from "../lib/stores";
  import {
    CATPPUCCIN_ACCENTS,
    CATPPUCCIN_FLAVOURS,
    THEME_CARDS,
    applyThemeToDocument,
  } from "../lib/themes";

  $: isCatppuccin = $settings.theme.startsWith("catppuccin");

  async function selectTheme(id: string, origin?: { x: number; y: number }) {
    const nextTheme = id === "catppuccin" ? `catppuccin-${$settings.catppuccinFlavour}` : id;
    const next = { ...$settings, theme: nextTheme };
    settings.set(next);
    applyThemeToDocument(
      next.theme,
      next.catppuccinFlavour,
      next.catppuccinAccent,
      origin,
      next.reduceMotion
    );
    await api.updateSettings(next);
  }

  async function selectFlavour(flavour: string) {
    const next = {
      ...$settings,
      theme: `catppuccin-${flavour}`,
      catppuccinFlavour: flavour,
    };
    settings.set(next);
    applyThemeToDocument(next.theme, next.catppuccinFlavour, next.catppuccinAccent);
    await api.updateSettings(next);
  }

  async function selectAccent(hex: string) {
    const next = {
      ...$settings,
      theme: `catppuccin-${$settings.catppuccinFlavour}`,
      catppuccinAccent: hex,
    };
    settings.set(next);
    applyThemeToDocument(next.theme, next.catppuccinFlavour, next.catppuccinAccent);
    await api.updateSettings(next);
  }
</script>

<div class="themes-page">
  <div class="page-head">
    <h1>Themes</h1>
  </div>

  <h2 class="group-label">Theme</h2>
  <div class="theme-grid">
    {#each THEME_CARDS as card (card.id)}
      <ThemeCard
        {card}
        selected={card.id === "catppuccin" ? isCatppuccin : $settings.theme === card.id}
        onSelect={selectTheme}
      />
    {/each}
  </div>

  <h2 class="group-label">Catppuccin</h2>
  <div class="group-card">
    <div class="row">
      <span class="row-label">Flavor</span>
      <SegmentedControl
        ariaLabel="Catppuccin flavor"
        options={CATPPUCCIN_FLAVOURS}
        value={$settings.catppuccinFlavour}
        onChange={selectFlavour}
      />
    </div>
    <div class="row border-top">
      <span class="row-label">Accent colour</span>
      <span class="accent-dots">
        {#each CATPPUCCIN_ACCENTS as acc (acc.hex)}
          <button
            type="button"
            class="accent-dot"
            class:selected={$settings.catppuccinAccent.toUpperCase() === acc.hex.toUpperCase() && isCatppuccin}
            style="background: {acc.hex}; --dot-color: {acc.hex};"
            aria-label="Accent {acc.name}"
            aria-pressed={$settings.catppuccinAccent.toUpperCase() === acc.hex.toUpperCase() && isCatppuccin}
            on:click={() => selectAccent(acc.hex)}
          ></button>
        {/each}
      </span>
    </div>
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

  .group-label {
    margin: 0 0 8px 4px;
    font-size: 13px;
    font-weight: 600;
    color: var(--text-2);
  }

  .theme-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 12px;
    margin-bottom: 22px;
  }

  @media (max-width: 820px) {
    .theme-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  @media (max-width: 560px) {
    .theme-grid {
      grid-template-columns: 1fr;
    }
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
    flex-wrap: wrap;
    gap: 10px;
    min-height: 48px;
    padding: 6px 16px;
  }

  .row.border-top {
    border-top: 1px solid var(--surface-0);
  }

  .row-label {
    font-size: 14px;
  }

  .accent-dots {
    display: flex;
    gap: 14px;
  }

  .accent-dot {
    all: unset;
    cursor: pointer;
    width: 28px;
    height: 28px;
    border-radius: 50%;
    transition: transform var(--dur-micro) var(--ease-out);
  }

  .accent-dot.selected {
    outline: 2px solid var(--dot-color);
    outline-offset: 3px;
  }

  .accent-dot:active {
    transform: scale(0.92);
  }

  .accent-dot:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 3px;
  }
</style>
