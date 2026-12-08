package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/base32"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed assets/slate.png
var slatePNG []byte

type phoneInfo struct {
	Device string    `json:"device"`
	Facing string    `json:"facing"`
	Since  time.Time `json:"since"`
	Paused bool      `json:"paused"`
}

type state struct {
	PC         string     `json:"pc"`
	URL        string     `json:"url"`
	Supported  bool       `json:"supported"`
	Installed  bool       `json:"installed"`
	Installing bool       `json:"installing"`
	Problem    string     `json:"problem"`
	Phone      *phoneInfo `json:"phone"`
	InUse      bool       `json:"inUse"`
	FPS        float64    `json:"fps"`
	Fit        string     `json:"fit"`
	Startup    bool       `json:"startup"`
	CanStartup bool       `json:"canStartup"`
}

type App struct {
	dir   string
	token string
	url   string
	pc    string
	slate []byte

	mu         sync.Mutex
	cam        *camera
	camTried   time.Time
	installed  bool
	installing bool
	problem    string
	camProblem string
	fit        string
	phone      *phoneConn
	info       *phoneInfo
	fps        float64
	inUse      bool
	latest     []byte

	frames   chan []byte
	watchers map[chan struct{}]struct{}
}

func newApp(dir, url, token string) *App {
	host, _ := os.Hostname()
	a := &App{
		dir:      dir,
		token:    token,
		url:      url,
		pc:       host,
		fit:      "fit",
		frames:   make(chan []byte, 1),
		watchers: map[chan struct{}]struct{}{},
	}
	if err := placeCamDLL(dir); err != nil {
		log.Println("couldn't write camera dll:", err)
	}
	a.installed = camInstalled(dir)
	if slate, err := newConverter().fromImage(slatePNG); err == nil {
		a.slate = slate
	}
	return a
}

func loadToken(dir string) string {
	path := filepath.Join(dir, "token")
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) >= 8 {
		return strings.TrimSpace(string(b))
	}
	raw := make([]byte, 10)
	rand.Read(raw)
	token := strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw))
	os.WriteFile(path, []byte(token), 0o600)
	return token
}

func (a *App) snapshot() state {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := state{
		PC:         a.pc,
		URL:        a.url,
		Supported:  camSupported(),
		Installed:  a.installed,
		Installing: a.installing,
		Problem:    a.problem,
		InUse:      a.inUse,
		FPS:        a.fps,
		Fit:        a.fit,
		Startup:    startsWithWindows(),
		CanStartup: camSupported(),
	}
	if s.Problem == "" && a.installed {
		s.Problem = a.camProblem
	}
	if a.info != nil {
		info := *a.info
		s.Phone = &info
	}
	return s
}

func (a *App) watch() chan struct{} {
	ch := make(chan struct{}, 1)
	a.mu.Lock()
	a.watchers[ch] = struct{}{}
	a.mu.Unlock()
	return ch
}

func (a *App) unwatch(ch chan struct{}) {
	a.mu.Lock()
	delete(a.watchers, ch)
	a.mu.Unlock()
}

func (a *App) notify() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for ch := range a.watchers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (a *App) pushFrame(data []byte) {
	a.mu.Lock()
	a.latest = data
	a.mu.Unlock()
	select {
	case a.frames <- data:
	default:
		select {
		case <-a.frames:
		default:
		}
		a.frames <- data
	}
}

func (a *App) latestJPEG() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.latest
}

func (a *App) pump() {
	conv := newConverter()
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	var lastFrame time.Time
	count, window := 0, time.Now()
	for {
		select {
		case data := <-a.frames:
			bgr, err := conv.fromJPEG(data)
			if err != nil {
				continue
			}
			a.send(bgr)
			lastFrame = time.Now()
			count++
		case <-tick.C:
			if time.Since(lastFrame) > time.Second && a.slate != nil {
				a.send(a.slate)
			}
			if since := time.Since(window); since >= time.Second {
				a.setFPS(float64(count) / since.Seconds())
				count, window = 0, time.Now()
			}
		}
	}
}

func (a *App) send(bgr []byte) {
	cam := a.camera()
	if cam == nil {
		return
	}
	cam.Send(bgr)
	inUse := cam.InUse()
	a.mu.Lock()
	changed := inUse != a.inUse
	a.inUse = inUse
	a.mu.Unlock()
	if changed {
		a.notify()
	}
}

func (a *App) camera() *camera {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cam != nil || !camSupported() || time.Since(a.camTried) < 3*time.Second {
		return a.cam
	}
	a.camTried = time.Now()
	cam, err := openCamera(a.dir)
	if err != nil {
		a.camProblem = err.Error()
		return nil
	}
	a.cam, a.camProblem = cam, ""
	return cam
}

func (a *App) setFPS(fps float64) {
	a.mu.Lock()
	changed := fmt.Sprintf("%.0f", fps) != fmt.Sprintf("%.0f", a.fps)
	a.fps = fps
	a.mu.Unlock()
	if changed {
		a.notify()
	}
}

func (a *App) install(add bool) {
	a.mu.Lock()
	if a.installing {
		a.mu.Unlock()
		return
	}
	a.installing, a.problem = true, ""
	a.mu.Unlock()
	a.notify()

	err := installCamera(a.dir, add)
	if err == nil {
		deadline := time.Now().Add(90 * time.Second)
		for time.Now().Before(deadline) && camInstalled(a.dir) != add {
			time.Sleep(500 * time.Millisecond)
		}
	}

	a.mu.Lock()
	a.installing = false
	a.installed = camInstalled(a.dir)
	switch {
	case declined(err):
		a.problem = "Windows didn't get permission to change the camera."
	case err != nil:
		a.problem = "Couldn't change the camera: " + err.Error()
	case a.installed != add:
		a.problem = "Windows didn't finish setting up the camera."
	}
	a.mu.Unlock()
	a.notify()
}

func (a *App) setFit(fit string) {
	if fit != "fit" && fit != "fill" {
		return
	}
	a.mu.Lock()
	a.fit = fit
	phone := a.phone
	a.mu.Unlock()
	if phone != nil {
		phone.sendConfig(a)
	}
	a.notify()
}

func (a *App) setStartup(on bool) {
	if err := startWithWindows(on); err != nil {
		log.Println("startup:", err)
	}
	a.notify()
}

func (a *App) shutdown() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cam != nil {
		a.cam.Close()
		a.cam = nil
	}
}
