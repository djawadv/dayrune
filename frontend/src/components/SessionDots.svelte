<script lang="ts">
  export let sessionIndex: number = 0;
  export let total: number = 4;
  export let progress: number = 0;

  $: dots = Array.from({ length: Math.max(1, total) }, (_, i) => i);
</script>

<div class="session-dots" aria-label="Session {sessionIndex + 1} of {total}">
  {#each dots as i (i)}
    {#if i < sessionIndex}
      <span class="dot done"></span>
    {:else if i === sessionIndex}
      <span class="dot current">
        <span
          class="fill"
          style="transform: scaleX({Math.min(1, Math.max(0.08, progress))});"
        ></span>
      </span>
    {:else}
      <span class="dot upcoming"></span>
    {/if}
  {/each}
</div>

<style>
  .session-dots {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .dot {
    height: 10px;
    border-radius: 5px;
    transition:
      width var(--dur-base) var(--ease-spring),
      background-color var(--dur-fast) var(--ease-standard);
  }

  .dot.done {
    width: 10px;
    background: var(--accent);
  }

  .dot.current {
    width: 40px;
    background: var(--surface-1);
    overflow: hidden;
    position: relative;
  }

  .dot.current .fill {
    display: block;
    width: 100%;
    height: 100%;
    border-radius: 5px;
    background: var(--accent);
    transform-origin: left center;
  }

  .dot.upcoming {
    width: 10px;
    background: var(--surface-1);
  }
</style>
