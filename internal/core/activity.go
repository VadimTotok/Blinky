package core

import "time"

type ActivityDetector interface {
	IsUserIdle(threshold time.Duration) (bool, error)
	IsInCall() (bool, error)
}
