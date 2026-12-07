import { derived, get, writable } from "svelte/store";
import { api, onWailsEvent } from "./api";
import { playCompletionChime } from "./sound";
import { applyThemeToDocument } from "./themes";
import type { ScreenId, Settings, StatsRange, StatsResponse, Task, TimerMode, TimerState } from "./types";

export const screen = writable<ScreenId>("focus");

export const timerState = writable<TimerState>({
  mode: "focus",
  state: "idle",
  endsAt: 0,
  remainingWhenPaused: 25 * 60 * 1000,
  durationMs: 25 * 60 * 1000,
  sessionIndex: 0,
  sessionsPerCycle: 4,
  activeTaskId: 0,
  todayFocusSec: 0,
});

export const tasks = writable<Task[]>([]);

export const settings = writable<Settings>({
  focusMinutes: 25,
  shortBreakMinutes: 5,
  longBreakMinutes: 15,
  sessionsBeforeLongBreak: 4,
  autoStartBreaks: true,
  autoStartFocus: false,
  playSound: true,
  desktopNotification: true,
  animationSpeed: 1,
  reduceMotion: false,
  theme: "catppuccin-mocha",
  catppuccinFlavour: "mocha",
  catppuccinAccent: "#CBA6F7",
  fontFamily: "Inter",
});

export const systemFonts = writable<string[]>(["Inter"]);

export const statsRange = writable<StatsRange>("week");
export const stats = writable<StatsResponse>({
  todaySec: 0,
  weekSec: 0,
  monthSec: 0,
  allTimeSec: 0,
  streakDays: 0,
  bars: [],
  heatmap: [],
});

export const completionPulseToken = writable<number>(0);
export const timerAnnouncement = writable<string>("");
export const toastMessage = writable<{ title: string; body: string } | null>(null);
let toastTimer: ReturnType<typeof setTimeout> | undefined;

// Derived live remaining time in ms, updated per animation frame when running
export const remainingMs = writable<number>(25 * 60 * 1000);

export const progress = derived([remainingMs, timerState], ([$rem, $t]) => {
  if ($t.durationMs <= 0) return 0;
  const elapsed = $t.durationMs - $rem;
  return Math.min(1, Math.max(0, elapsed / $t.durationMs));
});

export const activeTask = derived([tasks, timerState], ([$tasks, $t]) => {
  if ($t.activeTaskId > 0) {
    const found = $tasks.find((task) => task.id === $t.activeTaskId);
    if (found) return found;
  }
  return $tasks.find((task) => !task.done) ?? null;
});

export function formatDurationCompact(totalSec: number): string {
  const mins = Math.floor(totalSec / 60);
  const h = Math.floor(mins / 60);
  const m = mins % 60;
  if (h === 0) return `${m}m`;
  return `${h}h ${String(m).padStart(2, "0")}m`;
}

