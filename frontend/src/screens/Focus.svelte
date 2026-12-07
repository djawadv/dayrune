<script lang="ts">
  import { onMount } from "svelte";
  import { flip } from "svelte/animate";
  import { fly } from "svelte/transition";
  import AddTaskBar from "../components/AddTaskBar.svelte";
  import Digits from "../components/Digits.svelte";
  import Ring from "../components/Ring.svelte";
  import SegmentedControl from "../components/SegmentedControl.svelte";
  import SessionDots from "../components/SessionDots.svelte";
  import TaskRow from "../components/TaskRow.svelte";
  import { api } from "../lib/api";
  import {
    activeTask,
    completionPulseToken,
    formatTimerMMSS,
    progress,
    remainingMs,
    resetTimer,
    selectTask,
    setTimerMode,
    settings,
    skipTimer,
    tasks,
    timerState,
    toggleStartPause,
  } from "../lib/stores";
  import type { TimerMode } from "../lib/types";

  const modeOptions = [
    { id: "focus", label: "Pomodoro" },
    { id: "short_break", label: "Short break" },
    { id: "long_break", label: "Long break" },
  ];

  let addBar: AddTaskBar;

  export function focusAddTask() {
    addBar?.focusInput();
  }

  onMount(() => {
    if ($tasks.length === 0) {
      addBar?.focusInput();
    }
  });

  $: timeText = formatTimerMMSS($remainingMs);
  $: isRunning = $timerState.state === "running";
  $: doneCount = $tasks.filter((t) => t.done).length;
  $: centerLabel =
    $timerState.mode === "focus"
      ? $activeTask?.title ?? ""
      : $timerState.mode === "short_break"
        ? "Short break"
        : "Long break";

  $: flipDuration = $settings.reduceMotion ? 0 : Math.round(320 / ($settings.animationSpeed || 1));

  async function handleAddTask(title: string) {
    const created = await api.addTask(title, 1);
    tasks.set(await api.listTasks());
    if ($timerState.activeTaskId === 0) {
      await selectTask(created.id);
    }
  }

  async function handleToggleTask(id: number) {
    await api.toggleTask(id);
    tasks.set(await api.listTasks());
  }

  async function handleRenameTask(id: number, title: string) {
    await api.renameTask(id, title);
    tasks.set(await api.listTasks());
  }

  async function handleDeleteTask(id: number) {
    await api.deleteTask(id);
    tasks.set(await api.listTasks());
  }
</script>

<div class="focus-layout">
  <section aria-label="Timer" class="timer-col">
    <SegmentedControl
      ariaLabel="Timer mode"
      options={modeOptions}
      value={$timerState.mode}
      onChange={(id) => setTimerMode(id as TimerMode)}
    />

    <Ring
      progress={$progress}
      mode={$timerState.mode}
      runState={$timerState.state}
      pulseToken={$completionPulseToken}
      taskLabel={centerLabel}
    >
      <Digits {timeText} />
    </Ring>

    <SessionDots
      sessionIndex={$timerState.sessionIndex}
      total={$timerState.sessionsPerCycle}
      progress={$timerState.mode === "focus" ? $progress : 0}
    />

    <div class="transport">
      <button type="button" class="btn-sm" aria-label="Reset" on:click={resetTimer}>
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5" />
        </svg>
      </button>

      <button
        type="button"
        class="btn-lg"
        aria-label={isRunning ? "Pause" : "Start"}
        on:click={toggleStartPause}
      >
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          {#if isRunning}
            <path d="M9 5v14M15 5v14" />
          {:else}
            <path d="M7 5l11 7-11 7z" />
          {/if}
        </svg>
      </button>

      <button type="button" class="btn-sm" aria-label="Skip" on:click={skipTimer}>
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M5 5l9 7-9 7zM19 5v14" />
        </svg>
      </button>
    </div>
  </section>

  <section aria-label="Tasks" class="tasks-col">
    <div class="tasks-head">
      <h2>Today</h2>
      {#if $tasks.length > 0}
        <span class="done-count">{doneCount} of {$tasks.length} done</span>
      {/if}
    </div>

    {#if $tasks.length === 0}
      <p class="empty-copy">Add a task below to track your focus sessions.</p>
    {:else}
      <ul class="task-list">
        {#each $tasks as task (task.id)}
          <div
            animate:flip={{ duration: flipDuration }}
            in:fly={{ y: $settings.reduceMotion ? 0 : -8, duration: $settings.reduceMotion ? 100 : 200 }}
            out:fly={{ x: $settings.reduceMotion ? 0 : 18, duration: $settings.reduceMotion ? 100 : 180 }}
          >
            <TaskRow
              {task}
              isActive={$activeTask?.id === task.id}
              onToggle={handleToggleTask}
              onSelect={selectTask}
              onRename={handleRenameTask}
              onDelete={handleDeleteTask}
            />
          </div>
        {/each}
      </ul>
    {/if}

    <AddTaskBar bind:this={addBar} onAdd={handleAddTask} />
  </section>
</div>

<style>
  .focus-layout {
    display: flex;
    gap: clamp(20px, 3vw, 32px);
    height: 100%;
    min-height: 0;
  }

  .timer-col {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: clamp(16px, 2.8vh, 24px);
  }

  .transport {
    display: flex;
    gap: 14px;
    align-items: center;
  }

  .btn-sm,
  .btn-lg {
    all: unset;
    box-sizing: border-box;
    cursor: pointer;
    border-radius: 50%;
    background: var(--surface-0);
    border: 1px solid var(--surface-0);
    color: var(--text);
    display: flex;
    align-items: center;
    justify-content: center;
    transition: transform var(--dur-micro) var(--ease-out);
  }

  .btn-sm {
    width: 44px;
    height: 44px;
  }

  .btn-lg {
    width: 64px;
    height: 64px;
  }

  .btn-sm:active,
  .btn-lg:active {
    transform: scale(0.96);
  }

  .btn-sm:focus-visible,
  .btn-lg:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .tasks-col {
    width: clamp(240px, 30vw, 300px);
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .tasks-head {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    margin-bottom: 12px;
  }

  .tasks-head h2 {
    margin: 0;
    font-size: 17px;
    font-weight: 600;
  }

  .done-count {
    font-size: 13px;
    color: var(--text-2);
  }

  .empty-copy {
    margin: 8px 0 0;
    font-size: 14px;
    color: var(--text-2);
  }

  .task-list {
    list-style: none;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    flex: 1;
    min-height: 0;
  }

  @media (max-width: 760px) {
    .focus-layout {
      flex-direction: column;
      height: auto;
    }

    .tasks-col {
      width: 100%;
      min-height: 220px;
    }
  }
</style>
