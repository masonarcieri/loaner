package main

import (
	"crypto/tls"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const phonePort = 47801

//go:embed web
var webFiles embed.FS

func main() {
	dir := dataDir()
	logTo(dir)
	ip := bestLanAddr()
	cert, err := loadCert(dir, lanAddrs())
	if err != nil {
		log.Fatal("cert: ", err)
	}
	token := loadToken(dir)
	app := newApp(dir, fmt.Sprintf("https://%s:%d/phone.html?k=%s", ip, phonePort, token), token)
	go app.pump()

	sub, _ := fs.Sub(webFiles, "web")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/ws", app.servePhone)
	srv := &http.Server{
		Addr:      fmt.Sprintf(":%d", phonePort),
		Handler:   mux,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
	}
	log.Println("open", app.url, "on your phone")
	log.Fatal(srv.ListenAndServeTLS("", ""))
}

func dataDir() string {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "loaner")
	os.MkdirAll(dir, 0o755)
	return dir
}

func logTo(dir string) {
	f, err := os.Create(filepath.Join(dir, "loaner.log"))
	if err != nil {
		return
	}
	log.SetOutput(io.MultiWriter(os.Stderr, f))
}
