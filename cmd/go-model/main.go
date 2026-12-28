package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/HenriBlacksmith/go-model/internal/adapters/auth"
	"github.com/HenriBlacksmith/go-model/internal/adapters/database"
	"github.com/HenriBlacksmith/go-model/internal/api"
	"github.com/HenriBlacksmith/go-model/internal/api/middlewares"
	"github.com/HenriBlacksmith/go-model/internal/config"
	"github.com/HenriBlacksmith/go-model/internal/core/ports"
)

func main() {
	slog.SetDefault(middlewares.NewAuditLogger(os.Stdout))

	settings, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := database.OpenPostgres(ctx, settings.Database.URL, settings.Database.PoolSize, settings.Database.PoolRecycle)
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

	var tokenVerifier ports.TokenVerifier
	if settings.Auth.Enabled {
		tokenVerifier = auth.NewVerifier(auth.VerifierConfig{
			Issuer:     settings.Auth.Issuer,
			JWKSURL:    settings.Auth.JWKSURL,
			ScopeClaim: settings.Auth.ScopeClaim,
			Audience:   settings.Auth.Audience,
		})
	}

	repository := database.NewUserRepository(db, settings.Database.URL)
	srv := &http.Server{
		Addr: settings.Server.Address,
		Handler: api.New(repository, repository, repository, tokenVerifier, api.Settings{
			BaseURL:           settings.API.BaseURL,
			DefaultPageSize:   settings.API.DefaultPageSize,
			ReleaseID:         settings.Server.ReleaseID,
			AuthEnabled:       settings.Auth.Enabled,
			AuditEnabled:      settings.Audit.Enabled,
			AuditExcludePaths: settings.Audit.ExcludePaths,
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("go-model listening on %s", settings.Server.Address)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Print(err)
	}
}
