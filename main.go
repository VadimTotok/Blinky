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

func (a *App) GetBreakMode() string {
	return config.LoadOrDefault().BreakMode
}

func (a *App) SetBreakMode(mode string) {
	cfg := config.LoadOrDefault()
	cfg.BreakMode = mode
	_ = config.Save(cfg)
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

func (a *App) SkipWorkPhase() { _ = a.engine.ForcePreBreak() }
func (a *App) SkipBreak()     { _ = a.engine.SkipBreak() }
func (a *App) Snooze(minutes int) {
	_ = a.engine.Snooze(time.Duration(minutes) * time.Minute)
}

func (a *App) Quit() { runtime.Quit(a.ctx) }

func (a *App) ResizeWindow(width, height int) {
	if a.ctx != nil {
		runtime.WindowSetSize(a.ctx, width, height)
	}
}

func (a *App) GetSettings() map[string]interface{} {
	cfg := config.LoadOrDefault()
	return map[string]interface{}{
		"workMin":   int(cfg.Timer.WorkDuration.Minutes()),
		"breakSec":  int(cfg.Timer.ShortBreakDuration.Seconds()),
		"afkMin":    int(cfg.Timer.AFKThreshold.Minutes()),
		"breakMode": cfg.BreakMode,
	}
}

func (a *App) SaveSettings(workMin, breakSec, afkMin int, breakMode string) {
	cfg := config.LoadOrDefault()
	cfg.Timer.WorkDuration = time.Duration(workMin) * time.Minute
	cfg.Timer.ShortBreakDuration = time.Duration(breakSec) * time.Second
	cfg.Timer.AFKThreshold = time.Duration(afkMin) * time.Minute
	cfg.BreakMode = breakMode
	_ = config.Save(cfg)
	_ = a.engine.Reset()
}

func (a *App) GetTodayStats() map[string]interface{} {
	return a.tracker.GetSummary()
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
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-eng.Events():
				switch ev.Kind {
				case "complete":
					tracker.RecordBreakComplete()
				case "skip":
					tracker.RecordBreakSkipped()
				case "snooze":
					tracker.RecordSnooze(ev.Duration)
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

				switch state {
				case core.StateWorking:
					tracker.TickWork()
				case core.StateBreak:
					tracker.TickBreak()
				}

				if isPreBreak && !wasPreBreak {
					runtime.SendNotification(app.ctx, runtime.NotificationOptions{
						Title: "Blinky",
						Body:  "Take a break in 10 seconds.",
					})
				}

				if isBreak && !wasBreak {
					mode := config.LoadOrDefault().BreakMode
					runtime.WindowShow(app.ctx)
					runtime.WindowUnminimise(app.ctx)
					runtime.WindowSetAlwaysOnTop(app.ctx, true)

					if mode == "compact" {
						runtime.WindowSetSize(app.ctx, 420, 420)
					} else {
						go func() {
							time.Sleep(150 * time.Millisecond)
							if err := wm.ForceFocusAndFullscreen("Blinky", "blinky"); err != nil {
								log.Printf("wm focus: %v", err)
								runtime.WindowFullscreen(app.ctx)
							}
						}()
					}
				} else if !isBreak && wasBreak {
					mode := config.LoadOrDefault().BreakMode
					if mode == "compact" {
						runtime.WindowSetSize(app.ctx, 320, 240)
					} else {
						runtime.WindowUnfullscreen(app.ctx)
					}
					runtime.WindowSetAlwaysOnTop(app.ctx, false)
				}

				wasPreBreak = isPreBreak
				wasBreak = isBreak
			}
		}
	}()

	err := wails.Run(&options.App{
		Title:             "Blinky",
		Width:             320,
		Height:            240,
		AssetServer:       &assetserver.Options{Assets: assets},
		BackgroundColour:  &options.RGBA{R: 20, G: 20, B: 20, A: 255},
		Frameless:         true,
		AlwaysOnTop:       false,
		DisableResize:     false,
		StartHidden:       false,
		HideWindowOnClose: false,
		OnStartup:         app.startup,
		Linux:             &linux.Options{ProgramName: "blinky"},
		Bind:              []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
