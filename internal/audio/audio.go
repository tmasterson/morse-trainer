// Copyright (c) 2026 Tom Masterson
//
// SPDX-License-Identifier: MIT

package audio

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"time"

	"github.com/ebitengine/oto/v3"
	"github.com/tmasterson/morse-trainer/internal/domain"
)

type Player struct {
	context *oto.Context
}

type Playback interface {
	Pause()
	Resume()
	Wait() error
}

type playback struct {
	player *oto.Player
	done   chan error
}

func NewPlayer() (*Player, error) {
	context, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   44100,
		ChannelCount: 1,
		Format:       oto.FormatSignedInt16LE,
	})
	if err != nil {
		return nil, err
	}
	<-ready
	return &Player{context: context}, nil
}

func (p *Player) Play(message string, wpm int) error {
	playback, err := p.Start(message, wpm)
	if err != nil {
		return err
	}
	return playback.Wait()
}

func (p *Player) Start(message string, wpm int) (Playback, error) {
	if p == nil || p.context == nil {
		return nil, errors.New("audio player is not initialized")
	}
	samples, err := renderMessage(message, wpm)
	if err != nil {
		return nil, err
	}
	player := p.context.NewPlayer(bytes.NewReader(samples))
	player.Play()
	playback := &playback{player: player, done: make(chan error, 1)}
	go func() {
		for player.IsPlaying() {
			time.Sleep(5 * time.Millisecond)
		}
		playback.done <- player.Err()
	}()
	return playback, nil
}

func renderMessage(message string, wpm int) ([]byte, error) {
	timing, err := domain.TimingForWPM(wpm)
	if err != nil {
		return nil, err
	}
	var samples bytes.Buffer
	for _, c := range message {
		if c == ' ' {
			appendSilence(&samples, timing.Word)
			continue
		}
		code, ok := domain.Morse[rune(c)]
		if !ok {
			continue
		}
		for i, mark := range code {
			if i > 0 {
				appendSilence(&samples, timing.IntraCharacter)
			}
			if mark == '.' {
				appendTone(&samples, timing.Dot)
			} else {
				appendTone(&samples, timing.Dash)
			}
		}
		appendSilence(&samples, timing.Letter)
	}
	return samples.Bytes(), nil
}

func (p *playback) Pause() {
	if p != nil && p.player != nil {
		p.player.Pause()
	}
}

func (p *playback) Resume() {
	if p != nil && p.player != nil {
		p.player.Play()
	}
}

func (p *playback) Wait() error {
	if p == nil {
		return errors.New("audio playback is not initialized")
	}
	return <-p.done
}

func appendTone(out *bytes.Buffer, duration float64) {
	const sampleRate = 44100
	count := int(duration * sampleRate)
	for i := 0; i < count; i++ {
		value := int16(math.Sin(2*math.Pi*650*float64(i)/sampleRate) * 0.25 * math.MaxInt16)
		_ = binary.Write(out, binary.LittleEndian, value)
	}
}

func appendSilence(out *bytes.Buffer, duration float64) {
	const sampleRate = 44100
	out.Write(make([]byte, int(duration*sampleRate)*2))
}
