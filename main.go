package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const phonePort = 47801

func main() {
	dir := dataDir()
	cert, err := loadCert(dir, lanAddrs())
	if err != nil {
		log.Fatal("cert: ", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "loaner")
	})
	srv := &http.Server{
		Addr:      fmt.Sprintf(":%d", phonePort),
		Handler:   mux,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
	}
	log.Printf("open https://%s:%d on your phone", bestLanAddr(), phonePort)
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
