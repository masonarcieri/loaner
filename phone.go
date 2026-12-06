package main

import (
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

func phoneSocket(token string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("k") != token {
			http.Error(w, "scan the code on your pc again", http.StatusForbidden)
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		conn.SetReadLimit(8 << 20)
		log.Println("phone connected")
		frames, start := 0, time.Now()
		for {
			kind, data, err := conn.Read(r.Context())
			if err != nil {
				log.Println("phone left")
				return
			}
			if kind != websocket.MessageBinary {
				continue
			}
			frames++
			if since := time.Since(start); since >= 2*time.Second {
				log.Printf("%.1f fps, %d kb a frame", float64(frames)/since.Seconds(), len(data)/1024)
				frames, start = 0, time.Now()
			}
		}
	}
}
