// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/tmasterson/morse-trainer/internal/domain"
)

type Settings struct {
	WPM int `json:"wpm"`
}

func Default() Settings {
	return Settings{WPM: domain.DefaultWPM}
}

func Load() (Settings, error) {
	path, err := Path()
	if err != nil {
		return Settings{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return Settings{}, err
	}
	if _, err := domain.TimingForWPM(settings.WPM); err != nil {
		return Settings{}, err
	}
	return settings, nil
}

func Save(settings Settings) error {
	if _, err := domain.TimingForWPM(settings.WPM); err != nil {
		return err
	}
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0600)
}

func Path() (string, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(directory, "morse-trainer", "settings.json"), nil
}
