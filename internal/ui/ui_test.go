// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package ui

import (
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/tmasterson/morse-trainer/internal/audio"
)

type fakeAudio struct {
	playback *fakePlayback
	message  string
	wpm      int
}

func (f *fakeAudio) Play(string, int) error {
	return nil
}

func (f *fakeAudio) Start(message string, wpm int) (audio.Playback, error) {
	f.message = message
	f.wpm = wpm
	if f.playback == nil {
		f.playback = &fakePlayback{}
	}
	return f.playback, nil
}

type fakePlayback struct {
	pauses  int
	resumes int
	waits   int
	err     error
}

func (f *fakePlayback) Pause() {
	f.pauses++
}

func (f *fakePlayback) Resume() {
	f.resumes++
}

func (f *fakePlayback) Wait() error {
	f.waits++
	return f.err
}

var _ Audio = (*fakeAudio)(nil)
var _ audio.Playback = (*fakePlayback)(nil)

func TestInputEditsText(t *testing.T) {
	screen := newTestScreen(t)
	app := New(screen, &fakeAudio{}, 20, nil)

	screen.InjectKey(tcell.KeyRune, 'a', 0)
	screen.InjectKey(tcell.KeyRune, 'b', 0)
	screen.InjectKey(tcell.KeyBackspace, 0, 0)
	screen.InjectKey(tcell.KeyRune, 'c', 0)
	screen.InjectKey(tcell.KeyEnter, 0, 0)

	if got, want := app.input(), "ac"; got != want {
		t.Fatalf("input() = %q, want %q", got, want)
	}
}

func TestCopyLineSubmitsInputAndWaits(t *testing.T) {
	screen := newTestScreen(t)
	audio := &fakeAudio{}
	app := New(screen, audio, 25, nil)
	screen.InjectKey(tcell.KeyRune, 'A', 0)
	screen.InjectKey(tcell.KeyEnter, 0, 0)

	got, cancelled, err := app.copyLine("CQ")
	if err != nil {
		t.Fatalf("copyLine() error = %v", err)
	}
	if cancelled {
		t.Fatal("copyLine() cancelled unexpectedly")
	}
	if got != "A" {
		t.Fatalf("copyLine() = %q, want %q", got, "A")
	}
	if audio.message != "CQ" || audio.wpm != 25 {
		t.Fatalf("Start() called with (%q, %d), want (%q, %d)", audio.message, audio.wpm, "CQ", 25)
	}
	if audio.playback.waits != 1 {
		t.Fatalf("Wait() calls = %d, want 1", audio.playback.waits)
	}
}

func TestCopyLinePauseResumeAndCancel(t *testing.T) {
	screen := newTestScreen(t)
	audio := &fakeAudio{playback: &fakePlayback{}}
	app := New(screen, audio, 20, nil)
	screen.InjectKey(tcell.KeyCtrlP, 0, 0)
	screen.InjectKey(tcell.KeyCtrlP, 0, 0)
	screen.InjectKey(tcell.KeyEscape, 0, 0)

	_, cancelled, err := app.copyLine("CQ")
	if err != nil {
		t.Fatalf("copyLine() error = %v", err)
	}
	if !cancelled {
		t.Fatal("copyLine() was not cancelled")
	}
	if got, want := audio.playback.pauses, 2; got != want {
		t.Fatalf("Pause() calls = %d, want %d", got, want)
	}
	if got, want := audio.playback.resumes, 1; got != want {
		t.Fatalf("Resume() calls = %d, want %d", got, want)
	}
	if got, want := audio.playback.waits, 1; got != want {
		t.Fatalf("Wait() calls = %d, want %d", got, want)
	}
}

func TestCopyLineReturnsPlaybackError(t *testing.T) {
	screen := newTestScreen(t)
	wantErr := errors.New("playback failed")
	audio := &fakeAudio{playback: &fakePlayback{err: wantErr}}
	app := New(screen, audio, 20, nil)
	screen.InjectKey(tcell.KeyEnter, 0, 0)

	_, cancelled, err := app.copyLine("CQ")
	if !errors.Is(err, wantErr) {
		t.Fatalf("copyLine() error = %v, want %v", err, wantErr)
	}
	if cancelled {
		t.Fatal("copyLine() cancelled unexpectedly")
	}
}

func TestLoadQSOs(t *testing.T) {
	path := t.TempDir() + "/qsos.txt"
	if err := os.WriteFile(path, []byte("CQ CQ\nDE TEST\n\n\nHELLO"), 0600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	got, err := LoadQSO(path)
	if err != nil {
		t.Fatalf("LoadQSO() error = %v", err)
	}
	want := []string{"CQ CQ\nDE TEST", "HELLO"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LoadQSO() = %#v, want %#v", got, want)
	}
}

func TestLoadQSOReportsMissingFile(t *testing.T) {
	if _, err := LoadQSO(t.TempDir() + "/missing.txt"); err == nil {
		t.Fatal("LoadQSO() error = nil, want error")
	}
}

func newTestScreen(t *testing.T) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("screen.Init() error = %v", err)
	}
	screen.SetSize(80, 25)
	t.Cleanup(screen.Fini)
	return screen
}
