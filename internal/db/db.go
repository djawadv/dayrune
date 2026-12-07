package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

type Task struct {
	ID             int64  `json:"id"`
	Title          string `json:"title"`
	Done           bool   `json:"done"`
	CompletedPomos int    `json:"completedPomos"`
	TargetPomos    int    `json:"targetPomos"`
	SortOrder      int    `json:"sortOrder"`
	CreatedAt      string `json:"createdAt"`
	DoneAt         string `json:"doneAt,omitempty"`
}

type Session struct {
	ID          int64  `json:"id"`
	Mode        string `json:"mode"`
	DurationSec int    `json:"durationSec"`
	TaskID      *int64 `json:"taskId,omitempty"`
	StartedAt   string `json:"startedAt"`
	EndedAt     string `json:"endedAt"`
}

type Settings struct {
	FocusMinutes            int     `json:"focusMinutes"`
	ShortBreakMinutes       int     `json:"shortBreakMinutes"`
	LongBreakMinutes        int     `json:"longBreakMinutes"`
	SessionsBeforeLongBreak int     `json:"sessionsBeforeLongBreak"`
	AutoStartBreaks         bool    `json:"autoStartBreaks"`
	AutoStartFocus          bool    `json:"autoStartFocus"`
	PlaySound               bool    `json:"playSound"`
	DesktopNotification     bool    `json:"desktopNotification"`
	AnimationSpeed          float64 `json:"animationSpeed"`
	ReduceMotion            bool    `json:"reduceMotion"`
	Theme                   string  `json:"theme"`
	CatppuccinFlavour       string  `json:"catppuccinFlavour"`
	CatppuccinAccent        string  `json:"catppuccinAccent"`
	FontFamily              string  `json:"fontFamily"`
}

type BarPoint struct {
	Label   string `json:"label"`
	Seconds int    `json:"seconds"`
	IsToday bool   `json:"isToday"`
}

type HeatmapCell struct {
	Date    string `json:"date"`
	Seconds int    `json:"seconds"`
	Level   int    `json:"level"`
}

type StatsResponse struct {
	TodaySec   int           `json:"todaySec"`
	WeekSec    int           `json:"weekSec"`
	MonthSec   int           `json:"monthSec"`
	AllTimeSec int           `json:"allTimeSec"`
	StreakDays int           `json:"streakDays"`
	Bars       []BarPoint    `json:"bars"`
	Heatmap    []HeatmapCell `json:"heatmap"`
}

type Store struct {
	conn *sql.DB
}

func DefaultSettings() Settings {
	return Settings{
		FocusMinutes:            25,
		ShortBreakMinutes:       5,
		LongBreakMinutes:        15,
		SessionsBeforeLongBreak: 4,
		AutoStartBreaks:         true,
		AutoStartFocus:          false,
		PlaySound:               true,
		DesktopNotification:     true,
		AnimationSpeed:          1.0,
		ReduceMotion:            false,
		Theme:                   "catppuccin-mocha",
		CatppuccinFlavour:       "mocha",
		CatppuccinAccent:        "#CBA6F7",
		FontFamily:              "Inter",
	}
}

func Open() (*Store, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("user config dir: %w", err)
	}
	dir := filepath.Join(cfgDir, "dayrune")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}
	dbPath := filepath.Join(dir, "dayrune.db")
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	s := &Store{conn: conn}
	if err := s.migrate(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.conn.Close()
}

