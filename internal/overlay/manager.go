package overlay

import (
	"fmt"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/application"
	"github.com/wailsapp/wails/v2/pkg/options"
)

type Manager struct {
	app     *application.App
	windows []*application.WebviewWindow
	mu      sync.Mutex
}

func NewManager(app *application.App) *Manager {
	return &Manager{app: app}
}

func (m *Manager) ShowBreak() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.windows) > 0 {
		return nil
	}

	screens, err := m.app.Screen.GetAll()
	if err != nil {
		return err
	}

	for i, s := range screens {
		w := m.app.NewWebviewWindowWithOptions(&options.WebviewWindowOptions{
			Title:            fmt.Sprintf("Blinky Break %d", i),
			Width:            s.Width,
			Height:           s.Height,
			X:                s.X,
			Y:                s.Y,
			Frameless:        true,
			AlwaysOnTop:      true,
			Fullscreen:       true,
			BackgroundColour: &options.RGBA{R: 0, G: 0, B: 0, A: 220},
			URL:              "/?overlay=true",
		})
		m.windows = append(m.windows, w)
	}
	return nil
}

func (m *Manager) HideBreak() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, w := range m.windows {
		w.Close()
	}
	m.windows = nil
	return nil
}
