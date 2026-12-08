package main

import (
	"bytes"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"rsc.io/qr"
)

//go:embed web
var webFiles embed.FS

func staticFiles() http.Handler {
	sub, _ := fs.Sub(webFiles, "web")
	files := http.FileServer(http.FS(sub))
	return http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	}))
}

func page(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		b, err := webFiles.ReadFile("web/" + name)
		if err != nil {
			http.Error(w, "missing page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(b)
	}
}

func (a *App) deskHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", page("desk.html"))
	mux.Handle("/static/", staticFiles())
	mux.HandleFunc("/events", a.events)
	mux.HandleFunc("/preview.mjpg", a.preview)
	mux.HandleFunc("/qr.svg", a.qr)
	mux.HandleFunc("/api/", a.api)
	return mux
}

func (a *App) phoneHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", page("phone.html"))
	mux.Handle("/static/", staticFiles())
	mux.HandleFunc("/who", a.who)
	mux.HandleFunc("/ws", a.servePhone)
	return mux
}

func (a *App) keyOK(r *http.Request) bool {
	return subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("k")), []byte(a.token)) == 1
}

func (a *App) who(w http.ResponseWriter, r *http.Request) {
	if !a.keyOK(r) {
		http.Error(w, "old link", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"pc": a.pc})
}

func (a *App) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	ch := a.watch()
	defer a.unwatch(ch)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		b, _ := json.Marshal(a.snapshot())
		fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
		select {
		case <-r.Context().Done():
			return
		case <-ch:
		case <-tick.C:
		}
	}
}

func (a *App) preview(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
	w.Header().Set("Cache-Control", "no-cache")
	tick := time.NewTicker(80 * time.Millisecond)
	defer tick.Stop()
	var last []byte
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
		}
		jpg := a.latestJPEG()
		if len(jpg) == 0 || (len(last) > 0 && &jpg[0] == &last[0]) {
			continue
		}
		last = jpg
		fmt.Fprintf(w, "--frame\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", len(jpg))
		w.Write(jpg)
		w.Write([]byte("\r\n"))
		flusher.Flush()
	}
}

func (a *App) qr(w http.ResponseWriter, r *http.Request) {
	svg, err := qrSVG(a.url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Write(svg)
}

func (a *App) api(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.Header.Get("X-Loaner") != "1" {
		http.Error(w, "nope", http.StatusForbidden)
		return
	}
	switch strings.TrimPrefix(r.URL.Path, "/api/") {
	case "install":
		go a.install(true)
	case "uninstall":
		go a.install(false)
	case "fit":
		var body struct{ Fit string }
		json.NewDecoder(r.Body).Decode(&body)
		a.setFit(body.Fit)
	case "startup":
		var body struct{ On bool }
		json.NewDecoder(r.Body).Decode(&body)
		a.setStartup(body.On)
	case "quit":
		w.WriteHeader(http.StatusNoContent)
		go func() {
			time.Sleep(200 * time.Millisecond)
			a.shutdown()
			os.Exit(0)
		}()
		return
	default:
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func qrSVG(text string) ([]byte, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	n := code.Size
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-2 -2 %d %d" shape-rendering="crispEdges"><path fill="#1d1a16" d="`, n+4, n+4)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if code.Black(x, y) {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x, y)
			}
		}
	}
	b.WriteString(`"/></svg>`)
	return b.Bytes(), nil
}
