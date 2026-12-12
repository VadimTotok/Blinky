//go:build linux && cgo

package activity

import (
	"fmt"
	"os"
	"time"

	"github.com/godbus/dbus/v5"

	"blinky/internal/core"
)

const (
	mutterIdleMonitorBus  = "org.gnome.Mutter.IdleMonitor"
	mutterIdleMonitorPath = "/org/gnome/Mutter/IdleMonitor/Core"
)

type waylandDetector struct {
	conn dbus.BusObject
}

func New() core.ActivityDetector {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return newX11Detector()
	}

	conn, err := dbus.SessionBus()
	if err != nil {
		return newX11Detector()
	}
	obj := conn.Object(mutterIdleMonitorBus, dbus.ObjectPath(mutterIdleMonitorPath))
	return &waylandDetector{conn: obj}
}

func (d *waylandDetector) IsUserIdle(threshold time.Duration) (bool, error) {
	var idleMs uint64
	if err := d.conn.Call(mutterIdleMonitorBus+".GetIdletime", 0).
		Store(&idleMs); err != nil {
		return false, fmt.Errorf("GetIdletime: %w", err)
	}
	return time.Duration(idleMs)*time.Millisecond >= threshold, nil
}

func (d *waylandDetector) IsInCall() (bool, error) { return false, nil }
