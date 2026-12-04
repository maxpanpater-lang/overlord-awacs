package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type Track struct {
	ID      uint32   `json:"id"`
	Class   string   `json:"cls"`
	X       *float64 `json:"x"`
	Y       *float64 `json:"y"`
	Z       *float64 `json:"z"`
	Heading *float64 `json:"hdg"`
	Speed   *float64 `json:"spd"`
	Live    bool     `json:"live"`
	Age     *float64 `json:"age"`
}
type Frame struct {
	Version  int     `json:"v"`
	Sim      float64 `json:"t"`
	SelfID   uint32  `json:"selfId"`
	Friendly []Track `json:"friendly"`
	Hostile  []Track `json:"hostile"`
}
type Contact struct {
	id                          uint32
	bearing, distance, altitude int
	aspect                      string
	nm                          float64
}

func norm(x float64) float64     { return math.Mod(math.Mod(x, 360)+360, 360) }
func delta(a, b float64) float64 { return math.Abs(norm(a-b+180) - 180) }
func hasPosition(t Track) bool   { return t.X != nil && t.Y != nil && t.Z != nil }
func contact(own, target Track) Contact {
	dx, dz := *target.X-*own.X, *target.Z-*own.Z
	b := norm(math.Atan2(dx, dz) * 180 / math.Pi)
	nm := math.Hypot(dx, dz) / 1852
	aspect := ""
	// Target course relative to the line from that aircraft back to the player.
	if target.Heading != nil && target.Speed != nil && *target.Speed >= 25 && nm >= 0.1 {
		d := delta(*target.Heading, b+180)
		switch {
		case d <= 30:
			aspect = "hot"
		case d >= 150:
			aspect = "cold"
		case math.Abs(d-90) <= 20:
			aspect = "beaming"
		default:
			aspect = "flanking"
		}
	}
	return Contact{target.ID, int(math.Round(b)) % 360, int(math.Round(nm)), int(math.Round(math.Max(0, *target.Y) * 3.280839895 / 1000)), aspect, nm}
}
func (c Contact) text() string {
	s := fmt.Sprintf("Overlord, single contact. BRAA %03d for %d, angels %d", c.bearing, c.distance, c.altitude)
	if c.aspect != "" {
		s += ", " + c.aspect
	}
	return s + "."
}
func (c Contact) spoken() string {
	names := strings.Fields("zero one two three four five six seven eight niner")
	parts := []string{}
	for _, d := range fmt.Sprintf("%03d", c.bearing) {
		parts = append(parts, names[d-'0'])
	}
	s := fmt.Sprintf("Overlord. Single contact. Bra. %s, for %d. Angels %d", strings.Join(parts, " "), c.distance, c.altitude)
	if c.aspect != "" {
		s += ", " + c.aspect
	}
	return s + "."
}

type Seen struct {
	last, observed time.Time
	called         Contact
}
type Engine struct {
	maxNM       float64
	gap, repeat time.Duration
	history     map[uint32]Seen
	last        time.Time
	self        uint32
	sim         float64
}

