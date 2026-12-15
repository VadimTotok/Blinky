package stats

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type DailyStats struct {
	BreaksTaken   int `json:"breaks_taken"`
	BreaksSkipped int `json:"breaks_skipped"`
	WorkSeconds   int `json:"work_seconds"`
}

type Data struct {
	Days map[string]DailyStats `json:"days"`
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

func (t *Tracker) AddWorkTime(seconds int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	key := t.todayKey()
	s := t.data.Days[key]
	s.WorkSeconds += seconds
	t.data.Days[key] = s
	t.save()
}

func (t *Tracker) RecordBreak(skipped bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	key := t.todayKey()
	s := t.data.Days[key]
	if skipped {
		s.BreaksSkipped++
	} else {
		s.BreaksTaken++
	}
	t.data.Days[key] = s
	t.save()
}

func (t *Tracker) GetToday() DailyStats {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.data.Days[t.todayKey()]
}