export function formatTimerMMSS(ms: number): string {
  const totalSec = Math.max(0, Math.ceil(ms / 1000));
  const m = Math.floor(totalSec / 60);
  const s = totalSec % 60;
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

export function applyMotionSettings(s: Settings): void {
  const root = document.documentElement;
  root.style.setProperty("--speed", String(s.animationSpeed || 1));
  if (s.reduceMotion) {
    root.setAttribute("data-reduced-motion", "true");
  } else {
    root.removeAttribute("data-reduced-motion");
  }
  const font = (s.fontFamily || "Inter").replace(/"/g, '\\"');
  root.style.setProperty("--font-family", `"${font}"`);
}

let rafId = 0;

function syncRemainingOnce(): void {
  const t = get(timerState);
  if (t.state === "running" && t.endsAt > 0) {
    remainingMs.set(Math.max(0, t.endsAt - Date.now()));
  } else {
    remainingMs.set(Math.max(0, t.remainingWhenPaused));
  }
}

function tickFrame(): void {
  const t = get(timerState);
  if (t.state === "running" && t.endsAt > 0) {
    remainingMs.set(Math.max(0, t.endsAt - Date.now()));
    rafId = requestAnimationFrame(tickFrame);
  } else {
    rafId = 0;
  }
}

function updateTimerLoop(t: TimerState): void {
  timerState.set(t);
  syncRemainingOnce();
  if (t.state === "running" && t.endsAt > 0) {
    if (!rafId) {
      rafId = requestAnimationFrame(tickFrame);
    }
  } else if (rafId) {
    cancelAnimationFrame(rafId);
    rafId = 0;
  }
}

export async function initApp(): Promise<() => void> {
  const [st, ts, sett, stat, fonts] = await Promise.all([
    api.getTimerState(),
    api.listTasks(),
    api.getSettings(),
    api.getStats(get(statsRange)),
    api.listSystemFonts(),
  ]);

  systemFonts.set(fonts);
  settings.set(sett);
  applyMotionSettings(sett);
  applyThemeToDocument(sett.theme, sett.catppuccinFlavour, sett.catppuccinAccent);
  tasks.set(ts);
  stats.set(stat);
  updateTimerLoop(st);

  // If no active task set and there's an open task, select the first open task
  if (st.activeTaskId === 0) {
    const firstOpen = ts.find((t) => !t.done);
    if (firstOpen) {
      const updated = await api.setActiveTask(firstOpen.id);
      updateTimerLoop(updated);
    }
  }

  const unsubs = [
    onWailsEvent<TimerState>("timer:state", (next) => {
      updateTimerLoop(next);
    }),
    onWailsEvent<{ completedMode: TimerMode; nextMode: TimerMode; playSound: boolean }>(
      "timer:completed",
      (ev) => {
        completionPulseToken.update((n) => n + 1);
        if (ev.playSound) {
          playCompletionChime();
        }
        const isFocus = ev.completedMode === "focus";
        const title = isFocus ? "Focus session complete" : "Break complete";
        const body = isFocus
          ? ev.nextMode === "long_break"
            ? "Time for a long break."
            : "Time for a short break."
          : "Ready to focus?";
        timerAnnouncement.set(`${title}. ${body}`);
        toastMessage.set({ title, body });
        if (toastTimer) clearTimeout(toastTimer);
        toastTimer = setTimeout(() => toastMessage.set(null), 4500);
      }
    ),
    onWailsEvent("tasks:updated", async () => {
      tasks.set(await api.listTasks());
    }),
    onWailsEvent("stats:updated", async () => {
      stats.set(await api.getStats(get(statsRange)));
    }),
    onWailsEvent<Settings>("settings:updated", (s) => {
      settings.set(s);
      applyMotionSettings(s);
    }),
  ];

  // Re-sync immediately when window regains visibility (e.g. after sleep)
  const onVis = () => {
    if (document.visibilityState === "visible") {
      void api.getTimerState().then(updateTimerLoop);
    }
  };
  document.addEventListener("visibilitychange", onVis);

  return () => {
    if (rafId) cancelAnimationFrame(rafId);
    document.removeEventListener("visibilitychange", onVis);
    unsubs.forEach((u) => u());
  };
}

export async function toggleStartPause(): Promise<void> {
  const t = get(timerState);
  if (t.state === "running") {
    const next = await api.pauseTimer();
    updateTimerLoop(next);
    timerAnnouncement.set(`Timer paused at ${formatTimerMMSS(next.remainingWhenPaused)}.`);
  } else {
    const next = await api.startTimer();
    updateTimerLoop(next);
    timerAnnouncement.set(`Timer started, ${formatTimerMMSS(next.remainingWhenPaused)} remaining.`);
  }
}

export async function resetTimer(): Promise<void> {
  const next = await api.resetTimer();
  updateTimerLoop(next);
  timerAnnouncement.set(`Timer reset to ${formatTimerMMSS(next.remainingWhenPaused)}.`);
}

export async function skipTimer(): Promise<void> {
  const next = await api.skipTimer();
  updateTimerLoop(next);
}

export async function setTimerMode(mode: TimerMode): Promise<void> {
  const next = await api.setMode(mode);
  updateTimerLoop(next);
}

export async function selectTask(taskId: number): Promise<void> {
  const next = await api.setActiveTask(taskId);
  updateTimerLoop(next);
}

export async function refreshStats(range: StatsRange): Promise<void> {
  statsRange.set(range);
  stats.set(await api.getStats(range));
}
