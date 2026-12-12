//go:build linux && cgo

package activity

/*
#cgo LDFLAGS: -lX11 -lXss
#include <X11/Xlib.h>
#include <X11/extensions/scrnsaver.h>
*/
import "C"

import (
	"time"
	"unsafe"

	"blinky/internal/core"
)

type linuxDetector struct {
	display *C.Display
}

func newX11Detector() core.ActivityDetector {
	d := C.XOpenDisplay(nil)
	return &linuxDetector{display: d}
}

func (d *linuxDetector) IsUserIdle(threshold time.Duration) (bool, error) {
	if d.display == nil {
		return false, nil
	}
	info := C.XScreenSaverAllocInfo()
	if info == nil {
		return false, nil
	}
	defer C.XFree(unsafe.Pointer(info))

	root := C.XDefaultRootWindow(d.display)
	C.XScreenSaverQueryInfo(d.display, root, info)
	idleMs := uint32(info.idle)
	return time.Duration(idleMs)*time.Millisecond >= threshold, nil
}

func (d *linuxDetector) IsInCall() (bool, error) { return false, nil }
