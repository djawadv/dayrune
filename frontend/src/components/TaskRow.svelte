<script lang="ts">
  import Checkbox from "./Checkbox.svelte";
  import type { Task } from "../lib/types";

  export let task: Task;
  export let isActive: boolean = false;
  export let onToggle: (id: number) => void;
  export let onSelect: (id: number) => void;
  export let onRename: (id: number, title: string) => void;
  export let onDelete: (id: number) => void;

  let visualChecked = task.done;
  let editing = false;
  let editTitle = task.title;
  let inputEl: HTMLInputElement;
  let toggleTimer: ReturnType<typeof setTimeout> | undefined;
  let isToggling = false;

  $: if (!isToggling) {
    visualChecked = task.done;
  }

  function handleCheck() {
    visualChecked = !visualChecked;
    isToggling = true;
    const reduced =
      document.documentElement.getAttribute("data-reduced-motion") === "true" ||
      window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const speed =
      parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--speed") || "1") || 1;
    const delay = reduced ? 0 : 400 / speed;

    if (toggleTimer) clearTimeout(toggleTimer);
    toggleTimer = setTimeout(() => {
      toggleTimer = undefined;
      onToggle(task.id);
      setTimeout(() => {
        isToggling = false;
      }, 50);
    }, delay);
  }

  function startEdit() {
    editTitle = task.title;
    editing = true;
    setTimeout(() => inputEl?.focus(), 0);
  }

  function commitEdit() {
    if (!editing) return;
    editing = false;
    const trimmed = editTitle.trim();
    if (trimmed && trimmed !== task.title) {
      onRename(task.id, trimmed);
    }
  }
</script>

<li class="task-row" class:done={visualChecked} class:active={isActive && !visualChecked}>
  <Checkbox id="task-{task.id}" checked={visualChecked} label={task.title} onChange={handleCheck} />

  {#if editing}
    <input
      bind:this={inputEl}
      bind:value={editTitle}
      class="edit-input"
      aria-label="Rename task"
      on:blur={commitEdit}
      on:keydown={(e) => {
        if (e.key === "Enter") commitEdit();
        if (e.key === "Escape") editing = false;
      }}
    />
  {:else}
    <button
      type="button"
      class="task-title-btn"
      on:click={() => onSelect(task.id)}
      on:dblclick={startEdit}
      title="Click to focus on this task, double-click to rename"
    >
      <span class="title-text" class:struck={visualChecked}>
        {task.title}
        <span class="strike-line" aria-hidden="true"></span>
      </span>
    </button>
  {/if}

  <button
    type="button"
    class="delete-btn"
    aria-label="Delete {task.title}"
    on:click={() => onDelete(task.id)}
  >
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
      <path d="M18 6L6 18M6 6l12 12" />
    </svg>
  </button>
</li>

<style>
  .task-row {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 48px;
    border-top: 1px solid var(--surface-0);
    transition: opacity var(--dur-base) var(--ease-out);
  }

  .task-row.done {
    opacity: 0.55;
  }

  .task-title-btn {
    all: unset;
    flex: 1;
    min-width: 0;
    cursor: pointer;
    padding: 6px 0;
    font-size: 14px;
    color: var(--text);
    border-radius: 4px;
  }

  .task-row.active .task-title-btn {
    font-weight: 500;
  }

  .task-row.done .task-title-btn {
    color: var(--text-2);
  }

  .task-title-btn:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .title-text {
    position: relative;
    display: inline-block;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    vertical-align: bottom;
  }

  .strike-line {
    position: absolute;
    left: 0;
    right: 0;
    top: 52%;
    height: 1.5px;
    background: var(--text-2);
    transform: scaleX(0);
    transform-origin: left center;
    transition: transform var(--dur-fast) var(--ease-out);
    pointer-events: none;
  }

  .title-text.struck .strike-line {
    transform: scaleX(1);
  }

  .edit-input {
    flex: 1;
    min-width: 0;
    height: 30px;
    padding: 0 8px;
    border-radius: 6px;
    border: 1px solid var(--accent);
    background: var(--mantle);
    color: var(--text);
    font-family: inherit;
    font-size: 14px;
    outline: none;
  }

  .pomos {
    font-size: 13px;
    color: var(--text-2);
    font-variant-numeric: tabular-nums;
    flex-shrink: 0;
  }

  .delete-btn {
    all: unset;
    cursor: pointer;
    width: 24px;
    height: 24px;
    border-radius: 6px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-2);
    opacity: 0;
    transition:
      opacity var(--dur-micro) var(--ease-standard),
      color var(--dur-micro) var(--ease-standard),
      background-color var(--dur-micro) var(--ease-standard);
  }

  .task-row:hover .delete-btn,
  .delete-btn:focus-visible {
    opacity: 1;
  }

  .delete-btn:hover {
    color: var(--danger);
    background: var(--surface-0);
  }

  .delete-btn:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
