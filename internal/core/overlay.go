package core

import "time"

type OverlayManager interface {
	ShowBreak(duration time.Duration) error
	HideBreak() error
	UpdateRemaining(d time.Duration) error
}
