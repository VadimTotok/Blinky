package stats

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const minDailyBreaks = 4

type DailyStats struct {
	Date            string         `json:"date"`
	BreaksTaken     int            `json:"breaks_taken"`
	BreaksSkipped   int            `json:"breaks_skipped"`
	BreaksSnoozed   int            `json:"breaks_snoozed"`
	WorkSeconds     int            `json:"work_seconds"`
	BreakSeconds    int            `json:"break_seconds"`
	LongestSession  int            `json:"longest_session_seconds"`
	CurrentSession  int            `json:"current_session_seconds"`
	SkippedByHour   map[string]int `json:"skipped_by_hour"`
	SnoozeDurations []int          `json:"snooze_durations_seconds"`
}

type Data struct {
	Days          map[string]DailyStats `json:"days"`
	LongestStreak int                   `json:"longest_streak"`
}

type Tracker struct {
	mu   sync.Mutex
	file string
	data Data
}

func NewTracker() *Tracker {
	dir, _ := os.UserConfigDir()
	file := filepath.Join(dir, "blinky", "stats.json")
	t := &Tracker{file: file}
	t.load()
	return t
}

func (t *Tracker) load() {
	bytes, err := os.ReadFile(t.file)
	if err == nil {
		_ = json.Unmarshal(bytes, &t.data)
	}
	if t.data.Days == nil {
		t.data.Days = make(map[string]DailyStats)
	}
}

func (t *Tracker) save() {
	_ = os.MkdirAll(filepath.Dir(t.file), 0755)
	bytes, _ := json.MarshalIndent(t.data, "", "  ")
	_ = os.WriteFile(t.file, bytes, 0644)
}

func (t *Tracker) todayKey() string {
	return time.Now().Format("2006-01-02")
}

func (t *Tracker) ensureTodayLocked() *DailyStats {
	key := t.todayKey()
	s, ok := t.data.Days[key]
	if !ok {
		s = DailyStats{Date: key, SkippedByHour: make(map[string]int)}
	}
	if s.SkippedByHour == nil {
		s.SkippedByHour = make(map[string]int)
	}
	return &s
}

func (t *Tracker) TickWork() {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.ensureTodayLocked()
	s.WorkSeconds++
	s.CurrentSession++
	if s.CurrentSession > s.LongestSession {
		s.LongestSession = s.CurrentSession
	}
	t.data.Days[s.Date] = *s
	t.save()
}

func (t *Tracker) TickBreak() {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.ensureTodayLocked()
	s.BreakSeconds++
	t.data.Days[s.Date] = *s
	t.save()
}

func (t *Tracker) RecordBreakComplete() {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.ensureTodayLocked()
	s.BreaksTaken++
	s.CurrentSession = 0
	t.data.Days[s.Date] = *s
	t.updateStreakLocked()
	t.save()
}

func (t *Tracker) RecordBreakSkipped() {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.ensureTodayLocked()
	s.BreaksSkipped++
	hour := fmt.Sprintf("%02d", time.Now().Hour())
	s.SkippedByHour[hour]++
	s.CurrentSession = 0
	t.data.Days[s.Date] = *s
	t.save()
}

func (t *Tracker) RecordSnooze(d time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.ensureTodayLocked()
	s.BreaksSnoozed++
	s.SnoozeDurations = append(s.SnoozeDurations, int(d.Seconds()))
	t.data.Days[s.Date] = *s
	t.save()
}

func (t *Tracker) currentStreakLocked() int {
	streak := 0
	day := time.Now()
	for {
		key := day.Format("2006-01-02")
		s, ok := t.data.Days[key]
		if !ok || s.BreaksTaken < minDailyBreaks {
			break
		}
		streak++
		day = day.AddDate(0, 0, -1)
	}
	return streak
}

func (t *Tracker) updateStreakLocked() {
	if s := t.currentStreakLocked(); s > t.data.LongestStreak {
		t.data.LongestStreak = s
	}
}

func (t *Tracker) GetToday() DailyStats {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.data.Days[t.todayKey()]
}

func (t *Tracker) GetSummary() map[string]interface{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.ensureTodayLocked()

	total := s.BreaksTaken + s.BreaksSkipped
	compliance := 100
	if total > 0 {
		compliance = s.BreaksTaken * 100 / total
	}

	avgSnooze := 0
	if len(s.SnoozeDurations) > 0 {
		sum := 0
		for _, d := range s.SnoozeDurations {
			sum += d
		}
		avgSnooze = sum / len(s.SnoozeDurations)
	}

	skipped := make(map[string]int, 24)
	for h := 0; h < 24; h++ {
		key := fmt.Sprintf("%02d", h)
		skipped[key] = s.SkippedByHour[key]
	}

	return map[string]interface{}{
		"breaksTaken":    s.BreaksTaken,
		"breaksSkipped":  s.BreaksSkipped,
		"breaksSnoozed":  s.BreaksSnoozed,
		"compliance":     compliance,
		"workSeconds":    s.WorkSeconds,
		"breakSeconds":   s.BreakSeconds,
		"longestSession": s.LongestSession,
		"currentSession": s.CurrentSession,
		"skippedByHour":  skipped,
		"avgSnooze":      avgSnooze,
		"streak":         t.currentStreakLocked(),
		"longestStreak":  t.data.LongestStreak,
	}
}
