<script lang="ts">
  export let id: string;
  export let value: number;
  export let min: number = 1;
  export let max: number = 120;
  export let unit: string = "";
  export let onChange: (val: number) => void;

  function handleInput(e: Event) {
    const raw = parseInt((e.currentTarget as HTMLInputElement).value, 10);
    if (!Number.isNaN(raw)) {
      const clamped = Math.min(max, Math.max(min, raw));
      onChange(clamped);
    }
  }
</script>

<span class="num-wrap">
  <input
    {id}
    type="number"
    {min}
    {max}
    {value}
    class="num-input"
    on:input={handleInput}
    on:change={handleInput}
  />
  <span class="unit">{unit}</span>
</span>

<style>
  .num-wrap {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .num-input {
    width: 64px;
    min-height: 34px;
    box-sizing: border-box;
    text-align: center;
    border-radius: 8px;
    border: 1px solid var(--surface-0);
    background: var(--base);
    color: var(--text);
    font-family: inherit;
    font-size: 14px;
    font-variant-numeric: tabular-nums;
    outline: none;
    appearance: textfield;
    -moz-appearance: textfield;
    transition: border-color var(--dur-micro) var(--ease-standard);
  }

  .num-input::-webkit-inner-spin-button,
  .num-input::-webkit-outer-spin-button {
    -webkit-appearance: none;
    margin: 0;
  }

  .num-input:focus {
    border-color: var(--accent);
  }

  .unit {
    width: 30px;
    font-size: 14px;
    color: var(--text-2);
  }
</style>
