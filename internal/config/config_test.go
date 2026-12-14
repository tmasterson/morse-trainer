// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package config

import (
	"os"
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
