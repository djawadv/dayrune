<script lang="ts">
  export let onAdd: (title: string) => void;

  let value = "";
  let inputEl: HTMLInputElement;

  export function focusInput() {
    inputEl?.focus();
  }

  function submit() {
    const trimmed = value.trim();
    if (!trimmed) return;
    onAdd(trimmed);
    value = "";
    inputEl?.focus();
  }
</script>

<form class="add-bar" on:submit|preventDefault={submit}>
  <label for="new-task-input" class="sr-only">New task</label>
  <input
    id="new-task-input"
    bind:this={inputEl}
    bind:value
    placeholder="Add a task"
    autocomplete="off"
    class="add-input"
  />
  <button type="submit" class="add-btn" aria-label="Add task">
    <svg
      width="22"
      height="22"
      viewBox="0 0 24 24"
      fill="none"
      stroke="var(--base)"
      stroke-width="2"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path d="M12 5v14M5 12h14" />
    </svg>
  </button>
</form>

<style>
  .add-bar {
    margin-top: auto;
    display: flex;
    align-items: center;
    gap: 8px;
    background: var(--mantle);
    border: 1px solid var(--surface-0);
    border-radius: 14px;
    padding: 8px 8px 8px 16px;
    transition: border-color var(--dur-micro) var(--ease-standard);
  }

  .add-bar:focus-within {
    border-color: var(--accent);
  }

  .sr-only {
    position: absolute;
    left: -9999px;
    width: 1px;
    height: 1px;
    overflow: hidden;
  }

  .add-input {
    flex: 1;
    min-width: 0;
    min-height: 36px;
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--text);
    font-family: inherit;
    font-size: 14px;
  }

  .add-input::placeholder {
    color: var(--text-2);
  }

  .add-btn {
    all: unset;
    box-sizing: border-box;
    cursor: pointer;
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    border-radius: 50%;
    background: var(--accent);
    display: flex;
    align-items: center;
    justify-content: center;
    transition: transform var(--dur-micro) var(--ease-out);
  }

  .add-btn:active {
    transform: scale(0.94);
  }

  .add-btn:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
