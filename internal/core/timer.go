package core

import (
	"context"
	"time"
)

type State int

const (
	StateWorking State = iota
	StatePreBreak
	StateBreak
	StatePaused
)

func (s State) String() string {
	switch s {
	case StateWorking:
		return "working"
	case StatePreBreak:
		return "pre-break"
	case StateBreak:
		return "break"
	case StatePaused:
		return "paused"
	}
	return "unknown"
}

type BreakEvent struct {
	Kind     string // "complete", "skip", "snooze"
	Duration time.Duration
}

type TimerEngine interface {
	Start(ctx context.Context) error
	Pause(d time.Duration) error
	Resume() error
	Reset() error
	SkipBreak() error
	Snooze(d time.Duration) error
	ForceBreak(d time.Duration) error
	ForcePreBreak() error
	State() State
	Remaining() time.Duration
	Subscribe(ch chan<- State) (unsubscribe func())
	Events() <-chan BreakEvent
}

type Config struct {
	WorkDuration       time.Duration `yaml:"work_duration"`
	ShortBreakDuration time.Duration `yaml:"short_break_duration"`
	LongBreakDuration  time.Duration `yaml:"long_break_duration"`
	LongBreakEvery     int           `yaml:"long_break_every"`
	PreBreakDuration   time.Duration `yaml:"pre_break_duration"`
	AFKThreshold       time.Duration `yaml:"afk_threshold"`
}
