//go:build linux

package wm

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func ForceFocusAndFullscreen(title, appID string) error {
	if _, err := exec.LookPath("niri"); err == nil {
		return focusAndFullscreenNiri(title, appID)
	}

	if _, err := exec.LookPath("swaymsg"); err == nil {
		_ = exec.Command("swaymsg", "[app_id="+appID+"] focus").Run()
		_ = exec.Command("swaymsg", "[app_id="+appID+"] fullscreen enable").Run()
		return nil
	}

	if _, err := exec.LookPath("hyprctl"); err == nil {
		_ = exec.Command("hyprctl", "dispatch", "focuswindow", "class:"+appID).Run()
		_ = exec.Command("hyprctl", "dispatch", "fullscreen", "1").Run()
		return nil
	}

	return fmt.Errorf("no supported compositor found")
}

func focusAndFullscreenNiri(title, appID string) error {
	var windowID int
	for i := 0; i < 5; i++ {
		out, err := exec.Command("niri", "msg", "--json", "windows").Output()
		if err == nil {
			var windows []struct {
				ID    int    `json:"id"`
				Title string `json:"title"`
				AppID string `json:"app_id"`
			}
			if err := json.Unmarshal(out, &windows); err == nil {
				for _, w := range windows {
					if strings.EqualFold(w.AppID, appID) || strings.Contains(strings.ToLower(w.Title), strings.ToLower(title)) {
						windowID = w.ID
						break
					}
				}
			}
		}
		if windowID != 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	if windowID == 0 {
		return fmt.Errorf("window not found in niri")
	}

	id := strconv.Itoa(windowID)

	_ = exec.Command("niri", "msg", "action", "focus-window", "--id", id).Run()
	_ = exec.Command("niri", "msg", "action", "fullscreen-window", "--id", id).Run()

	return nil
}
