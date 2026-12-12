//go:build !windows && !(linux && cgo) && !(darwin && cgo)

package activity

import (
	"time"

	"blinky/internal/core"
)

type stubDetector struct{}

func New() core.ActivityDetector { return &stubDetector{} }

func (d *stubDetector) IsUserIdle(time.Duration) (bool, error) { return false, nil }
func (d *stubDetector) IsInCall() (bool, error)                { return false, nil }
