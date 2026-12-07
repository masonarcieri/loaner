package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

type phoneConn struct {
	conn   *websocket.Conn
	out    chan []byte
	cancel context.CancelFunc
}

type phoneMsg struct {
	T      string `json:"t"`
	Device string `json:"device"`
	Facing string `json:"facing"`
}

func (p *phoneConn) post(v any) {
	b, _ := json.Marshal(v)
	select {
	case p.out <- b:
	default:
	}
}

func (p *phoneConn) sendConfig(a *App) {
	a.mu.Lock()
	cfg := map[string]any{"t": "config", "fit": a.fit, "w": outW, "h": outH, "q": 0.72, "pc": a.pc}
	a.mu.Unlock()
	p.post(cfg)
}

func (a *App) servePhone(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("k") != a.token {
		http.Error(w, "scan the code on your pc again", http.StatusForbidden)
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(8 << 20)
	ctx, cancel := context.WithCancel(r.Context())
	p := &phoneConn{conn: conn, out: make(chan []byte, 8), cancel: cancel}
	a.attach(p)
	defer a.detach(p)
	defer conn.CloseNow()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case b := <-p.out:
				wctx, done := context.WithTimeout(ctx, 5*time.Second)
				err := conn.Write(wctx, websocket.MessageText, b)
				done()
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()
	p.sendConfig(a)

	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if kind == websocket.MessageBinary {
			a.pushFrame(data)
			continue
		}
		var m phoneMsg
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		a.phoneSaid(p, m)
	}
}

func (a *App) attach(p *phoneConn) {
	a.mu.Lock()
	old := a.phone
	a.phone = p
	a.info = &phoneInfo{Device: "phone", Since: time.Now()}
	a.mu.Unlock()
	if old != nil {
		old.post(map[string]string{"t": "replaced"})
		time.AfterFunc(300*time.Millisecond, old.cancel)
	}
	log.Println("phone connected")
	a.notify()
}

func (a *App) detach(p *phoneConn) {
	a.mu.Lock()
	if a.phone != p {
		a.mu.Unlock()
		return
	}
	a.phone, a.info, a.latest = nil, nil, nil
	a.mu.Unlock()
	log.Println("phone left")
	a.notify()
}

func (a *App) phoneSaid(p *phoneConn, m phoneMsg) {
	a.mu.Lock()
	if a.phone != p || a.info == nil {
		a.mu.Unlock()
		return
	}
	switch m.T {
	case "hello":
		if m.Device != "" {
			a.info.Device = m.Device
		}
		a.info.Facing = m.Facing
		a.info.Paused = false
	case "pause":
		a.info.Paused = true
	case "resume":
		a.info.Paused = false
	}
	a.mu.Unlock()
	a.notify()
}
