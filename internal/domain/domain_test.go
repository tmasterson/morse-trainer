// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package domain

import (
	"math/rand"
	"testing"
)

func TestTimingForWPM(t *testing.T) {
	timing, err := TimingForWPM(20)
	if err != nil || timing.Dot != 0.06 || timing.Dash != 0.18 {
		t.Fatalf("unexpected timing: %#v, %v", timing, err)
	}
}

func TestTimingForWPMRejectsNonPositiveValues(t *testing.T) {
	for _, wpm := range []int{0, -1} {
		if _, err := TimingForWPM(wpm); err == nil {
			t.Fatalf("TimingForWPM(%d) error = nil, want error", wpm)
		}
	}
}

func TestGroupsAndCumulativeMembers(t *testing.T) {
	groups := Groups(5)
	if len(groups) == 0 || len(groups[1]) != 5 {
		t.Fatalf("unexpected groups: %#v", groups)
	}
	if got, want := string(groups[1]), "EITSA"; got != want {
		t.Fatalf("group 1 = %q, want %q", got, want)
	}
	for i := 0; i < 10; i++ {
		if got := string(Groups(5)[1]); got != "EITSA" {
			t.Fatalf("group 1 changed between runs: %q", got)
		}
	}
	if got := len(GroupMembers(groups, 2, true)); got != 10 {
		t.Fatalf("got %d cumulative members, want 10", got)
	}
}

func TestGroupsHandlesInvalidAndPartialGroups(t *testing.T) {
	if got := Groups(0); len(got) != 0 {
		t.Fatalf("Groups(0) = %#v, want empty map", got)
	}

	const groupLength = 6
	groups := Groups(groupLength)
	if got, want := len(groups), (len(morseOrder)+groupLength-1)/groupLength; got != want {
		t.Fatalf("group count = %d, want %d", got, want)
	}
	last := groups[len(groups)]
	wantLast := len(morseOrder) % groupLength
	if wantLast == 0 {
		wantLast = groupLength
	}
	if got := len(last); got != wantLast {
		t.Fatalf("last group length = %d, want %d", got, wantLast)
	}
}

func TestGroupMembersHandlesMissingGroups(t *testing.T) {
	groups := Groups(5)
	if got := GroupMembers(groups, 0, false); len(got) != 0 {
		t.Fatalf("non-cumulative missing group = %v, want empty", got)
	}
	if got := GroupMembers(groups, len(groups)+1, true); len(got) != len(morseOrder) {
		t.Fatalf("cumulative missing group length = %d, want %d", len(got), len(morseOrder))
	}
}

func TestParseQSOs(t *testing.T) {
	got := ParseQSOs("A\r\nB\r\n\r\nC\n\n")
	if len(got) != 2 || got[0] != "A\nB" || got[1] != "C" {
		t.Fatalf("unexpected QSOs: %#v", got)
	}
}

func TestParseQSOsIgnoresWhitespaceBlocks(t *testing.T) {
	if got := ParseQSOs(" \r\n\r\n\t\n"); len(got) != 0 {
		t.Fatalf("ParseQSOs() = %#v, want empty result", got)
	}
}

func TestRandomSymbol(t *testing.T) {
	if got := RandomSymbol([]rune{'A'}, rand.New(rand.NewSource(1))); got != 'A' {
		t.Fatalf("got %q", got)
	}
}

func TestRandomSymbolEmpty(t *testing.T) {
	if got := RandomSymbol(nil, rand.New(rand.NewSource(1))); got != 0 {
		t.Fatalf("RandomSymbol(nil) = %q, want zero rune", got)
	}
}
