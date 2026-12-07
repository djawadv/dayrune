<script lang="ts">
  import ThemeCard from "../components/ThemeCard.svelte";
  import { api } from "../lib/api";
  import { settings } from "../lib/stores";
  import { THEME_CARDS, applyThemeToDocument } from "../lib/themes";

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
</style>
