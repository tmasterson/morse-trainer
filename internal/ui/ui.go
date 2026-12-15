// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package ui

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/tmasterson/morse-trainer/internal/audio"
	"github.com/tmasterson/morse-trainer/internal/config"
	"github.com/tmasterson/morse-trainer/internal/domain"
)

type App struct {
	screen tcell.Screen
	audio  Audio
	wpm    int
	rng    *rand.Rand
	qsos   []string
}

type Audio interface {
	Play(message string, wpm int) error
	Start(message string, wpm int) (audio.Playback, error)
}

func New(screen tcell.Screen, player Audio, wpm int, qsos []string) *App {
	return &App{screen: screen, audio: player, wpm: wpm, rng: rand.New(rand.NewSource(time.Now().UnixNano())), qsos: qsos}
}

func (a *App) Run() error {
	for {
		choice := a.menu("Morse Trainer", []string{"1  Learn code", "2  Listen to QSO", "3  Test code knowledge", "4  Copy QSO", "5  Settings", "Q  Quit"})
		switch choice {
		case '1':
			a.learn()
		case '2':
			a.listen()
		case '3':
			a.test()
		case '4':
			a.copy()
		case '5':
			a.settings()
		case 'q', 'Q':
			return nil
		}
	}
}

func (a *App) menu(title string, items []string) rune {
	selected := 0
	for {
		a.draw(title, items, selected, fmt.Sprintf("Selected: %s", items[selected]))
		switch event := a.screen.PollEvent().(type) {
		case *tcell.EventKey:
			switch event.Key() {
			case tcell.KeyUp:
				if selected > 0 {
					selected--
				}
			case tcell.KeyDown:
				if selected < len(items)-1 {
					selected++
				}
			case tcell.KeyEnter:
				return rune(items[selected][0])
			case tcell.KeyEscape:
				return 'q'
			default:
				if event.Rune() != 0 {
					return event.Rune()
				}
			}
		case *tcell.EventResize:
			a.screen.Sync()
		}
	}
}

func (a *App) learn() {
	groups := domain.Groups(5)
	for {
		selection := a.chooseGroup(groups, "Choose group to learn")
		if selection == 0 {
			return
		}

		symbols := domain.GroupMembers(groups, selection, a.confirm("Combine all previous groups? (Y/N)"))
		correct := make(map[rune]int)
		for len(symbols) > 0 {
			symbol := domain.RandomSymbol(symbols, a.rng)
			a.status(fmt.Sprintf("Listening for %c — type it, CTRL-R to repeat, CTRL-X to stop", symbol))
			if err := a.audio.Play(string(symbol), a.wpm); err != nil {
				a.status(err.Error())
				return
			}

			for {
				key := a.nextKey()
				if key.Key() == tcell.KeyCtrlX {
					return
				}
				if key.Key() == tcell.KeyCtrlR {
					_ = a.audio.Play(string(symbol), a.wpm)
					continue
				}
				if strings.ToUpper(string(key.Rune())) == string(symbol) {
					correct[symbol]++
					if correct[symbol] >= 3 {
						symbols = removeRune(symbols, symbol)
					}
					break
				}
			}
		}
		a.status("Group complete. Press any key.")
		a.wait()
	}
}

func (a *App) test() {
	groups := domain.Groups(5)
	for {
		selection := a.chooseGroup(groups, "Choose group to test")
		if selection == 0 {
			return
		}

		symbols := domain.GroupMembers(groups, selection, true)
		correct, wrong := 0, 0
		for len(symbols) > 0 {
			symbol := domain.RandomSymbol(symbols, a.rng)
			if err := a.audio.Play(string(symbol), a.wpm); err != nil {
				a.status(err.Error())
				return
			}
			key := a.nextKey()
			if key.Key() == tcell.KeyCtrlX {
				return
			}
			if strings.ToUpper(string(key.Rune())) == string(symbol) {
				correct++
			} else {
				wrong++
			}
			symbols = removeRune(symbols, symbol)
		}
		a.status(fmt.Sprintf("Correct: %d  Wrong: %d. Press any key.", correct, wrong))
		a.wait()
	}
}

func (a *App) listen() {
	if len(a.qsos) == 0 {
		a.status("No QSO data loaded. Press any key.")
		a.wait()
		return
	}
	pauseEachLine := a.confirm("Pause after each line? (Y/N)")
	for {
		a.status("Space: play random QSO   Q: return")
		key := a.nextKey()
		if key.Rune() == 'q' || key.Rune() == 'Q' {
			return
		}
		if key.Rune() == ' ' {
			lines := strings.Split(a.qsos[a.rng.Intn(len(a.qsos))], "\n")
			for lineNumber, line := range lines {
				a.draw("Listen to QSO", lines, 0,
					fmt.Sprintf("Playing line %d/%d...", lineNumber+1, len(lines)))
				if err := a.audio.Play(line, a.wpm); err != nil {
					a.status(err.Error())
					return
				}
				if pauseEachLine {
					a.status("Press any key for the next line.")
					a.wait()
				} else {
					time.Sleep(time.Second)
				}
			}
		}
	}
}

