package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18080", "listen address")
	webDir := flag.String("web-dir", "web", "directory containing browse.html")
	flag.Parse()

	app := NewApp(Config{Addr: *addr, WebDir: *webDir})
	server := &http.Server{
		Addr:    *addr,
		Handler: newMux(app),
	}
	log.Printf("schemaregistry listening on %s", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
