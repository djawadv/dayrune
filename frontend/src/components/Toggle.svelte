<script lang="ts">
  export let id: string;
  export let checked: boolean = false;
  export let onChange: (checked: boolean) => void;
</script>

<input
  {id}
  type="checkbox"
  class="tg"
  {checked}
  on:change={(e) => onChange(e.currentTarget.checked)}
/>

<style>
  .tg {
    appearance: none;
    -webkit-appearance: none;
    width: 44px;
    height: 26px;
    border-radius: 13px;
    background: var(--surface-2);
    position: relative;
    margin: 0;
    cursor: pointer;
    flex-shrink: 0;
    transition: background-color var(--dur-fast) var(--ease-standard);
  }

  .tg:checked {
    background: var(--accent);
  }

  .tg::after {
    content: "";
    position: absolute;
    top: 3px;
    left: 3px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: var(--knob-color);
    transform: translateX(0);
    transition: transform var(--dur-fast) var(--ease-spring);
  }

  .tg:checked::after {
    transform: translateX(18px);
  }

  .tg:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
