//go:build darwin && cgo

package activity

/*
#cgo LDFLAGS: -framework CoreGraphics
#include <CoreGraphics/CoreGraphics.h>
*/
import "C"

import (
	"time"

	"blinky/internal/core"
)

type darwinDetector struct{}

func New() core.ActivityDetector { return &darwinDetector{} }

func (d *darwinDetector) IsUserIdle(threshold time.Duration) (bool, error) {
	secs := C.CGEventSourceSecondsSinceLastEventType(
		C.kCGEventSourceStateCombinedSessionState,
		C.kCGAnyInputEventType,
	)
	idle := time.Duration(float64(secs) * float64(time.Second))
	return idle >= threshold, nil
}

func (d *darwinDetector) IsInCall() (bool, error) { return false, nil }