func (a *App) copy() {
	if len(a.qsos) == 0 {
		a.status("No QSO data loaded. Press any key.")
		a.wait()
		return
	}
	qso := a.qsos[a.rng.Intn(len(a.qsos))]
	pauseEachLine := a.confirm("Pause after each line? (Y/N)")
	correct, wrong := 0, 0
	for _, line := range strings.Split(qso, "\n") {
		input, cancelled, err := a.copyLine(line)
		if err != nil {
			a.status(err.Error())
			return
		}
		if cancelled {
			return
		}
		if strings.TrimSpace(strings.ToUpper(input)) == strings.TrimSpace(strings.ToUpper(line)) {
			correct++
		} else {
			wrong++
		}
		if pauseEachLine {
			a.status("Press any key for the next line.")
			a.wait()
		}
	}
	a.status(fmt.Sprintf("Correct lines: %d  Wrong: %d. Press any key.", correct, wrong))
	a.wait()
}

func (a *App) copyLine(line string) (string, bool, error) {
	playback, err := a.audio.Start(line, a.wpm)
	if err != nil {
		return "", false, err
	}
	var input []rune
	paused := false
	for {
		a.draw("Copy QSO", []string{string(input)}, 0,
			"Type while audio plays. Ctrl-P pause/resume, Enter submit, Escape quit.")
		a.screen.ShowCursor(2+len(input), 3)
		a.screen.Show()
		key := a.nextKey()
		switch key.Key() {
		case tcell.KeyEnter:
			if err := playback.Wait(); err != nil {
				return "", false, err
			}
			return string(input), false, nil
		case tcell.KeyEscape, tcell.KeyCtrlX:
			playback.Pause()
			_ = playback.Wait()
			return "", true, nil
		case tcell.KeyCtrlP:
			if paused {
				playback.Resume()
			} else {
				playback.Pause()
			}
			paused = !paused
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			if len(input) > 0 {
				input = input[:len(input)-1]
			}
		default:
			if key.Rune() != 0 {
				input = append(input, key.Rune())
			}
		}
	}
}

func (a *App) settings() {
	a.status(fmt.Sprintf("Current WPM: %d. Type a new value and press Enter:", a.wpm))
	value := a.input()
	if wpm, err := strconv.Atoi(value); err == nil && wpm > 0 {
		if err := config.Save(config.Settings{WPM: wpm}); err != nil {
			a.status(fmt.Sprintf("Could not save settings: %v", err))
			a.wait()
			return
		}
		a.wpm = wpm
	}
}

func (a *App) chooseGroup(groups map[int][]rune, title string) int {
	items := make([]string, 0, len(groups)+1)
	for i := 1; i <= len(groups); i++ {
		items = append(items, fmt.Sprintf("%d  %s", i, string(groups[i])))
	}
	items = append(items, "Q  Return")
	choice := a.menu(title, items)
	if choice == 'Q' || choice == 'q' {
		return 0
	}
	n, _ := strconv.Atoi(string(choice))
	return n
}

func (a *App) confirm(prompt string) bool {
	a.status(prompt)
	for {
		key := a.nextKey()
		if key.Rune() == 'y' || key.Rune() == 'Y' {
			return true
		}
		if key.Rune() == 'n' || key.Rune() == 'N' {
			return false
		}
	}
}

func (a *App) input() string {
	var input []rune
	for {
		a.draw("Input", []string{string(input)}, 0, "")
		a.screen.ShowCursor(2+len(input), 3)
		a.screen.Show()
		key := a.nextKey()
		switch key.Key() {
		case tcell.KeyEnter:
			return string(input)
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			if len(input) > 0 {
				input = input[:len(input)-1]
			}
		case tcell.KeyEscape:
			return ""
		default:
			if key.Rune() != 0 {
				input = append(input, key.Rune())
			}
		}
	}
}

func (a *App) status(message string) {
	a.draw("Morse Trainer", nil, 0, message)
}

func (a *App) wait() {
	a.nextKey()
}

func (a *App) draw(title string, items []string, selected int, message string) {
	a.screen.Clear()
	w, h := a.screen.Size()
	if w < 20 || h < 6 {
		a.screen.ShowCursor(-1, -1)
		put := func(x, y int, text string) {
			for i, r := range []rune(text) {
				if x+i < w && y >= 0 && y < h {
					a.screen.SetContent(x+i, y, r, nil, tcell.StyleDefault)
				}
			}
		}
		put(0, 0, "Terminal too small; resize to at least 20x6.")
		a.screen.Show()
		return
	}
	put := func(x, y int, text string, style tcell.Style) {
		for i, r := range []rune(text) {
			if x+i < w && y >= 0 && y < h {
				a.screen.SetContent(x+i, y, r, nil, style)
			}
		}
	}
	put(2, 1, title, tcell.StyleDefault)
	isMenu := len(items) > 0 && strings.HasPrefix(message, "Selected: ")
	for i, item := range items {
		style := tcell.StyleDefault
		prefix := ""
		if isMenu {
			prefix = "  "
		}
		if isMenu && i == selected {
			prefix = "> "
			style = style.Foreground(tcell.ColorWhite).Background(tcell.ColorBlue).Bold(true)
		}
		put(2, i+3, prefix+item, style)
	}
	if message != "" && h >= 2 {
		put(2, h-2, message, tcell.StyleDefault)
	}
	if isMenu && selected >= 0 && selected < len(items) {
		a.screen.ShowCursor(2, selected+3)
	} else {
		a.screen.ShowCursor(-1, -1)
	}
	a.screen.Show()
}

func (a *App) nextKey() *tcell.EventKey {
	for {
		switch event := a.screen.PollEvent().(type) {
		case *tcell.EventKey:
			return event
		case *tcell.EventResize:
			a.screen.Sync()
		}
	}
}

func removeRune(values []rune, target rune) []rune {
	for i, value := range values {
		if value == target {
			return append(values[:i], values[i+1:]...)
		}
	}
	return values
}

func LoadQSO(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return domain.ParseQSOs(string(data)), nil
}
