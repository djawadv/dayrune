<script lang="ts">
  import { onDestroy } from "svelte";

  export let timeText: string;

  interface SlotItem {
    key: number;
    char: string;
    isColon: boolean;
  }

  let prevChars: string[] = [];
  let outgoing: (SlotItem | null)[] = [];
  let current: SlotItem[] = [];
  let keyCounter = 0;
  let timers: ReturnType<typeof setTimeout>[] = [];

  $: {
    const chars = timeText.split("");
    if (current.length === 0) {
      current = chars.map((ch) => ({ key: ++keyCounter, char: ch, isColon: ch === ":" }));
      outgoing = chars.map(() => null);
      prevChars = chars;
    } else {
      const nextCurrent: SlotItem[] = [];
      const nextOutgoing: (SlotItem | null)[] = [...outgoing];

      chars.forEach((ch, i) => {
        if (prevChars[i] !== ch && ch !== ":") {
          const oldItem = current[i];
          nextOutgoing[i] = oldItem;
          const idx = i;
          const tid = setTimeout(() => {
            outgoing = outgoing.map((o, j) => (j === idx && o?.key === oldItem.key ? null : o));
          }, 240);
          timers.push(tid);
          nextCurrent[i] = { key: ++keyCounter, char: ch, isColon: false };
        } else {
          nextCurrent[i] = current[i] ?? { key: ++keyCounter, char: ch, isColon: ch === ":" };
        }
      });

      current = nextCurrent;
      outgoing = nextOutgoing;
      prevChars = chars;
    }
  }

  onDestroy(() => {
    timers.forEach(clearTimeout);
  });
</script>

<div class="digits" role="timer" aria-live="off" aria-label={timeText}>
  {#each current as slot, i (i)}
    {#if slot.isColon}
      <span class="colon">:</span>
    {:else}
      <span class="slot">
        {#if outgoing[i]}
          {#key outgoing[i].key}
            <span class="digit out">{outgoing[i].char}</span>
          {/key}
        {/if}
        {#key slot.key}
          <span class="digit in">{slot.char}</span>
        {/key}
      </span>
    {/if}
  {/each}
</div>

<style>
  .digits {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 68px;
    font-weight: 600;
    letter-spacing: -0.03em;
    font-variant-numeric: tabular-nums;
    line-height: 1.05;
    color: var(--text);
  }

  .colon {
    display: inline-block;
    padding: 0 1px;
    transform: translateY(-0.04em);
  }

  .slot {
    position: relative;
    display: inline-flex;
    justify-content: center;
    width: 0.62em;
    height: 1.08em;
    overflow: hidden;
  }

  .digit {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .digit.in {
    animation: digit-in var(--dur-fast) var(--ease-out) both;
  }

  .digit.out {
    animation: digit-out var(--dur-fast) var(--ease-out) both;
  }

  @keyframes digit-in {
    from {
      transform: translateY(85%);
      opacity: 0;
    }
    to {
      transform: translateY(0);
      opacity: 1;
    }
  }

  @keyframes digit-out {
    from {
      transform: translateY(0);
      opacity: 1;
    }
    to {
      transform: translateY(-85%);
      opacity: 0;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .digit.in,
    .digit.out {
      animation: none;
    }
  }

  :global(:root[data-reduced-motion="true"]) .digit.in,
  :global(:root[data-reduced-motion="true"]) .digit.out {
    animation: none;
  }
</style>