func (s *Store) migrate() error {
	stmts := []string{
		`PRAGMA journal_mode=WAL;`,
		`PRAGMA foreign_keys=ON;`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			done INTEGER NOT NULL DEFAULT 0,
			completed_pomos INTEGER NOT NULL DEFAULT 0,
			target_pomos INTEGER NOT NULL DEFAULT 1,
			sort_order INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			done_at TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			mode TEXT NOT NULL,
			duration_sec INTEGER NOT NULL,
			task_id INTEGER REFERENCES tasks(id) ON DELETE SET NULL,
			started_at TEXT NOT NULL,
			ended_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_ended_at ON sessions(ended_at);`,
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
	}
	for _, q := range stmts {
		if _, err := s.conn.Exec(q); err != nil {
			return fmt.Errorf("migrate (%s): %w", q, err)
		}
	}
	return nil
}

func (s *Store) GetSettings() (Settings, error) {
	def := DefaultSettings()
	rows, err := s.conn.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return def, err
	}
	defer rows.Close()

	kv := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return def, err
		}
		kv[k] = v
	}
	if len(kv) == 0 {
		return def, nil
	}
	if raw, ok := kv["settings_json"]; ok {
		if err := json.Unmarshal([]byte(raw), &def); err != nil {
			return DefaultSettings(), nil
		}
	}
	// Clamp sane bounds
	if def.FocusMinutes < 1 {
		def.FocusMinutes = 25
	}
	if def.ShortBreakMinutes < 1 {
		def.ShortBreakMinutes = 5
	}
	if def.LongBreakMinutes < 1 {
		def.LongBreakMinutes = 15
	}
	if def.SessionsBeforeLongBreak < 1 {
		def.SessionsBeforeLongBreak = 4
	}
	if def.AnimationSpeed < 0.5 || def.AnimationSpeed > 2.0 {
		def.AnimationSpeed = 1.0
	}
	if def.Theme == "" {
		def.Theme = "catppuccin-mocha"
	}
	if def.CatppuccinFlavour == "" {
		def.CatppuccinFlavour = "mocha"
	}
	if def.CatppuccinAccent == "" {
		def.CatppuccinAccent = "#CBA6F7"
	}
	if def.FontFamily == "" {
		def.FontFamily = "Inter"
	}
	return def, nil
}

func (s *Store) SaveSettings(st Settings) (Settings, error) {
	if st.FocusMinutes < 1 {
		st.FocusMinutes = 1
	} else if st.FocusMinutes > 180 {
		st.FocusMinutes = 180
	}
	if st.ShortBreakMinutes < 1 {
		st.ShortBreakMinutes = 1
	} else if st.ShortBreakMinutes > 60 {
		st.ShortBreakMinutes = 60
	}
	if st.LongBreakMinutes < 1 {
		st.LongBreakMinutes = 1
	} else if st.LongBreakMinutes > 90 {
		st.LongBreakMinutes = 90
	}
	if st.SessionsBeforeLongBreak < 1 {
		st.SessionsBeforeLongBreak = 1
	} else if st.SessionsBeforeLongBreak > 12 {
		st.SessionsBeforeLongBreak = 12
	}
	if st.AnimationSpeed < 0.5 {
		st.AnimationSpeed = 0.5
	} else if st.AnimationSpeed > 2.0 {
		st.AnimationSpeed = 2.0
	}

	raw, err := json.Marshal(st)
	if err != nil {
		return st, err
	}
	_, err = s.conn.Exec(
		`INSERT INTO settings(key, value) VALUES('settings_json', ?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		string(raw),
	)
	return st, err
}

func (s *Store) ListTasks() ([]Task, error) {
	rows, err := s.conn.Query(`
		SELECT id, title, done, completed_pomos, target_pomos, sort_order, created_at, COALESCE(done_at, '')
		FROM tasks
		ORDER BY done ASC, sort_order ASC, id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]Task, 0)
	for rows.Next() {
		var t Task
		var doneInt int
		if err := rows.Scan(&t.ID, &t.Title, &doneInt, &t.CompletedPomos, &t.TargetPomos, &t.SortOrder, &t.CreatedAt, &t.DoneAt); err != nil {
			return nil, err
		}
		t.Done = doneInt != 0
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (s *Store) AddTask(title string, targetPomos int) (Task, error) {
	if targetPomos < 1 {
		targetPomos = 1
	}
	// Shift existing open tasks' sort_order down so new task appears at top
	if _, err := s.conn.Exec(`UPDATE tasks SET sort_order = sort_order + 1 WHERE done = 0`); err != nil {
		return Task{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.conn.Exec(
		`INSERT INTO tasks(title, done, completed_pomos, target_pomos, sort_order, created_at) VALUES(?, 0, 0, ?, 0, ?)`,
		title, targetPomos, now,
	)
	if err != nil {
		return Task{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Task{}, err
	}
	return Task{
		ID:          id,
		Title:       title,
		Done:        false,
		TargetPomos: targetPomos,
		SortOrder:   0,
		CreatedAt:   now,
	}, nil
}

func (s *Store) ToggleTask(id int64) (Task, error) {
	var t Task
	var doneInt int
	err := s.conn.QueryRow(
		`SELECT id, title, done, completed_pomos, target_pomos, sort_order, created_at, COALESCE(done_at, '') FROM tasks WHERE id = ?`,
		id,
	).Scan(&t.ID, &t.Title, &doneInt, &t.CompletedPomos, &t.TargetPomos, &t.SortOrder, &t.CreatedAt, &t.DoneAt)
	if err != nil {
		return Task{}, err
	}
	t.Done = doneInt == 0
	if t.Done {
		t.DoneAt = time.Now().UTC().Format(time.RFC3339)
		_, err = s.conn.Exec(`UPDATE tasks SET done = 1, done_at = ? WHERE id = ?`, t.DoneAt, id)
	} else {
		t.DoneAt = ""
		_, err = s.conn.Exec(`UPDATE tasks SET done = 0, done_at = NULL WHERE id = ?`, id)
	}
	return t, err
}

func (s *Store) RenameTask(id int64, title string) error {
	_, err := s.conn.Exec(`UPDATE tasks SET title = ? WHERE id = ?`, title, id)
	return err
}

func (s *Store) DeleteTask(id int64) error {
	_, err := s.conn.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	return err
}

func (s *Store) ReorderTasks(ids []int64) error {
	tx, err := s.conn.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(`UPDATE tasks SET sort_order = ? WHERE id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, id := range ids {
		if _, err := stmt.Exec(i, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) IncrementTaskPomos(id int64) error {
	_, err := s.conn.Exec(`UPDATE tasks SET completed_pomos = completed_pomos + 1 WHERE id = ?`, id)
	return err
}

func (s *Store) ResetStats() error {
	tx, err := s.conn.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM sessions`); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE tasks SET completed_pomos = 0`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RecordSession(mode string, durationSec int, taskID *int64, startedAt, endedAt time.Time) error {
	var tid any
	if taskID != nil && *taskID > 0 {
		tid = *taskID
	}
	_, err := s.conn.Exec(
		`INSERT INTO sessions(mode, duration_sec, task_id, started_at, ended_at) VALUES(?, ?, ?, ?, ?)`,
		mode, durationSec, tid, startedAt.UTC().Format(time.RFC3339), endedAt.UTC().Format(time.RFC3339),
	)
	return err
}

func (s *Store) GetTodayFocusSeconds() (int, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UTC()
	var total sql.NullInt64
	err := s.conn.QueryRow(
		`SELECT COALESCE(SUM(duration_sec), 0) FROM sessions WHERE mode = 'focus' AND ended_at >= ?`,
		startOfDay.Format(time.RFC3339),
	).Scan(&total)
	return int(total.Int64), err
}

func (s *Store) GetStats(rangeName string) (StatsResponse, error) {
	now := time.Now()
	loc := now.Location()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	// Monday-start week
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekStart := todayStart.AddDate(0, 0, -(weekday - 1))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)

	// Load all focus sessions from last 365 days (plus sum of all time)
	var resp StatsResponse
	if err := s.conn.QueryRow(`SELECT COALESCE(SUM(duration_sec), 0) FROM sessions WHERE mode = 'focus'`).Scan(&resp.AllTimeSec); err != nil {
		return resp, err
	}

	rows, err := s.conn.Query(`SELECT duration_sec, ended_at FROM sessions WHERE mode = 'focus' ORDER BY ended_at ASC`)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	dailySec := make(map[string]int)
	monthDailySec := make(map[int]int)
	monthLabels := make(map[string]int) // "2006-01" -> sec

	for rows.Next() {
		var sec int
		var endedStr string
		if err := rows.Scan(&sec, &endedStr); err != nil {
			return resp, err
		}
		t, err := time.Parse(time.RFC3339, endedStr)
		if err != nil {
			continue
		}
		localT := t.In(loc)
		dateKey := localT.Format("2006-01-02")
		dailySec[dateKey] += sec

		if !localT.Before(todayStart) {
			resp.TodaySec += sec
		}
		if !localT.Before(weekStart) {
			resp.WeekSec += sec
		}
		if !localT.Before(monthStart) {
			resp.MonthSec += sec
			monthDailySec[localT.Day()] += sec
		}
		monthLabels[localT.Format("2006-01")] += sec
	}

	// Streak: consecutive days with >0 focus ending today (or yesterday if today is 0)
	streak := 0
	checkDay := todayStart
	if dailySec[checkDay.Format("2006-01-02")] == 0 {
		checkDay = checkDay.AddDate(0, 0, -1)
	}
	for {
		if dailySec[checkDay.Format("2006-01-02")] > 0 {
			streak++
			checkDay = checkDay.AddDate(0, 0, -1)
		} else {
			break
		}
	}
	resp.StreakDays = streak

	// Bars based on rangeName
	switch rangeName {
	case "month":
		// 4-5 weeks of current month or last 4 weeks
		daysInMonth := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, loc).Day()
		curWeek := (now.Day()-1)/7 + 1
		numWeeks := (daysInMonth-1)/7 + 1
		for w := 1; w <= numWeeks; w++ {
			sum := 0
			startD := (w-1)*7 + 1
			endD := w * 7
			if endD > daysInMonth {
				endD = daysInMonth
			}
			for d := startD; d <= endD; d++ {
				sum += monthDailySec[d]
			}
			resp.Bars = append(resp.Bars, BarPoint{
				Label:   "W" + strconv.Itoa(w),
				Seconds: sum,
				IsToday: w == curWeek,
			})
		}
	case "all":
		// Last 6 months
		for i := 5; i >= 0; i-- {
			m := monthStart.AddDate(0, -i, 0)
			resp.Bars = append(resp.Bars, BarPoint{
				Label:   m.Format("Jan"),
				Seconds: monthLabels[m.Format("2006-01")],
				IsToday: i == 0,
			})
		}
	default:
		// "week": Mon..Sun
		dayNames := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
		todayKey := todayStart.Format("2006-01-02")
		for i := 0; i < 7; i++ {
			d := weekStart.AddDate(0, 0, i)
			key := d.Format("2006-01-02")
			resp.Bars = append(resp.Bars, BarPoint{
				Label:   dayNames[i],
				Seconds: dailySec[key],
				IsToday: key == todayKey,
			})
		}
	}

	// 12-week heatmap (84 days, aligned so columns are weeks Mon-Sun, ending on current week's Sunday)
	heatmapStart := weekStart.AddDate(0, 0, -11*7)
	maxDaySec := 0
	cells := make([]HeatmapCell, 0, 84)
	for i := 0; i < 84; i++ {
		d := heatmapStart.AddDate(0, 0, i)
		key := d.Format("2006-01-02")
		sec := dailySec[key]
		if sec > maxDaySec {
			maxDaySec = sec
		}
		cells = append(cells, HeatmapCell{
			Date:    key,
			Seconds: sec,
		})
	}
	for i := range cells {
		sec := cells[i].Seconds
		if sec == 0 {
			cells[i].Level = 0
		} else if maxDaySec > 0 {
			ratio := float64(sec) / float64(maxDaySec)
			switch {
			case ratio >= 0.75:
				cells[i].Level = 4
			case ratio >= 0.50:
				cells[i].Level = 3
			case ratio >= 0.25:
				cells[i].Level = 2
			default:
				cells[i].Level = 1
			}
		}
	}
	resp.Heatmap = cells

	return resp, nil
}
