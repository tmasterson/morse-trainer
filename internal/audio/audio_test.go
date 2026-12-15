// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package audio

import (
	"bytes"
	"testing"
)

func TestRenderMessageProducesExpectedSamples(t *testing.T) {
	got, err := renderMessage("E", 20)
	if err != nil {
		t.Fatalf("renderMessage() error = %v", err)
	}

	const expectedBytes = (2646 + 7938) * 2
	if len(got) != expectedBytes {
		t.Fatalf("renderMessage() length = %d, want %d", len(got), expectedBytes)
	}
	if !hasNonZeroByte(got[:2646*2]) {
		t.Fatal("tone portion contains no non-zero samples")
	}
	if !bytes.Equal(got[2646*2:], make([]byte, 7938*2)) {
		t.Fatal("letter silence contains non-zero samples")
	}
}

func hasNonZeroByte(data []byte) bool {
	for _, value := range data {
		if value != 0 {
			return true
		}
	}
	return false
}

func TestRenderMessageIgnoresUnknownCharacters(t *testing.T) {
	got, err := renderMessage("E#E", 20)
	if err != nil {
		t.Fatalf("renderMessage() error = %v", err)
	}
	want, err := renderMessage("EE", 20)
	if err != nil {
		t.Fatalf("renderMessage() error = %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("unknown characters changed rendered audio")
	}
}

func TestRenderMessageRejectsInvalidWPM(t *testing.T) {
	for _, wpm := range []int{0, -1} {
		if _, err := renderMessage("E", wpm); err == nil {
			t.Fatalf("renderMessage(%d) error = nil, want error", wpm)
		}
	}
}

func TestStartRejectsUninitializedPlayer(t *testing.T) {
	var player *Player
	if _, err := player.Start("E", 20); err == nil {
		t.Fatal("Start() error = nil, want error")
	}
}

func TestPlaybackWaitRejectsNilPlayback(t *testing.T) {
	var playback *playback
	if err := playback.Wait(); err == nil {
		t.Fatal("Wait() error = nil, want error")
	}
}
