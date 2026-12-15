// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	setConfigHome(t)

	want := Settings{WPM: 25}
	if err := Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got != want {
		t.Fatalf("Load() = %#v, want %#v", got, want)
	}

	path, err := Path()
	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}
	if runtime.GOOS != "windows" {
		if mode := fileMode(t, path); mode&0077 != 0 {
			t.Fatalf("settings file mode = %o, want owner-only permissions", mode)
		}
	}
}

func TestLoadMissingUsesDefaults(t *testing.T) {
	setConfigHome(t)

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got != Default() {
		t.Fatalf("Load() = %#v, want %#v", got, Default())
	}
}

func TestLoadRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "invalid JSON", data: "{"},
		{name: "zero WPM", data: `{"wpm":0}`},
		{name: "negative WPM", data: `{"wpm":-1}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setConfigHome(t)
			path, err := Path()
			if err != nil {
				t.Fatalf("Path() error = %v", err)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatalf("MkdirAll() error = %v", err)
			}
			if err := os.WriteFile(path, []byte(tt.data), 0600); err != nil {
				t.Fatalf("WriteFile() error = %v", err)
			}

			if _, err := Load(); err == nil {
				t.Fatal("Load() error = nil, want error")
			}
		})
	}
}

func TestSaveRejectsInvalidWPM(t *testing.T) {
	setConfigHome(t)
	for _, wpm := range []int{0, -1} {
		if err := Save(Settings{WPM: wpm}); err == nil {
			t.Fatalf("Save(%d) error = nil, want error", wpm)
		}
	}
}

func setConfigHome(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", t.TempDir())
		return
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

func fileMode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat settings file: %v", err)
	}
	return info.Mode().Perm()
}
