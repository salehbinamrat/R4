package main

import (
	"log"
	"net/http"
	"time"

	"github.com/salehbinamrat/R4/modern/internal/web"
)

func main() {
	const addr = "127.0.0.1:8080"
	server := &http.Server{
		Addr: addr,
		Handler: web.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout: 30 * time.Second,
		MaxHeaderBytes: 16 << 10,
	}
	log.Printf("Najm Radius development preview: http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
