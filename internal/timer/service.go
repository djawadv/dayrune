package timer

import (
	"context"
	"sync"
	"time"

	"dayrune/internal/db"
	"dayrune/internal/notify"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	ModeFocus      = "focus"
	ModeShortBreak = "short_break"
	ModeLongBreak  = "long_break"

	StateIdle    = "idle"
	StateRunning = "running"
	StatePaused  = "paused"
)

type TimerState struct {
	Mode                string `json:"mode"`
	State               string `json:"state"`
	EndsAt              int64  `json:"endsAt"`
	RemainingWhenPaused int64  `json:"remainingWhenPaused"`
	DurationMs          int64  `json:"durationMs"`
	SessionIndex        int    `json:"sessionIndex"`
	SessionsPerCycle    int    `json:"sessionsPerCycle"`
	ActiveTaskID        int64  `json:"activeTaskId"`
	TodayFocusSec       int    `json:"todayFocusSec"`
}

type CompletedEvent struct {
	CompletedMode string `json:"completedMode"`
	NextMode      string `json:"nextMode"`
	PlaySound     bool   `json:"playSound"`
}

type Service struct {
	mu                  sync.Mutex
	ctx                 context.Context
	store               *db.Store
	settings            db.Settings
	mode                string
	state               string
	endsAt              int64
	remainingWhenPaused int64
	durationMs          int64
	sessionIndex        int
	activeTaskID        int64
	startedAt           time.Time
	todayFocusSec       int
	stopCh              chan struct{}
}

func NewService(store *db.Store, settings db.Settings) *Service {
	todaySec, _ := store.GetTodayFocusSeconds()
	dur := int64(settings.FocusMinutes) * 60 * 1000
	return &Service{
		store:               store,
		settings:            settings,
		mode:                ModeFocus,
		state:               StateIdle,
		remainingWhenPaused: dur,
		durationMs:          dur,
		sessionIndex:        0,
		todayFocusSec:       todaySec,
		stopCh:              make(chan struct{}),
	}
}

func (s *Service) StartLoop(ctx context.Context) {
	s.mu.Lock()
	s.ctx = ctx
	s.mu.Unlock()

	go func() {
		ticker := time.NewTicker(250 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-s.stopCh:
				return
			case <-ticker.C:
				s.checkCompletion()
			}
		}
	}()
}

func (s *Service) StopLoop() {
	close(s.stopCh)
}

func (s *Service) modeDurationMs(mode string) int64 {
	switch mode {
	case ModeShortBreak:
		return int64(s.settings.ShortBreakMinutes) * 60 * 1000
	case ModeLongBreak:
		return int64(s.settings.LongBreakMinutes) * 60 * 1000
	default:
		return int64(s.settings.FocusMinutes) * 60 * 1000
	}
}

func (s *Service) snapshotLocked() TimerState {
	return TimerState{
		Mode:                s.mode,
		State:               s.state,
		EndsAt:              s.endsAt,
		RemainingWhenPaused: s.remainingWhenPaused,
		DurationMs:          s.durationMs,
		SessionIndex:        s.sessionIndex,
		SessionsPerCycle:    s.settings.SessionsBeforeLongBreak,
		ActiveTaskID:        s.activeTaskID,
		TodayFocusSec:       s.todayFocusSec,
	}
}

func (s *Service) emitState(snap TimerState) {
	if s.ctx != nil {
		runtime.EventsEmit(s.ctx, "timer:state", snap)
	}
}

func (s *Service) GetState() TimerState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotLocked()
}

func (s *Service) Start() TimerState {
	notify.StopChimeLoop()
	s.mu.Lock()
	if s.state == StateRunning {
		snap := s.snapshotLocked()
		s.mu.Unlock()
		return snap
	}
	rem := s.remainingWhenPaused
	if rem <= 0 {
		rem = s.modeDurationMs(s.mode)
		s.durationMs = rem
	}
	now := time.Now()
	s.startedAt = now
	s.endsAt = now.UnixMilli() + rem
	s.state = StateRunning
	snap := s.snapshotLocked()
	s.mu.Unlock()

	s.emitState(snap)
	return snap
}

func (s *Service) Pause() TimerState {
	notify.StopChimeLoop()
	s.mu.Lock()
	if s.state != StateRunning {
		snap := s.snapshotLocked()
		s.mu.Unlock()
		return snap
	}
	rem := s.endsAt - time.Now().UnixMilli()
	if rem < 0 {
		rem = 0
	}
	s.remainingWhenPaused = rem
	s.endsAt = 0
	s.state = StatePaused
	snap := s.snapshotLocked()
	s.mu.Unlock()

	s.emitState(snap)
	return snap
}

func (s *Service) Resume() TimerState {
	return s.Start()
}

func (s *Service) Reset() TimerState {
	notify.StopChimeLoop()
	s.mu.Lock()
	dur := s.modeDurationMs(s.mode)
	s.state = StateIdle
	s.endsAt = 0
	s.durationMs = dur
	s.remainingWhenPaused = dur
	snap := s.snapshotLocked()
	s.mu.Unlock()

	s.emitState(snap)
	return snap
}

