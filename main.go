package main

import (
	"crypto/rand"
	"crypto/tls"
	"embed"
	"encoding/base32"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const phonePort = 47801

//go:embed web
var webFiles embed.FS

func main() {
	dir := dataDir()
	cert, err := loadCert(dir, lanAddrs())
	if err != nil {
		log.Fatal("cert: ", err)
	}
	token := loadToken(dir)
	sub, _ := fs.Sub(webFiles, "web")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/ws", phoneSocket(token))
	srv := &http.Server{
		Addr:      fmt.Sprintf(":%d", phonePort),
		Handler:   mux,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
	}
	log.Printf("open https://%s:%d/phone.html?k=%s on your phone", bestLanAddr(), phonePort, token)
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
