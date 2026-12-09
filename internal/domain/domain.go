// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package domain

import (
	"errors"
	"math/rand"
	"strings"
)

const DefaultWPM = 20

var Morse = map[rune]string{
	'E': ".", 'I': "..", 'T': "-", 'S': "...", 'A': ".-", 'N': "-.",
	'H': "....", 'U': "..-", 'R': ".-.", 'D': "-..", 'M': "--",
	'W': ".--", 'G': "--.", 'V': "...-", 'L': ".-..", 'F': "..-.",
	'B': "-...", 'K': "-.-", 'O': "---", 'P': ".--.", 'X': "-..-",
	'C': "-.-.", 'Z': "--..", 'J': ".---", 'Y': "-.--", 'Q': "--.-",
	'0': "-----", '1': ".----", '2': "..---", '3': "...--", '4': "....-",
	'5': ".....", '6': "-....", '7': "--...", '8': "---..", '9': "----.",
	'.': ".-.-.-", ',': "--..--", '?': "..--..", '\'': ".----.",
	'!': "-.-.--", '/': "-..-.", '(': "-.--.", ')': "-.--.-",
	'&': ".-...", ':': "---...", ';': "-.-.-.", '=': "-...-",
	'+': ".-.-.", '-': "-....-", '_': "..--.-", '"': ".-..-.",
	'$': "...-..-", '@': ".--.-.",
}

var morseOrder = []rune{
	'E', 'I', 'T', 'S', 'A', 'N', 'H', 'U', 'R', 'D', 'M', 'W', 'G',
	'V', 'L', 'F', 'B', 'K', 'O', 'P', 'X', 'C', 'Z', 'J', 'Y', 'Q',
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '.', ',', '?', '\'',
	'!', '/', '(', ')', '&', ':', ';', '=', '+', '-', '_', '"', '$', '@',
}

type Timing struct {
	Dot, Dash, IntraCharacter, Letter, Word float64
}

func TimingForWPM(wpm int) (Timing, error) {
	if wpm <= 0 {
		return Timing{}, errors.New("WPM must be positive")
	}
	unit := 60.0 / (50.0 * float64(wpm))
	return Timing{Dot: unit, Dash: 3 * unit, IntraCharacter: unit, Letter: 3 * unit, Word: 7 * unit}, nil
}

func Groups(groupLength int) map[int][]rune {
	if groupLength <= 0 {
		return map[int][]rune{}
	}
	groups := make(map[int][]rune)
	group := 1
	for _, r := range morseOrder {
		groups[group] = append(groups[group], r)
		if len(groups[group]) == groupLength {
			group++
		}
	}
	return groups
}

func GroupMembers(groups map[int][]rune, selected int, cumulative bool) []rune {
	var result []rune
	if cumulative {
		for i := 1; i <= selected; i++ {
			result = append(result, groups[i]...)
		}
		return result
	}
	return append(result, groups[selected]...)
}

func RandomSymbol(symbols []rune, r *rand.Rand) rune {
	if len(symbols) == 0 {
		return 0
	}
	return symbols[r.Intn(len(symbols))]
}

func ParseQSOs(text string) []string {
	blocks := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n")
	var result []string
	for _, block := range blocks {
		block = strings.TrimSpace(block)
		if block != "" {
			result = append(result, block)
		}
	}
	return result
}
