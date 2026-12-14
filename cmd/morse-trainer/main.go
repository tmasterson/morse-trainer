// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package main

import (
	"embed"
	"flag"
	"log"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/tmasterson/morse-trainer/internal/audio"
	"github.com/tmasterson/morse-trainer/internal/config"
	"github.com/tmasterson/morse-trainer/internal/domain"
	"github.com/tmasterson/morse-trainer/internal/ui"
)

//go:embed morse-qso.txt
var bundledQSO embed.FS

func main() {
	settings, err := config.Load()
	if err != nil {
		log.Fatalf("load settings: %v", err)
	}
	wpm := flag.Int("wpm", settings.WPM, "Morse speed in words per minute")
	qsoPath := flag.String("qso", "", "optional external QSO file")
	flag.Parse()
	if _, err := domain.TimingForWPM(*wpm); err != nil {
		log.Fatal(err)
	}

	qsoData, err := bundledQSO.ReadFile("morse-qso.txt")
	if err != nil {
		log.Fatal(err)
	}
	if *qsoPath != "" {
		qsoData, err = os.ReadFile(*qsoPath)
		if err != nil {
			log.Fatalf("read QSO file: %v", err)
		}
	}

	player, err := audio.NewPlayer()
	if err != nil {
		log.Fatalf("initialize audio: %v", err)
	}
	screen, err := tcell.NewScreen()
	if err != nil {
		log.Fatalf("initialize terminal: %v", err)
	}
	if err := screen.Init(); err != nil {
		log.Fatalf("initialize terminal: %v", err)
	}
	defer screen.Fini()

	app := ui.New(screen, player, *wpm, domain.ParseQSOs(string(qsoData)))
	if err := app.Run(); err != nil {
		log.Print(err)
	}
}