func (s *Service) SetMode(mode string) TimerState {
	notify.StopChimeLoop()
	s.mu.Lock()
	if mode != ModeFocus && mode != ModeShortBreak && mode != ModeLongBreak {
		mode = ModeFocus
	}
	dur := s.modeDurationMs(mode)
	s.mode = mode
	s.state = StateIdle
	s.endsAt = 0
	s.durationMs = dur
	s.remainingWhenPaused = dur
	snap := s.snapshotLocked()
	s.mu.Unlock()

	s.emitState(snap)
	return snap
}

func (s *Service) Skip() TimerState {
	notify.StopChimeLoop()
	s.mu.Lock()
	nextMode := s.advanceCycleLocked()
	dur := s.modeDurationMs(nextMode)
	s.mode = nextMode
	s.state = StateIdle
	s.endsAt = 0
	s.durationMs = dur
	s.remainingWhenPaused = dur
	snap := s.snapshotLocked()
	s.mu.Unlock()

	s.emitState(snap)
	return snap
}

func (s *Service) SetActiveTask(taskID int64) TimerState {
	s.mu.Lock()
	s.activeTaskID = taskID
	snap := s.snapshotLocked()
	s.mu.Unlock()

	s.emitState(snap)
	return snap
}

func (s *Service) UpdateSettings(st db.Settings) TimerState {
	s.mu.Lock()
	s.settings = st
	if s.state == StateIdle {
		dur := s.modeDurationMs(s.mode)
		s.durationMs = dur
		s.remainingWhenPaused = dur
	}
	snap := s.snapshotLocked()
	s.mu.Unlock()

	s.emitState(snap)
	return snap
}

func (s *Service) ResetTodayFocus() TimerState {
	s.mu.Lock()
	s.todayFocusSec = 0
	snap := s.snapshotLocked()
	s.mu.Unlock()

	s.emitState(snap)
	return snap
}

func (s *Service) advanceCycleLocked() string {
	if s.mode == ModeFocus {
		s.sessionIndex++
		if s.sessionIndex >= s.settings.SessionsBeforeLongBreak {
			s.sessionIndex = 0
			return ModeLongBreak
		}
		return ModeShortBreak
	}
	return ModeFocus
}

func (s *Service) checkCompletion() {
	s.mu.Lock()
	if s.state != StateRunning || s.endsAt <= 0 {
		s.mu.Unlock()
		return
	}
	now := time.Now()
	if now.UnixMilli() < s.endsAt {
		s.mu.Unlock()
		return
	}

	completedMode := s.mode
	durSec := int(s.durationMs / 1000)
	var taskPtr *int64
	if s.activeTaskID > 0 {
		tid := s.activeTaskID
		taskPtr = &tid
	}
	started := s.startedAt
	if started.IsZero() {
		started = now.Add(-time.Duration(durSec) * time.Second)
	}

	// Persist session
	_ = s.store.RecordSession(completedMode, durSec, taskPtr, started, now)
	if completedMode == ModeFocus {
		s.todayFocusSec += durSec
		if taskPtr != nil {
			_ = s.store.IncrementTaskPomos(*taskPtr)
		}
	}

	nextMode := s.advanceCycleLocked()
	nextDur := s.modeDurationMs(nextMode)
	s.mode = nextMode
	s.durationMs = nextDur

	shouldAutoStart := (nextMode == ModeFocus && s.settings.AutoStartFocus) ||
		(nextMode != ModeFocus && s.settings.AutoStartBreaks)

	if shouldAutoStart {
		s.state = StateRunning
		s.startedAt = now
		s.endsAt = now.UnixMilli() + nextDur
		s.remainingWhenPaused = nextDur
	} else {
		s.state = StateIdle
		s.endsAt = 0
		s.remainingWhenPaused = nextDur
	}

	playSound := s.settings.PlaySound
	sendNotif := s.settings.DesktopNotification
	snap := s.snapshotLocked()
	ctx := s.ctx
	s.mu.Unlock()

	if playSound {
		notify.StartChimeLoop()
	}
	if sendNotif {
		title := "Focus session complete"
		body := "Time for a short break."
		if nextMode == ModeLongBreak {
			body = "Time for a long break."
		} else if completedMode != ModeFocus {
			title = "Break complete"
			body = "Ready to focus?"
		}
		notify.Send(title, body)
	}

	if ctx != nil {
		runtime.EventsEmit(ctx, "timer:completed", CompletedEvent{
			CompletedMode: completedMode,
			NextMode:      nextMode,
			PlaySound:     playSound,
		})
		runtime.EventsEmit(ctx, "timer:state", snap)
		runtime.EventsEmit(ctx, "tasks:updated")
		runtime.EventsEmit(ctx, "stats:updated")
	}
}
