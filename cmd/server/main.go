// Comando server: a API do Osamu.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/eduahcb/osamu/internal/envfile"
	"github.com/eduahcb/osamu/internal/server/api"
	"github.com/eduahcb/osamu/internal/server/auth"
	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/clidist"
	"github.com/eduahcb/osamu/internal/server/hub"
	"github.com/eduahcb/osamu/internal/server/library"
	"github.com/eduahcb/osamu/internal/server/orchestrator"
	"github.com/eduahcb/osamu/internal/server/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run só lê a configuração, monta as peças e inicia.
func run() error {
	if err := envfile.Load(".env"); err != nil {
		return err
	}

	// SIGTERM é o que o air envia antes de reiniciar.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := env("OSAMU_DATABASE_URL", "postgres://osamu:osamu@127.0.0.1:5432/osamu?sslmode=disable")
	// Só escuta na própria máquina.
	addr := env("OSAMU_ADDR", "127.0.0.1:8080")

	// Origens da tela autorizadas a chamar a API pelo navegador.
	var origins []string
	for _, o := range strings.Split(env("OSAMU_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}

	st, err := store.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer st.Close()

	runs := orchestrator.New(st)
	if err := runs.Recover(ctx); err != nil {
		return err
	}
	boards := board.NewService(st)
	boards.OnQueued = func() {
		runs.Changes.Publish()
		runs.Wake()
	}

	// Endereço público do server (o callback do Google volta para ele) e da tela.
	publicURL := strings.TrimRight(env("OSAMU_PUBLIC_URL", "http://localhost:8080"), "/")
	login := &api.Auth{
		Service: auth.NewService(st, auth.Config{
			ClientID:     os.Getenv("OSAMU_GOOGLE_CLIENT_ID"),
			ClientSecret: os.Getenv("OSAMU_GOOGLE_CLIENT_SECRET"),
			RedirectURL:  publicURL + "/api/auth/google/callback",
			Issuer:       os.Getenv("OSAMU_OIDC_ISSUER"),
		}),
		WebURL: env("OSAMU_WEB_URL", "http://localhost:5173"),
		Secure: strings.HasPrefix(publicURL, "https://"),
	}
	if n, err := login.Service.PurgeExpired(ctx); err != nil {
		return err
	} else if n > 0 {
		slog.Info("expired sessions removed", "count", n)
	}
	if !login.Service.Configured() {
		slog.Warn("google login is not configured: set OSAMU_GOOGLE_CLIENT_ID and OSAMU_GOOGLE_CLIENT_SECRET")
	}

	// O runner entra com a chave de API do dono.
	runner := hub.Handler(ctx, runs,
		func(ctx context.Context, key string) (string, error) {
			u, err := login.Service.AuthenticateKey(ctx, key)
			return u.Email, err
		})

	// Um banco novo já tem dois agentes (dev-plan e dev-implement) para testar o fluxo.
	lib := library.NewService(st)
	if n, err := lib.SeedAgents(ctx); err != nil {
		return err
	} else if n > 0 {
		slog.Info("sample agents created", "count", n)
	}

	// A CLI é entregue pelo próprio server: o install.sh e os binários da pasta.
	cli := &clidist.Dist{Dir: os.Getenv("OSAMU_DOWNLOADS_DIR"), PublicURL: publicURL, WebURL: login.WebURL}
	if cli.Dir == "" {
		slog.Warn("no CLI builds to download: set OSAMU_DOWNLOADS_DIR")
	}

	handler, err := api.WithCORS(cli.Handler(api.New(ctx, boards, lib, runs, runner, login)), origins)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// ListenAndServe bloqueia, então roda em outra goroutine.
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "address", "http://"+addr)

	select {
	case err := <-failed:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		// Desligamento gracioso: termina as requisições em andamento.
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
