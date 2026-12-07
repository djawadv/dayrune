import type { Settings, StatsRange, StatsResponse, Task, TimerMode, TimerState } from "./types";

interface WailsApp {
  GetTimerState(): Promise<TimerState>;
  StartTimer(): Promise<TimerState>;
  PauseTimer(): Promise<TimerState>;
  ResumeTimer(): Promise<TimerState>;
  ResetTimer(): Promise<TimerState>;
  SkipTimer(): Promise<TimerState>;
  SetMode(mode: string): Promise<TimerState>;
  SetActiveTask(taskId: number): Promise<TimerState>;
  ListTasks(): Promise<Task[]>;
  AddTask(title: string, targetPomos: number): Promise<Task>;
  ToggleTask(id: number): Promise<Task>;
  RenameTask(id: number, title: string): Promise<void>;
  DeleteTask(id: number): Promise<void>;
  ReorderTasks(ids: number[]): Promise<void>;
  GetSettings(): Promise<Settings>;
  UpdateSettings(s: Settings): Promise<Settings>;
  GetStats(rangeName: string): Promise<StatsResponse>;
  ResetStats(): Promise<void>;
  ListSystemFonts(): Promise<string[]>;
  StopSound(): Promise<void>;
}

declare global {
  interface Window {
    go?: {
      main?: {
        App?: WailsApp;
      };
    };
    runtime?: {
      EventsOn(eventName: string, callback: (...data: unknown[]) => void): () => void;
    };
  }
}

function wailsApp(): WailsApp | undefined {
  return window.go?.main?.App;
}

export function onWailsEvent<T = unknown>(
  eventName: string,
  handler: (payload: T) => void
): () => void {
  if (window.runtime?.EventsOn) {
    return window.runtime.EventsOn(eventName, (data: unknown) => {
      handler(data as T);
    });
  }
  return () => {};
}

// LocalStorage fallback when running outside Wails (e.g. Vite browser preview)
const DEFAULT_SETTINGS: Settings = {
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
};

const lsGet = <T>(k: string, fallback: T): T => {
  try {
    const raw = localStorage.getItem(k);
    return raw ? (JSON.parse(raw) as T) : fallback;
  } catch {
    return fallback;
  }
};

const lsSet = (k: string, v: unknown) => {
  try {
    localStorage.setItem(k, JSON.stringify(v));
  } catch {
    // ignore
  }
};

let mockTimer: TimerState = {
  mode: "focus",
  state: "idle",
  endsAt: 0,
  remainingWhenPaused: 25 * 60 * 1000,
  durationMs: 25 * 60 * 1000,
  sessionIndex: 0,
  sessionsPerCycle: 4,
  activeTaskId: 0,
  todayFocusSec: 0,
};

