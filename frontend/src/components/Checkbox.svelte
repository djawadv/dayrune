<script lang="ts">
  export let id: string;
  export let checked: boolean = false;
  export let label: string = "";
  export let onChange: () => void;
</script>

<span class="ck-wrap">
  <input
    {id}
    type="checkbox"
    class="ck-input"
    {checked}
    aria-label={label}
    on:change={onChange}
  />
  <span class="ck-box" class:checked aria-hidden="true">
    <span class="ck-fill"></span>
    <svg class="ck-mark" viewBox="0 0 12 10" fill="none">
      <path
        d="M2 5.2L4.6 7.8L10 2.2"
        stroke="var(--base)"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
  </span>
</span>

<style>
  .ck-wrap {
    position: relative;
    width: 20px;
    height: 20px;
    flex: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .ck-input {
    position: absolute;
    top: -8px;
    left: -8px;
    width: 36px;
    height: 36px;
    margin: 0;
    opacity: 0;
    cursor: pointer;
    z-index: 2;
  }

  .ck-box {
    position: relative;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    border: 2px solid var(--surface-2);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    transition: border-color var(--dur-fast) var(--ease-standard);
    pointer-events: none;
  }

  .ck-box.checked {
    border-color: var(--accent);
  }

  .ck-fill {
    position: absolute;
    inset: -2px;
    border-radius: 50%;
    background: var(--accent);
    transform: scale(0);
    transition: transform var(--dur-fast) var(--ease-spring);
  }

  .ck-box.checked .ck-fill {
    transform: scale(1);
  }

  .ck-mark {
    position: relative;
    z-index: 1;
    width: 12px;
    height: 10px;
  }

  .ck-mark path {
    stroke-dasharray: 14;
    stroke-dashoffset: 14;
    transition: stroke-dashoffset calc(160ms / var(--speed)) var(--ease-out);
  }

  .ck-box.checked .ck-mark path {
    stroke-dashoffset: 0;
    transition-delay: calc(60ms / var(--speed));
  }

  .ck-input:focus-visible + .ck-box {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
