package main

import (
	"context"
	"sync"
	"time"
)

type panelAudio struct {
	mu         sync.Mutex
	enabled    bool
	volume     int
	status     string
	cancel     context.CancelFunc
	generation uint64
	speak      func(context.Context, string, int) error
}

func (a *panelAudio) set(enabled bool, volume int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.enabled = enabled
	a.volume = volume
	if !enabled && a.cancel != nil {
		a.cancel()
		a.cancel = nil
		a.generation++
		a.status = "muted"
	}
}
func (a *panelAudio) state() (bool, int, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.enabled, a.volume, a.status
}
func (a *panelAudio) enqueue(phrase string, force bool) {
	a.mu.Lock()
	if !force && !a.enabled {
		a.mu.Unlock()
		return
	}
	if a.cancel != nil {
		if !force {
			a.mu.Unlock()
			return
		}
		a.cancel()
	}
	a.generation++
	n := a.generation
	volume := a.volume
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	a.cancel = cancel
	a.status = "speaking"
	a.mu.Unlock()
	go func() {
		defer cancel()
		err := a.speak(ctx, phrase, volume)
		a.mu.Lock()
		defer a.mu.Unlock()
		if n != a.generation {
			return
		}
		a.cancel = nil
		if err != nil {
			a.status = err.Error()
		} else {
			a.status = "ok"
		}
	}()
}
