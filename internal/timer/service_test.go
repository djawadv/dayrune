package timer

import (
	"path/filepath"
	"testing"
	"time"

	"dayrune/internal/db"
)

func TestStoreAndTimerLifecycle(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "cfg"))

	store, err := db.Open()
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer store.Close()

	// Add task
	task, err := store.AddTask("Write tests", 2)
	if err != nil {
		t.Fatalf("add task: %v", err)
	}
	if task.Title != "Write tests" || task.TargetPomos != 2 {
		t.Fatalf("unexpected task: %+v", task)
	}

	// Timer start / pause / resume / reset
	settings := db.DefaultSettings()
	svc := NewService(store, settings)
	svc.SetActiveTask(task.ID)

	st := svc.Start()
	if st.State != StateRunning || st.EndsAt <= 0 {
		t.Fatalf("expected running state, got %+v", st)
	}

	time.Sleep(30 * time.Millisecond)
	st = svc.Pause()
	if st.State != StatePaused || st.EndsAt != 0 || st.RemainingWhenPaused >= st.DurationMs {
		t.Fatalf("expected paused state with reduced remaining, got %+v", st)
	}

	st = svc.Resume()
	if st.State != StateRunning || st.EndsAt <= 0 {
		t.Fatalf("expected resumed running state, got %+v", st)
	}

	// Simulate sleep past endsAt
	svc.mu.Lock()
	svc.endsAt = time.Now().UnixMilli() - 1000
	svc.mu.Unlock()
	svc.checkCompletion()

	st = svc.GetState()
	if st.Mode != ModeShortBreak {
		t.Fatalf("expected short_break after focus completion, got %s", st.Mode)
	}
	if st.SessionIndex != 1 {
		t.Fatalf("expected sessionIndex 1, got %d", st.SessionIndex)
	}

	tasks, err := store.ListTasks()
	if err != nil || len(tasks) != 1 || tasks[0].CompletedPomos != 1 {
		t.Fatalf("expected task completedPomos=1, got %+v (err=%v)", tasks, err)
	}

	stats, err := store.GetStats("week")
	if err != nil || stats.TodaySec <= 0 {
		t.Fatalf("expected todaySec > 0, got %+v (err=%v)", stats, err)
	}

	// Reset stats wipes sessions and completed_pomos
	if err := store.ResetStats(); err != nil {
		t.Fatalf("reset stats: %v", err)
	}
	statsAfter, err := store.GetStats("week")
	if err != nil || statsAfter.TodaySec != 0 || statsAfter.AllTimeSec != 0 {
		t.Fatalf("expected zeroed stats after reset, got %+v (err=%v)", statsAfter, err)
	}
}
