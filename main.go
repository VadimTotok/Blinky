package main

import (
	"context"
	"embed"
	"log"
	"os"
	"time"

	"blinky/internal/activity"
	"blinky/internal/config"
	"blinky/internal/core"
	"blinky/internal/stats"
	"blinky/internal/timer"
	"blinky/internal/wm"

	"github.com/emersion/go-autostart"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

type App struct {
	engine    core.TimerEngine
	ctx       context.Context
	autostart *autostart.App
	tracker   *stats.Tracker
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) IsFirstLaunch() bool {
	return config.IsFirstLaunch()
}

func (a *App) GetLanguage() string {
	return config.LoadOrDefault().Language
}

func (a *App) SetLanguage(lang string) {
	cfg := config.LoadOrDefault()
	cfg.Language = lang
	_ = config.Save(cfg)
}

func (a *App) IsAutostartEnabled() bool {
	return a.autostart.IsEnabled()
}

func (a *App) SetAutostart(enabled bool) error {
	var err error
	if enabled {
		err = a.autostart.Enable()
	} else {
		err = a.autostart.Disable()
	}
	if err == nil {
		cfg := config.LoadOrDefault()
		cfg.Autostart = enabled
		_ = config.Save(cfg)
	}
	return err
}

func (a *App) GetRemaining() int64 { return int64(a.engine.Remaining()) }
func (a *App) GetState() string    { return a.engine.State().String() }

func (a *App) Pause(minutes int) { _ = a.engine.Pause(time.Duration(minutes) * time.Minute) }
func (a *App) Resume()           { _ = a.engine.Resume() }
func (a *App) Reset()            { _ = a.engine.Reset() }

func (a *App) StartBreak() {
	cfg := config.LoadOrDefault()
	_ = a.engine.ForceBreak(cfg.Timer.ShortBreakDuration)
}

func (a *App) SkipWorkPhase() {
	_ = a.engine.ForcePreBreak()
}

func (a *App) SkipBreak() { _ = a.engine.SkipBreak() }
func (a *App) Quit()      { runtime.Quit(a.ctx) }

func (a *App) ResizeWindow(width, height int) {
	if a.ctx != nil {
		runtime.WindowSetSize(a.ctx, width, height)
	}
}

func (a *App) GetSettings() map[string]int {
	cfg := config.LoadOrDefault()
	return map[string]int{
		"workMin":  int(cfg.Timer.WorkDuration.Minutes()),
		"breakSec": int(cfg.Timer.ShortBreakDuration.Seconds()),
		"afkMin":   int(cfg.Timer.AFKThreshold.Minutes()),
	}
}

func (a *App) SaveSettings(workMin, breakSec, afkMin int) {
	cfg := config.LoadOrDefault()
	cfg.Timer.WorkDuration = time.Duration(workMin) * time.Minute
	cfg.Timer.ShortBreakDuration = time.Duration(breakSec) * time.Second
	cfg.Timer.AFKThreshold = time.Duration(afkMin) * time.Minute
	_ = config.Save(cfg)
	_ = a.engine.Reset()
}

func (a *App) GetTodayStats() map[string]int {
	today := a.tracker.GetToday()
	return map[string]int{
		"breaksTaken":   today.BreaksTaken,
		"breaksSkipped": today.BreaksSkipped,
		"workSeconds":   today.WorkSeconds,
	}
}

func main() {
	cfg := config.LoadOrDefault()
	det := activity.New()
	eng := timer.NewEngine(cfg.Timer, det)

	exePath, _ := os.Executable()
	autoApp := &autostart.App{
		Name:        "blinky",
		DisplayName: "Blinky Eye Care",
		Exec:        []string{exePath},
	}

	if cfg.Autostart && !autoApp.IsEnabled() {
		_ = autoApp.Enable()
	}

	tracker := stats.NewTracker()
	app := &App{engine: eng, autostart: autoApp, tracker: tracker}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		stateCh := make(chan core.State, 10)
		unsub := eng.Subscribe(stateCh)
		defer unsub()

		lastState := eng.State()
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case newState := <-stateCh:
				if lastState == core.StateBreak && newState == core.StateWorking {
					tracker.RecordBreak(false)
				}
				lastState = newState

			case <-ticker.C:
				if eng.State() == core.StateWorking {
					tracker.AddWorkTime(1)
				}
			}
		}
	}()

	go func() {
		if err := eng.Start(ctx); err != nil && err != context.Canceled {
			log.Printf("timer engine stopped: %v", err)
		}
	}()

	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		wasPreBreak := false
		wasBreak := false

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if app.ctx == nil {
					continue
				}
				state := eng.State()
				isPreBreak := state == core.StatePreBreak
				isBreak := state == core.StateBreak

				if isPreBreak && !wasPreBreak {
					runtime.SendNotification(app.ctx, runtime.NotificationOptions{
						Title: "Blinky",
						Body:  "Take a break in 10 seconds. / Перерыв через 10 секунд.",
					})
				}

				if isBreak && !wasBreak {
					runtime.WindowShow(app.ctx)
					runtime.WindowUnminimise(app.ctx)
					runtime.WindowSetAlwaysOnTop(app.ctx, true)

					go func() {
						time.Sleep(150 * time.Millisecond)
						if err := wm.ForceFocusAndFullscreen("Blinky", "blinky"); err != nil {
							log.Printf("wm focus: %v", err)
							runtime.WindowFullscreen(app.ctx)
						}
					}()
				} else if !isBreak && wasBreak {
					runtime.WindowUnfullscreen(app.ctx)
					runtime.WindowSetAlwaysOnTop(app.ctx, false)
				}

				wasPreBreak = isPreBreak
				wasBreak = isBreak
			}
		}
	}()

	err := wails.Run(&options.App{
		Title:  "Blinky",
		Width:  320,
		Height: 240,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour:  &options.RGBA{R: 10, G: 10, B: 10, A: 255},
		Frameless:         true,
		AlwaysOnTop:       false,
		DisableResize:     false,
		StartHidden:       false,
		HideWindowOnClose: false,
		OnStartup:         app.startup,
		Linux: &linux.Options{
			ProgramName: "blinky",
		},
		Bind: []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
