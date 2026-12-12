//go:build windows

package activity

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"blinky/internal/core"
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procGetLastInputInfo = user32.NewProc("GetLastInputInfo")
	procGetTickCount     = kernel32.NewProc("GetTickCount")
)

type windowsDetector struct{}

func New() core.ActivityDetector { return &windowsDetector{} }

func (d *windowsDetector) IsUserIdle(threshold time.Duration) (bool, error) {
	var info struct {
		cbSize uint32
		dwTime uint32
	}
	info.cbSize = uint32(unsafe.Sizeof(info))
	ret, _, err := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info)))
	if ret == 0 {
		return false, err
	}
	tickCount, _, _ := procGetTickCount.Call()
	idleMillis := uint32(tickCount) - info.dwTime
	return time.Duration(idleMillis)*time.Millisecond >= threshold, nil
}

func (d *windowsDetector) IsInCall() (bool, error) { return false, nil }
