package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/HenriBlacksmith/go-model/internal/adapters/database"
	"github.com/HenriBlacksmith/go-model/internal/api"
	"github.com/HenriBlacksmith/go-model/internal/api/middlewares"
)

func main() {
	slog.SetDefault(middlewares.NewAuditLogger(os.Stdout))

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL must be set")
	}
	baseURL := os.Getenv("API_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := database.OpenPostgres(ctx, dsn)
	cancel()
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Printf("close database connection: %v", err)
		}
	}()

	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(database.NewUserRepository(db), baseURL),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("go-model listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
