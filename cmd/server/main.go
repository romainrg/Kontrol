package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/kontrol-sh/kontrol/internal/api"
	"github.com/kontrol-sh/kontrol/internal/api/websocket"
	"github.com/kontrol-sh/kontrol/internal/auth"
	"github.com/kontrol-sh/kontrol/internal/config"
	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/orchestrator"
	"github.com/kontrol-sh/kontrol/internal/store/postgres"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		log.Fatal().Err(err).Msg("fatal error")
	}
}

func run() error {
	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// 2. Setup zerolog (ConsoleWriter for dev, JSON for prod based on LOG_LEVEL)
	setupLogger(cfg.LogLevel)
	log.Info().Str("version", version).Msg("starting kontrol-server")

	// 3. Connect to PostgreSQL
	ctx := context.Background()
	store, err := postgres.New(ctx, cfg.DBUrl)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer store.Close()
	log.Info().Msg("connected to PostgreSQL")

	// 4. Run migrations
	if err := store.RunMigrations("migrations"); err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}
	log.Info().Msg("database migrations applied")

	// 5. Create event bus
	eventBus := events.NewBus()
	log.Info().Msg("event bus created")

	// 5b. Seed default admin user and environment if none exists
	localAuth := auth.NewLocalAuth(store)
	if err := seedDefaults(ctx, store, localAuth); err != nil {
		log.Warn().Err(err).Msg("failed to seed defaults")
	}

	// 6. Create JWT service
	jwtService := auth.NewJWTService(cfg.SecretKey)
	log.Info().Msg("auth services initialized")

	// 7. Create WebSocket hub
	logger := log.With().Str("component", "server").Logger()
	wsHub := websocket.NewHub(store, eventBus, logger)
	log.Info().Msg("WebSocket hub created")

	// 8. Create scheduler, reconciler, healthchecker
	scheduler := orchestrator.NewScheduler(store, logger)
	reconciler := orchestrator.NewReconciler(store, eventBus, scheduler, wsHub, logger)
	healthChecker := orchestrator.NewHealthChecker(store, eventBus, wsHub, logger)
	log.Info().Msg("orchestrator components created")

	// 9. Create chi router with all handlers
	router := api.NewRouter(store, jwtService, eventBus, logger)

	// Mount WebSocket endpoints on the router
	router.Get("/v1/connectbackend", wsHub.HandleAgentWS)
	router.Get("/v1/subscribe", wsHub.HandleSubscribeWS)
	log.Info().Msg("HTTP router configured")

	// 10. Create HTTP server
	addr := fmt.Sprintf(":%d", cfg.HTTPPort)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Setup graceful shutdown (signal.NotifyContext SIGINT/SIGTERM)
	shutdownCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// 11. Start reconciler and healthchecker
	reconciler.Start(shutdownCtx)
	log.Info().Msg("reconciler started")

	healthChecker.Start(shutdownCtx)
	log.Info().Msg("health checker started")

	// 12. Start WebSocket hub
	go wsHub.Run(shutdownCtx)
	log.Info().Msg("WebSocket hub started")

	// Start HTTP server in a goroutine
	errCh := make(chan error, 1)
	go func() {
		log.Info().Str("addr", addr).Msg("HTTP server listening")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("http server: %w", err)
		}
	}()

	// 13. Block until shutdown signal, then drain connections
	select {
	case err := <-errCh:
		return err
	case <-shutdownCtx.Done():
		log.Info().Msg("shutdown signal received")
	}

	// Graceful shutdown: drain connections
	drainCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Info().Msg("draining HTTP connections...")
	if err := srv.Shutdown(drainCtx); err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}

	log.Info().Msg("kontrol-server stopped gracefully")
	return nil
}

func seedDefaults(ctx context.Context, s *postgres.PgStore, localAuth *auth.LocalAuth) error {
	// Seed admin user
	_, err := s.GetUserByLogin(ctx, "admin")
	if err != nil {
		_, err = localAuth.CreateUser(ctx, "admin", "kontrol", "Admin", "admin@kontrol.local", true)
		if err != nil {
			return fmt.Errorf("creating default admin: %w", err)
		}
		log.Info().Msg("default admin user created (login: admin / password: kontrol)")
	}

	// Seed default environment
	envs, err := s.ListEnvironments(ctx)
	if err != nil {
		return fmt.Errorf("listing environments: %w", err)
	}
	if len(envs) == 0 {
		env := &models.Environment{
			Name:          "Default",
			Description:   "Default environment",
			State:         models.EnvironmentActive,
			Orchestration: "kontrol",
		}
		if err := s.CreateEnvironment(ctx, env); err != nil {
			return fmt.Errorf("creating default environment: %w", err)
		}
		log.Info().Str("id", env.ID.String()).Msg("default environment created")
	}

	return nil
}

func setupLogger(level string) {
	lvl, err := zerolog.ParseLevel(strings.ToLower(level))
	if err != nil {
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)

	if lvl == zerolog.DebugLevel || lvl == zerolog.TraceLevel {
		log.Logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
		})
	} else {
		log.Logger = zerolog.New(os.Stderr).With().Timestamp().Logger()
	}
}
