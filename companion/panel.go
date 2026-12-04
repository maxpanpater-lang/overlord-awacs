package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed ui/*
var ui embed.FS

type panelCall struct {
	ID       uint64 `json:"id"`
	Text     string `json:"text"`
	Voice    string `json:"voice"`
	Bearing  string `json:"bearing"`
	Distance int    `json:"distance"`
	Altitude int    `json:"altitude"`
	Aspect   string `json:"aspect"`
	Time     string `json:"time"`
}
type panelState struct {
	sync.Mutex
	feed     string
	calls    []panelCall
	seq      uint64
	lastPoll time.Time
}

func (s *panelState) setFeed(v string) { s.Lock(); defer s.Unlock(); s.feed = v }
func (s *panelState) call(c Contact) {
	s.Lock()
	defer s.Unlock()
	s.seq++
	row := panelCall{s.seq, c.text(), c.spoken(), fmt.Sprintf("%03d", c.bearing), c.distance, c.altitude, c.aspect, time.Now().Format("15:04:05")}
	s.calls = append([]panelCall{row}, s.calls...)
	if len(s.calls) > 30 {
		s.calls = s.calls[:30]
	}
}

func openPanel(url string) error {
	if runtime.GOOS == "windows" {
		for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
			if root == "" {
				continue
			}
			edge := filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe")
			if _, err := os.Stat(edge); err == nil {
				if cmd := exec.Command(edge, "--app="+url); cmd.Start() == nil {
					return nil
				}
			}
		}
		return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", url).Start()
	}
	if runtime.GOOS == "darwin" {
		return exec.Command("open", url).Start()
	}
	return exec.Command("xdg-open", url).Start()
}

func panel(port int, initialRange float64, gap, repeat time.Duration, open bool, demoOnly bool) error {
	audio := &panelAudio{enabled: true, volume: 80, status: "idle", speak: nativeSpeech}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer l.Close()
	var raw [16]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return err
	}
	prefix := "/" + hex.EncodeToString(raw[:]) + "/"
	host := l.Addr().String()
	s := &panelState{feed: "waiting", calls: []panelCall{}, lastPoll: time.Now()}
	if demoOnly {
		s.feed = "demo"
	}
	var rangeNM atomic.Int64
	rangeNM.Store(int64(initialRange))
	mux := http.NewServeMux()
	mux.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "invalid host", 400)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		part := strings.TrimPrefix(r.URL.Path, prefix)
		if r.Method == "GET" {
			switch part {
			case "", "ui.css", "ui.js":
				files := map[string]string{"": "index.html", "ui.css": "ui.css", "ui.js": "ui.js"}
				types := map[string]string{"": "text/html", "ui.css": "text/css", "ui.js": "text/javascript"}
				b, _ := ui.ReadFile("ui/" + files[part])
				w.Header().Set("Content-Type", types[part]+"; charset=utf-8")
				w.Write(b)
				return
			case "state":
				s.Lock()
				s.lastPoll = time.Now()
				data := map[string]any{"calls": append([]panelCall{}, s.calls...), "feed": s.feed, "range": rangeNM.Load(), "radarPort": port}
				s.Unlock()
				enabled, volume, audioStatus := audio.state()
				data["audioEnabled"] = enabled
				data["volume"] = volume
				data["audioStatus"] = audioStatus
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(data)
				return
			}
		}
		if r.Method == "POST" && r.Header.Get("Origin") == "http://"+host && r.Header.Get("Content-Type") == "application/json" {
			switch part {
			case "audio":
				var cfg struct {
					Enabled bool `json:"enabled"`
					Volume  int  `json:"volume"`
					Test    bool `json:"test"`
				}
				if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&cfg) != nil || cfg.Volume < 0 || cfg.Volume > 100 {
					http.Error(w, "invalid audio settings", 400)
					return
				}
				audio.set(cfg.Enabled, cfg.Volume)
				if cfg.Test && cfg.Enabled {
					audio.enqueue("Overlord. Radio check.", true)
				}
				w.WriteHeader(204)
				return
			case "demo":
				f := demoFrame()
				audio.enqueue(contact(f.Friendly[0], f.Hostile[0]).spoken(), true)
				w.WriteHeader(204)
				return
			case "settings":
				var cfg struct {
					Range int64 `json:"range"`
				}
				if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&cfg) != nil || cfg.Range < 10 || cfg.Range > 100 {
					http.Error(w, "invalid range", 400)
					return
				}
				rangeNM.Store(cfg.Range)
				w.WriteHeader(204)
				return
			case "stop":
				audio.set(false, 0)
				w.WriteHeader(204)
				go func() { time.Sleep(100 * time.Millisecond); l.Close() }()
				return
			}
		}
		http.NotFound(w, r)
	})
	if !demoOnly {
		go func() {
			e := &Engine{maxNM: initialRange, gap: gap, repeat: repeat}
			for {
				conn, err := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.1:%d", port), 2*time.Second)
				if err == nil {
					s.setFeed("connected")
					_ = streamHook(conn, e, func(c Contact) { s.call(c); audio.enqueue(c.spoken(), false) }, func(f Frame) {
						e.maxNM = float64(rangeNM.Load())
						switch {
						case f.Version != 2:
							s.setFeed("unsupported")
						case f.SelfID == 0:
							s.setFeed("waiting-flight")
						default:
							s.setFeed("live")
						}
					})
				}
				s.setFeed("waiting")
				time.Sleep(2 * time.Second)
			}
		}()
	}
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			s.Lock()
			stale := time.Since(s.lastPoll) > 4*time.Minute
			s.Unlock()
			if stale {
				l.Close()
				return
			}
		}
	}()
	addr := "http://" + host + prefix
	log.Println(addr)
	if open {
		if err := openPanel(addr); err != nil {
			return err
		}
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 6 * time.Second, WriteTimeout: 6 * time.Second, MaxHeaderBytes: 8192}
	err = srv.Serve(l)
	if err != nil && !strings.Contains(err.Error(), "closed network connection") {
		return err
	}
	return nil
}