export const api = {
  async getTimerState(): Promise<TimerState> {
    const app = wailsApp();
    if (app) return app.GetTimerState();
    return { ...mockTimer };
  },
  async startTimer(): Promise<TimerState> {
    const app = wailsApp();
    if (app) return app.StartTimer();
    mockTimer = {
      ...mockTimer,
      state: "running",
      endsAt: Date.now() + mockTimer.remainingWhenPaused,
    };
    return { ...mockTimer };
  },
  async pauseTimer(): Promise<TimerState> {
    const app = wailsApp();
    if (app) return app.PauseTimer();
    mockTimer = {
      ...mockTimer,
      state: "paused",
      remainingWhenPaused: Math.max(0, mockTimer.endsAt - Date.now()),
      endsAt: 0,
    };
    return { ...mockTimer };
  },
  async resumeTimer(): Promise<TimerState> {
    const app = wailsApp();
    if (app) return app.ResumeTimer();
    return this.startTimer();
  },
  async resetTimer(): Promise<TimerState> {
    const app = wailsApp();
    if (app) return app.ResetTimer();
    mockTimer = {
      ...mockTimer,
      state: "idle",
      endsAt: 0,
      remainingWhenPaused: mockTimer.durationMs,
    };
    return { ...mockTimer };
  },
  async skipTimer(): Promise<TimerState> {
    const app = wailsApp();
    if (app) return app.SkipTimer();
    const s = lsGet("dayrune_settings", DEFAULT_SETTINGS);
    let nextMode: TimerMode = "focus";
    let sessionIndex = mockTimer.sessionIndex;
    if (mockTimer.mode === "focus") {
      sessionIndex++;
      if (sessionIndex >= s.sessionsBeforeLongBreak) {
        sessionIndex = 0;
        nextMode = "long_break";
      } else {
        nextMode = "short_break";
      }
    }
    const mins =
      nextMode === "short_break"
        ? s.shortBreakMinutes
        : nextMode === "long_break"
          ? s.longBreakMinutes
          : s.focusMinutes;
    const dur = mins * 60 * 1000;
    mockTimer = {
      ...mockTimer,
      mode: nextMode,
      state: "idle",
      endsAt: 0,
      durationMs: dur,
      remainingWhenPaused: dur,
      sessionIndex,
    };
    return { ...mockTimer };
  },
  async setMode(mode: TimerMode): Promise<TimerState> {
    const app = wailsApp();
    if (app) return app.SetMode(mode);
    const s = lsGet("dayrune_settings", DEFAULT_SETTINGS);
    const mins =
      mode === "short_break"
        ? s.shortBreakMinutes
        : mode === "long_break"
          ? s.longBreakMinutes
          : s.focusMinutes;
    const dur = mins * 60 * 1000;
    mockTimer = {
      ...mockTimer,
      mode,
      state: "idle",
      endsAt: 0,
      durationMs: dur,
      remainingWhenPaused: dur,
    };
    return { ...mockTimer };
  },
  async setActiveTask(taskId: number): Promise<TimerState> {
    const app = wailsApp();
    if (app) return app.SetActiveTask(taskId);
    mockTimer = { ...mockTimer, activeTaskId: taskId };
    return { ...mockTimer };
  },
  async listTasks(): Promise<Task[]> {
    const app = wailsApp();
    if (app) return (await app.ListTasks()) ?? [];
    return lsGet<Task[]>("dayrune_tasks", []);
  },
  async addTask(title: string, targetPomos = 1): Promise<Task> {
    const app = wailsApp();
    if (app) return app.AddTask(title, targetPomos);
    const list = lsGet<Task[]>("dayrune_tasks", []);
    const task: Task = {
      id: Date.now(),
      title,
      done: false,
      completedPomos: 0,
      targetPomos,
      sortOrder: 0,
      createdAt: new Date().toISOString(),
    };
    lsSet("dayrune_tasks", [task, ...list]);
    return task;
  },
  async toggleTask(id: number): Promise<Task> {
    const app = wailsApp();
    if (app) return app.ToggleTask(id);
    const list = lsGet<Task[]>("dayrune_tasks", []);
    const updated = list.map((t) => (t.id === id ? { ...t, done: !t.done } : t));
    updated.sort((a, b) => Number(a.done) - Number(b.done));
    lsSet("dayrune_tasks", updated);
    return updated.find((t) => t.id === id)!;
  },
  async renameTask(id: number, title: string): Promise<void> {
    const app = wailsApp();
    if (app) return app.RenameTask(id, title);
    const list = lsGet<Task[]>("dayrune_tasks", []);
    lsSet(
      "dayrune_tasks",
      list.map((t) => (t.id === id ? { ...t, title } : t))
    );
  },
  async deleteTask(id: number): Promise<void> {
    const app = wailsApp();
    if (app) return app.DeleteTask(id);
    const list = lsGet<Task[]>("dayrune_tasks", []);
    lsSet(
      "dayrune_tasks",
      list.filter((t) => t.id !== id)
    );
  },
  async reorderTasks(ids: number[]): Promise<void> {
    const app = wailsApp();
    if (app) return app.ReorderTasks(ids);
  },
  async getSettings(): Promise<Settings> {
    const app = wailsApp();
    if (app) return app.GetSettings();
    return lsGet("dayrune_settings", DEFAULT_SETTINGS);
  },
  async updateSettings(s: Settings): Promise<Settings> {
    const app = wailsApp();
    if (app) return app.UpdateSettings(s);
    lsSet("dayrune_settings", s);
    return s;
  },
  async getStats(rangeName: StatsRange): Promise<StatsResponse> {
    const app = wailsApp();
    if (app) return app.GetStats(rangeName);
    const labels =
      rangeName === "month"
        ? ["W1", "W2", "W3", "W4"]
        : rangeName === "all"
          ? ["Jul", "Aug", "Sep", "Oct", "Nov", "Dec"]
          : ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
    const bars = labels.map((label, i) => ({
      label,
      seconds: 0,
      isToday: i === labels.length - 1,
    }));
    const heatmap = Array.from({ length: 84 }, (_, i) => ({
      date: `day-${i}`,
      seconds: 0,
      level: 0,
    }));
    return {
      todaySec: 0,
      weekSec: 0,
      monthSec: 0,
      allTimeSec: 0,
      streakDays: 0,
      bars,
      heatmap,
    };
  },
  async listSystemFonts(): Promise<string[]> {
    const app = wailsApp();
    if (app) return (await app.ListSystemFonts()) ?? ["Inter"];
    return ["Inter", "OpenMono", "JetBrainsMono Nerd Font", "Noto Sans"];
  },
  async resetStats(): Promise<void> {
    const app = wailsApp();
    if (app) return app.ResetStats();
  },
  async stopSound(): Promise<void> {
    const app = wailsApp();
    if (app) return app.StopSound();
  },
};
