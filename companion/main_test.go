package main

import (
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func freshEngine() *Engine {
	return &Engine{maxNM: 55, gap: 10 * time.Second, repeat: 30 * time.Second}
}
func TestDemo(t *testing.T) {
	f := demoFrame()
	c, ok := freshEngine().process(f, time.Now())
	if !ok || c.text() != "Overlord, single contact. BRAA 090 for 15, angels 14, hot." {
		t.Fatal(c, ok)
	}
	if !strings.Contains(c.spoken(), "zero niner zero") {
		t.Fatal(c.spoken())
	}
}
func TestAspect(t *testing.T) {
	f := demoFrame()
	for _, x := range []struct {
		heading float64
		want    string
	}{{270, "hot"}, {90, "cold"}, {0, "beaming"}, {45, "flanking"}} {
		f.Hostile[0].Heading = num(x.heading)
		if c := contact(f.Friendly[0], f.Hostile[0]); c.aspect != x.want {
			t.Errorf("%v: got %q", x, c.aspect)
		}
	}
	f.Hostile[0].Speed = nil
	if c := contact(f.Friendly[0], f.Hostile[0]); c.aspect != "" {
		t.Fatal(c)
	}
}
func TestScope(t *testing.T) {
	for label, edit := range map[string]func(*Frame){
		"stale":            func(f *Frame) { f.Hostile[0].Age = num(3) },
		"not live":         func(f *Frame) { f.Hostile[0].Live = false },
		"not aircraft":     func(f *Frame) { f.Hostile[0].Class = "Ground" },
		"outside range":    func(f *Frame) { f.Hostile[0].X = num(120000) },
		"no ownship":       func(f *Frame) { f.Friendly = nil },
		"spectating":       func(f *Frame) { f.SelfID = 0 },
		"no position":      func(f *Frame) { f.Hostile[0].Z = nil },
		"no hostiles":      func(f *Frame) { f.Hostile = nil },
		"unknown protocol": func(f *Frame) { f.Version = 1 },
	} {
		t.Run(label, func(t *testing.T) {
			f := demoFrame()
			edit(&f)
			if _, ok := freshEngine().process(f, time.Now()); ok {
				t.Fatal("unexpected callout")
			}
		})
	}
}
func TestCooldownAndUpdate(t *testing.T) {
	e := freshEngine()
	f := demoFrame()
	now := time.Now()
	if _, ok := e.process(f, now); !ok {
		t.Fatal("first call missing")
	}
	f.Hostile[0].X = num(18520)
	if _, ok := e.process(f, now.Add(4*time.Second)); ok {
		t.Fatal("spammed call")
	}
	if _, ok := e.process(f, now.Add(31*time.Second)); ok {
		t.Fatal("unchanged call")
	}
	f.Hostile[0].X = num(2500)
	if _, ok := e.process(f, now.Add(32*time.Second)); !ok {
		t.Fatal("updated call missing")
	}
	f.Sim = 60
	e.process(f, now.Add(33*time.Second))
	f.Sim = 0
	if _, ok := e.process(f, now.Add(34*time.Second)); !ok {
		t.Fatal("did not recover from new level")
	}
}
func TestNewContactsSpacingAndPriority(t *testing.T) {
	e := freshEngine()
	f := demoFrame()
	now := time.Now()
	near := f.Hostile[0]
	near.ID = 3
	near.X = num(18520)
	f.Hostile = append(f.Hostile, near)
	if c, ok := e.process(f, now); !ok || c.id != 3 {
		t.Fatalf("priority: %#v %v", c, ok)
	}
	if _, ok := e.process(f, now.Add(time.Second)); ok {
		t.Fatal("global gap ignored")
	}
	if c, ok := e.process(f, now.Add(11*time.Second)); !ok || c.id != 2 {
		t.Fatalf("next call: %#v %v", c, ok)
	}
}
func TestTCP(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		c, e := l.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		fmt.Fprintln(c, "this is not JSON")
		fmt.Fprint(c, `{"v":2,"t":22,"selfId":17,"friendly":[{"id":17,"x":1,"y":500,"z":1}],"hostile":[{"id":18,"cls":"Aircraft","x":1,"y":3000,"z":18521,`)
		fmt.Fprintln(c, `"hdg":180,"spd":190,"live":true,"age":0.1}]}`)
	}()
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var out []Contact
	if err = stream(c, freshEngine(), func(c Contact) { out = append(out, c) }); err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].bearing != 0 || out[0].distance != 10 || out[0].aspect != "hot" {
		t.Fatal(out)
	}
}
