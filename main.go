package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

const (
	deskPort  = 47800
	phonePort = 47801
)

func main() {
	register := flag.String("register", "", "")
	unregister := flag.String("unregister", "", "")
	quiet := flag.Bool("quiet", false, "don't open the window")
	flag.Parse()

	if *register != "" {
		os.Exit(runRegister(*register, true))
	}
	if *unregister != "" {
		os.Exit(runRegister(*unregister, false))
	}

	dir := dataDir()
	logTo(dir)

	deskURL := fmt.Sprintf("http://127.0.0.1:%d", deskPort)
	deskLn, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", deskPort))
	if err != nil {
		openWindow(deskURL)
		return
	}

	ip := bestLanAddr()
	cert, err := loadCert(dir, lanAddrs())
	if err != nil {
		log.Fatal("cert: ", err)
	}
	phoneLn, err := tls.Listen("tcp", fmt.Sprintf(":%d", phonePort), &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		log.Fatal("phone port: ", err)
	}

	token := loadToken(dir)
	app := newApp(dir, fmt.Sprintf("https://%s:%d/?k=%s", ip, phonePort, token), token)
	go app.pump()

	go serve(deskLn, app.deskHandler())
	go serve(phoneLn, app.phoneHandler())
	log.Println("desk", deskURL, "phone", app.url)

	if !*quiet {
		openWindow(deskURL)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	app.shutdown()
}

func serve(ln net.Listener, h http.Handler) {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Println("server:", err)
	}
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
