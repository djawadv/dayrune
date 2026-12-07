<script lang="ts">
  export let id: string;
  export let value: number = 1;
  export let min: number = 0.5;
  export let max: number = 2;
  export let step: number = 0.05;
  export let onChange: (val: number) => void;
</script>

<span class="slider-wrap">
  <input
    {id}
    type="range"
    {min}
    {max}
    {step}
    {value}
    class="slider"
    on:input={(e) => onChange(parseFloat(e.currentTarget.value))}
  />
  <span class="slider-val">{value.toFixed(2)}×</span>
</span>

<style>
  .slider-wrap {
    display: flex;
    align-items: center;
    gap: 14px;
  }

  .slider {
    width: 200px;
    accent-color: var(--accent);
    cursor: pointer;
  }

  .slider-val {
    font-size: 14px;
    color: var(--text-2);
    font-variant-numeric: tabular-nums;
    min-width: 44px;
    text-align: right;
  }
</style>