func (e *Engine) reset() {
	e.history = make(map[uint32]Seen)
	e.last = time.Time{}
	e.self = 0
	e.sim = 0
}
func (e *Engine) process(f Frame, now time.Time) (Contact, bool) {
	if f.Version != 2 || f.SelfID == 0 {
		e.reset()
		return Contact{}, false
	}
	if e.history == nil || e.self != f.SelfID || f.Sim+2 < e.sim {
		e.reset()
		e.self = f.SelfID
	}
	e.sim = f.Sim
	var own Track
	for _, t := range f.Friendly {
		if t.ID == f.SelfID && hasPosition(t) {
			own = t
			break
		}
	}
	if own.ID == 0 {
		return Contact{}, false
	}
	for id, s := range e.history {
		if now.Sub(s.observed) > 30*time.Second {
			delete(e.history, id)
		}
	}
	var best Contact
	ok := false
	bestScore := math.Inf(1)
	for _, t := range f.Hostile {
		if t.ID == 0 || t.ID == f.SelfID || !strings.EqualFold(t.Class, "Aircraft") || !hasPosition(t) || !t.Live || (t.Age != nil && (*t.Age < 0 || *t.Age > 2)) {
			continue
		}
		c := contact(own, t)
		if c.nm > e.maxNM {
			continue
		}
		s := e.history[t.ID]
		s.observed = now
		e.history[t.ID] = s
		if now.Sub(e.last) < e.gap {
			continue
		}
		if !s.last.IsZero() {
			if now.Sub(s.last) < e.repeat {
				continue
			}
			changed := abs(c.distance-s.called.distance) >= 10 || abs(c.altitude-s.called.altitude) >= 4 ||
				delta(float64(c.bearing), float64(s.called.bearing)) >= 35 ||
				(c.aspect == "hot" && s.called.aspect != "hot")
			if !changed {
				continue
			}
		}
		score := c.nm
		if c.aspect == "hot" {
			score -= 5
		}
		if score < bestScore || (score == bestScore && c.id < best.id) {
			bestScore = score
			best = c
			ok = true
		}
	}
	if ok {
		e.last = now
		e.history[best.id] = Seen{now, now, best}
	}
	return best, ok
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Full frames only, no writes to the game. A silent TCP connection times out.
func stream(c net.Conn, e *Engine, emit func(Contact)) error {
	return streamHook(c, e, emit, nil)
}
func streamHook(c net.Conn, e *Engine, emit func(Contact), observe func(Frame)) error {
	defer c.Close()
	e.reset()
	scanner := bufio.NewScanner(c)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	warned := false
	for {
		c.SetReadDeadline(time.Now().Add(20 * time.Second))
		if !scanner.Scan() {
			break
		}
		var f Frame
		if json.Unmarshal(scanner.Bytes(), &f) != nil {
			continue
		}
		if f.Version != 2 {
			if !warned {
				fmt.Println("Unsupported radar feed schema; expected v2.")
				warned = true
			}
		}
		if observe != nil {
			observe(f)
		}
		if hit, ok := e.process(f, time.Now()); ok {
			emit(hit)
		}
	}
	return scanner.Err()
}

type Speaker struct {
	in   io.WriteCloser
	done chan struct{}
}

func startVoice(volume int) *Speaker {
	if runtime.GOOS != "windows" {
		return nil
	}
	script := fmt.Sprintf(`$ErrorActionPreference='Stop'; Add-Type -AssemblyName System.Speech; $s=New-Object System.Speech.Synthesis.SpeechSynthesizer; $s.Volume=%d; $s.Rate=1; $v=$s.GetInstalledVoices()|Where-Object {$_.Enabled -and $_.VoiceInfo.Culture.TwoLetterISOLanguageName -eq 'en'}|Select-Object -First 1; if($v){$s.SelectVoice($v.VoiceInfo.Name)}; try {while($null -ne ($line=[Console]::ReadLine())){$s.Speak($line)}} finally {$s.Dispose()}`, volume)
	root := os.Getenv("SystemRoot")
	if root == "" {
		fmt.Fprintln(os.Stderr, "Windows speech unavailable: missing SystemRoot")
		return nil
	}
	cmd := exec.Command(root+`\System32\WindowsPowerShell\v1.0\powershell.exe`, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Voice unavailable:", err)
		return nil
	}
	if err = cmd.Start(); err != nil {
		in.Close()
		fmt.Fprintln(os.Stderr, "Voice unavailable:", err)
		return nil
	}
	s := &Speaker{in: in, done: make(chan struct{})}
	go func() {
		defer close(s.done)
		if err := cmd.Wait(); err != nil {
			fmt.Fprintln(os.Stderr, "Voice stopped; text callouts remain on:", err)
		}
	}()
	return s
}
func (s *Speaker) say(line string) {
	if s == nil {
		return
	}
	select {
	case <-s.done:
		return
	default:
	}
	// Speech takes less than the default callout interval. Wait for readiness during demo.
	if _, err := fmt.Fprintln(s.in, line); err != nil {
		return
	}
}
func (s *Speaker) stop() {
	if s != nil {
		s.in.Close()
		<-s.done
	}
}
func num(n float64) *float64 { return &n }
func demoFrame() Frame {
	return Frame{Version: 2, Sim: 1, SelfID: 1,
		Friendly: []Track{{ID: 1, X: num(0), Y: num(2500), Z: num(0)}},
		Hostile:  []Track{{ID: 2, Class: "Aircraft", X: num(27780), Y: num(4267), Z: num(0), Heading: num(270), Speed: num(230), Live: true, Age: num(0.1)}}}
}
func main() {
	port := flag.Int("port", 7070, "Radar Data Export port on 127.0.0.1")
	maxNM := flag.Float64("range", 55, "maximum horizontal callout distance in nautical miles")
	gap := flag.Int("gap", 10, "minimum seconds between any two callouts")
	repeat := flag.Int("repeat", 30, "minimum seconds before an update on the same contact")
	volume := flag.Int("volume", 80, "Windows voice volume (0-100)")
	mute := flag.Bool("mute", false, "text only")
	demo := flag.Bool("demo", false, "play one synthetic callout without the game")
	panelMode := flag.Bool("panel", runtime.GOOS == "windows", "open local graphical panel")
	noOpen := flag.Bool("no-open", false, "do not launch a browser in panel mode")
	flag.Parse()
	if *port < 1 || *port > 65535 || math.IsNaN(*maxNM) || math.IsInf(*maxNM, 0) || *maxNM <= 0 || *gap < 5 || *gap > 3600 || *repeat < 1 || *repeat > 3600 || *volume < 0 || *volume > 100 {
		fmt.Fprintln(os.Stderr, "Invalid options. Use -help.")
		os.Exit(2)
	}
	if *panelMode {
		if *maxNM < 10 || *maxNM > 100 {
			fmt.Fprintln(os.Stderr, "Panel range must be 10–100 NM.")
			os.Exit(2)
		}
		if err := panel(*port, *maxNM, time.Duration(*gap)*time.Second, time.Duration(*repeat)*time.Second, !*noOpen, *demo); err != nil {
			reportStartup(err)
			os.Exit(1)
		}
		return
	}
	var voice *Speaker
	if !*mute {
		voice = startVoice(*volume)
	}
	defer voice.stop()
	e := &Engine{maxNM: *maxNM, gap: time.Duration(*gap) * time.Second, repeat: time.Duration(*repeat) * time.Second}
	emit := func(c Contact) { fmt.Println(c.text()); voice.say(c.spoken()) }
	if *demo {
		if c, ok := e.process(demoFrame(), time.Now()); ok {
			emit(c)
		}
		return
	}
	address := fmt.Sprintf("127.0.0.1:%d", *port)
	fmt.Printf("Nuclear Option AWACS v0.1 | %s | max %.0f NM | Ctrl+C to exit\n", address, *maxNM)
	if voice == nil && !*mute {
		fmt.Println("Speech unavailable; printing callouts only.")
	}
	waiting := false
	for {
		c, err := net.DialTimeout("tcp", address, 2*time.Second)
		if err == nil {
			waiting = false
			fmt.Println("Radar feed connected. Enter a match and an aircraft.")
			if err = stream(c, e, emit); err != nil {
				fmt.Println("Radar feed:", err)
			}
		}
		if !waiting {
			fmt.Println("Waiting for Radar Data Export...")
			waiting = true
		}
		time.Sleep(2 * time.Second)
	}
}
