//go:build !linux

package wm

func ForceFocusAndFullscreen(title, appID string) error {
	return nil
}
