package main

import (
	"context"
	"log"

	"dayrune/internal/db"
	"dayrune/internal/fonts"
	"dayrune/internal/notify"
	"dayrune/internal/timer"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx   context.Context
	store *db.Store
	timer *timer.Service
}

func NewApp() *App {
	store, err := db.Open()
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	settings, err := store.GetSettings()
	if err != nil {
		settings = db.DefaultSettings()
	}
	return &App{
		store: store,
		timer: timer.NewService(store, settings),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.timer.StartLoop(ctx)
}

func (a *App) shutdown(ctx context.Context) {
	a.timer.StopLoop()
	if a.store != nil {
		_ = a.store.Close()
	}
}

// Timer methods

func (a *App) GetTimerState() timer.TimerState {
	return a.timer.GetState()
}

func (a *App) StartTimer() timer.TimerState {
	return a.timer.Start()
}

func (a *App) PauseTimer() timer.TimerState {
	return a.timer.Pause()
}

func (a *App) ResumeTimer() timer.TimerState {
	return a.timer.Resume()
}

func (a *App) ResetTimer() timer.TimerState {
	return a.timer.Reset()
}

func (a *App) SkipTimer() timer.TimerState {
	return a.timer.Skip()
}

func (a *App) SetMode(mode string) timer.TimerState {
	return a.timer.SetMode(mode)
}

func (a *App) SetActiveTask(taskID int64) timer.TimerState {
	return a.timer.SetActiveTask(taskID)
}

// Task methods

func (a *App) ListTasks() ([]db.Task, error) {
	return a.store.ListTasks()
}

func (a *App) AddTask(title string, targetPomos int) (db.Task, error) {
	task, err := a.store.AddTask(title, targetPomos)
	if err == nil && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "tasks:updated")
	}
	return task, err
}

func (a *App) ToggleTask(id int64) (db.Task, error) {
	task, err := a.store.ToggleTask(id)
	if err == nil && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "tasks:updated")
	}
	return task, err
}

func (a *App) RenameTask(id int64, title string) error {
	err := a.store.RenameTask(id, title)
	if err == nil && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "tasks:updated")
	}
	return err
}

func (a *App) DeleteTask(id int64) error {
	err := a.store.DeleteTask(id)
	if err == nil && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "tasks:updated")
	}
	return err
}

func (a *App) ReorderTasks(ids []int64) error {
	err := a.store.ReorderTasks(ids)
	if err == nil && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "tasks:updated")
	}
	return err
}

// Settings methods

func (a *App) GetSettings() (db.Settings, error) {
	return a.store.GetSettings()
}

func (a *App) UpdateSettings(s db.Settings) (db.Settings, error) {
	saved, err := a.store.SaveSettings(s)
	if err == nil {
		a.timer.UpdateSettings(saved)
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "settings:updated", saved)
		}
	}
	return saved, err
}

// Stats methods

func (a *App) GetStats(rangeName string) (db.StatsResponse, error) {
	return a.store.GetStats(rangeName)
}

func (a *App) ResetStats() error {
	if err := a.store.ResetStats(); err != nil {
		return err
	}
	a.timer.ResetTodayFocus()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "stats:updated")
		runtime.EventsEmit(a.ctx, "tasks:updated")
	}
	return nil
}

// Fonts & Sound

func (a *App) ListSystemFonts() []string {
	return fonts.ListSystemFonts()
}

func (a *App) StopSound() {
	notify.StopChimeLoop()
}
