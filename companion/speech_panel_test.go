package main

import (
	"context"
	"testing"
	"time"
)

func TestPanelAudio(t *testing.T) {
	type request struct {
		text   string
		volume int
	}
	called := make(chan request, 2)
	a := &panelAudio{volume: 80, status: "idle", speak: func(_ context.Context, s string, v int) error { called <- request{s, v}; return nil }}
	a.enqueue("muted live track", false)
	select {
	case <-called:
		t.Fatal("muted live audio played")
	case <-time.After(20 * time.Millisecond):
	}
	for _, tc := range []struct {
		enabled bool
		force   bool
		phrase  string
		volume  int
	}{{false, true, "demo", 23}, {true, true, "radio check", 31}, {true, false, "live contact", 75}} {
		a.set(tc.enabled, tc.volume)
		a.enqueue(tc.phrase, tc.force)
		select {
		case got := <-called:
			if got.text != tc.phrase || got.volume != tc.volume {
				t.Fatal(got)
			}
		case <-time.After(time.Second):
			t.Fatal("missing call")
		}
		for i := 0; i < 100; i++ {
			_, _, status := a.state()
			if status == "ok" {
				break
			}
			time.Sleep(time.Millisecond)
		}
	}
}
