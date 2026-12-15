package config

import (
	"os"
	"path/filepath"
	"time"

	"blinky/internal/core"

	"gopkg.in/yaml.v3"
)

type File struct {
	Language  string      `yaml:"language"`
	Autostart bool        `yaml:"autostart"`
	BreakMode string      `yaml:"break_mode"`
	Timer     core.Config `yaml:"timer"`
}

func defaults() File {
	return File{
		Language:  "en",
		Autostart: true,
		BreakMode: "fullscreen",
		Timer: core.Config{
			WorkDuration:       20 * time.Minute,
			ShortBreakDuration: 20 * time.Second,
			LongBreakDuration:  5 * time.Minute,
			LongBreakEvery:     3,
			PreBreakDuration:   10 * time.Second,
			AFKThreshold:       3 * time.Minute,
		},
	}
}

func ConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "blinky", "config.yaml"), nil
}

func IsFirstLaunch() bool {
	path, err := ConfigPath()
	if err != nil {
		return true
	}
	_, err = os.Stat(path)
	return os.IsNotExist(err)
}

func LoadOrDefault() File {
	def := defaults()
	path, err := ConfigPath()
	if err != nil {
		return def
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return def
	}
	var f File
	if err := yaml.Unmarshal(data, &f); err != nil {
		return def
	}
	if f.Language == "" {
		f.Language = def.Language
	}
	if f.BreakMode == "" {
		f.BreakMode = def.BreakMode
	}
	if f.Timer.WorkDuration <= 0 {
		f.Timer.WorkDuration = def.Timer.WorkDuration
	}
	if f.Timer.ShortBreakDuration <= 0 {
		f.Timer.ShortBreakDuration = def.Timer.ShortBreakDuration
	}
	if f.Timer.LongBreakDuration <= 0 {
		f.Timer.LongBreakDuration = def.Timer.LongBreakDuration
	}
	if f.Timer.LongBreakEvery <= 0 {
		f.Timer.LongBreakEvery = def.Timer.LongBreakEvery
	}
	if f.Timer.PreBreakDuration <= 0 {
		f.Timer.PreBreakDuration = def.Timer.PreBreakDuration
	}
	if f.Timer.AFKThreshold <= 0 {
		f.Timer.AFKThreshold = def.Timer.AFKThreshold
	}
	return f
}

func Save(f File) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	data, err := yaml.Marshal(f)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
