export type TimerMode = "focus" | "short_break" | "long_break";
export type TimerRunState = "idle" | "running" | "paused";
export type ScreenId = "focus" | "stats" | "themes" | "settings";
export type StatsRange = "week" | "month" | "all";

export interface TimerState {
  mode: TimerMode;
  state: TimerRunState;
  endsAt: number;
  remainingWhenPaused: number;
  durationMs: number;
  sessionIndex: number;
  sessionsPerCycle: number;
  activeTaskId: number;
  todayFocusSec: number;
}

export interface Task {
  id: number;
  title: string;
  done: boolean;
  completedPomos: number;
  targetPomos: number;
  sortOrder: number;
  createdAt: string;
  doneAt?: string;
}

export interface Settings {
  focusMinutes: number;
  shortBreakMinutes: number;
  longBreakMinutes: number;
  sessionsBeforeLongBreak: number;
  autoStartBreaks: boolean;
  autoStartFocus: boolean;
  playSound: boolean;
  desktopNotification: boolean;
  animationSpeed: number;
  reduceMotion: boolean;
  theme: string;
  catppuccinFlavour: string;
  catppuccinAccent: string;
  fontFamily: string;
}

export interface BarPoint {
  label: string;
  seconds: number;
  isToday: boolean;
}

export interface HeatmapCell {
  date: string;
  seconds: number;
  level: number;
}

export interface StatsResponse {
  todaySec: number;
  weekSec: number;
  monthSec: number;
  allTimeSec: number;
  streakDays: number;
  bars: BarPoint[];
  heatmap: HeatmapCell[];
}
