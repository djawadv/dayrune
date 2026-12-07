<script lang="ts">
  import { onDestroy, onMount, tick } from "svelte";
  import { fade } from "svelte/transition";

  export let id: string;
  export let options: string[] = ["Inter"];
  export let value: string = "Inter";
  export let onChange: (val: string) => void;

  let open = false;
  let triggerEl: HTMLButtonElement;
  let menuEl: HTMLDivElement;
  let menuStyle = "";

  function portal(node: HTMLElement) {
    document.body.appendChild(node);
    return {
      destroy() {
        node.remove();
      },
    };
  }

  async function toggle() {
    open = !open;
    if (open) {
      await tick();
      positionMenu();
    }
  }

  function positionMenu() {
    if (!triggerEl) return;
    const rect = triggerEl.getBoundingClientRect();
    const spaceBelow = window.innerHeight - rect.bottom - 16;
    const spaceAbove = rect.top - 16;
    const width = Math.max(rect.width, 220);
    const left = Math.min(rect.right - width, window.innerWidth - width - 16);

    if (spaceBelow < 220 && spaceAbove > spaceBelow) {
      const maxH = Math.min(240, spaceAbove);
      menuStyle = `left: ${left}px; bottom: ${window.innerHeight - rect.top + 6}px; width: ${width}px; max-height: ${maxH}px;`;
    } else {
      const maxH = Math.min(240, spaceBelow);
      menuStyle = `left: ${left}px; top: ${rect.bottom + 6}px; width: ${width}px; max-height: ${maxH}px;`;
    }
  }

  function select(opt: string) {
    open = false;
    onChange(opt);
    triggerEl?.focus();
  }

  function handleWindowClick(e: MouseEvent) {
    if (!open) return;
    const target = e.target as Node;
    if (triggerEl?.contains(target) || menuEl?.contains(target)) return;
    open = false;
  }

  function handleWindowKeydown(e: KeyboardEvent) {
    if (open && e.key === "Escape") {
      e.preventDefault();
      open = false;
      triggerEl?.focus();
    }
  }

  function handleScrollOrResize() {
    if (!open) return;
    if (!triggerEl) return;
    const rect = triggerEl.getBoundingClientRect();
    // Close if trigger scrolled completely out of the visible viewport
    if (rect.bottom < 0 || rect.top > window.innerHeight) {
      open = false;
      return;
    }
    positionMenu();
  }

  onMount(() => {
    window.addEventListener("mousedown", handleWindowClick);
    window.addEventListener("keydown", handleWindowKeydown);
    window.addEventListener("scroll", handleScrollOrResize, true);
    window.addEventListener("resize", handleScrollOrResize);
  });

  onDestroy(() => {
    window.removeEventListener("mousedown", handleWindowClick);
    window.removeEventListener("keydown", handleWindowKeydown);
    window.removeEventListener("scroll", handleScrollOrResize, true);
    window.removeEventListener("resize", handleScrollOrResize);
  });
</script>

<button
  {id}
  type="button"
  bind:this={triggerEl}
  class="select-trigger"
  aria-haspopup="listbox"
  aria-expanded={open}
  on:click={toggle}
>
  <span class="trigger-text">{value === "Inter" ? "Inter (Default)" : value}</span>
  <svg
    class="chevron"
    class:rotated={open}
    width="14"
    height="14"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path d="M6 9l6 6 6-6" />
  </svg>
</button>

{#if open}
  <div
    use:portal
    bind:this={menuEl}
    class="select-menu"
    role="listbox"
    aria-labelledby={id}
    style={menuStyle}
    transition:fade={{ duration: 120 }}
  >
    {#each options as opt (opt)}
      <button
        type="button"
        role="option"
        aria-selected={value === opt}
        class="select-option"
        class:selected={value === opt}
        on:click={() => select(opt)}
      >
        <span class="opt-label">{opt === "Inter" ? "Inter (Default)" : opt}</span>
        {#if value === opt}
          <svg
            width="14"
            height="14"
            viewBox="0 0 24 24"
            fill="none"
            stroke="var(--accent)"
            stroke-width="2.5"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path d="M5 13l4 4L19 7" />
          </svg>
        {/if}
      </button>
    {/each}
  </div>
{/if}

<style>
  .select-trigger {
    all: unset;
    box-sizing: border-box;
    cursor: pointer;
    min-height: 34px;
    min-width: 170px;
    max-width: 240px;
    padding: 0 12px;
    border-radius: 8px;
    border: 1px solid var(--surface-0);
    background: var(--base);
    color: var(--text);
    font-size: 14px;
    display: inline-flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    transition: border-color var(--dur-micro) var(--ease-standard);
  }

  .select-trigger:hover {
    border-color: var(--surface-1);
  }

  .select-trigger:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .trigger-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .chevron {
    flex-shrink: 0;
    color: var(--text-2);
    transition: transform var(--dur-fast) var(--ease-out);
  }

  .chevron.rotated {
    transform: rotate(180deg);
  }

  .select-menu {
    position: fixed;
    z-index: 100;
    background: var(--mantle);
    border: 1px solid var(--surface-0);
    border-radius: 12px;
    padding: 4px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .select-option {
    all: unset;
    box-sizing: border-box;
    cursor: pointer;
    min-height: 34px;
    padding: 0 10px;
    border-radius: 8px;
    font-size: 14px;
    color: var(--text-2);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-shrink: 0;
    transition:
      background-color var(--dur-micro) var(--ease-standard),
      color var(--dur-micro) var(--ease-standard);
  }

  .select-option:hover {
    background: var(--surface-0);
    color: var(--text);
  }

  .select-option.selected {
    background: var(--surface-0);
    color: var(--text);
    font-weight: 500;
  }

  .select-option:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }

  .opt-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
