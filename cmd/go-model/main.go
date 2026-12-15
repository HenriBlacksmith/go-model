package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/HenriBlacksmith/go-model/internal/api"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("go-model listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
