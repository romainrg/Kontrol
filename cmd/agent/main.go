package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/kontrol-sh/kontrol/internal/agent"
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
	// Setup zerolog with console writer for agent
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
	})

	log.Info().Str("version", version).Msg("starting kontrol-agent")

	// Parse server URL from command line (first argument)
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: kontrol-agent <registration-url>\n  example: kontrol-agent http://server:8080/v1/register/<token>")
	}

	serverURL := os.Args[1]

	// Parse registration URL to extract server base and token
	baseURL, token, err := parseRegistrationURL(serverURL)
	if err != nil {
		return fmt.Errorf("parsing registration URL: %w", err)
	}

	log.Info().Str("server", baseURL).Str("token", token[:min(8, len(token))]+"...").Msg("registration target")

	// Get host IP from environment
	hostIP := os.Getenv("KONTROL_AGENT_IP")
	if hostIP == "" {
		return fmt.Errorf("KONTROL_AGENT_IP environment variable is required")
	}
	log.Info().Str("host_ip", hostIP).Msg("host IP configured")

	// Setup graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Create and run agent using the internal agent package
	logger := log.With().Str("host_ip", hostIP).Logger()
	a := agent.NewAgent(baseURL, token, logger)

	if err := a.Run(ctx); err != nil {
		return fmt.Errorf("agent: %w", err)
	}

	log.Info().Msg("kontrol-agent stopped gracefully")
	return nil
}

// parseRegistrationURL extracts the server base URL and token from a registration URL
// like http://server:8080/v1/register/TOKEN
func parseRegistrationURL(rawURL string) (baseURL, token string, err error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", fmt.Errorf("invalid URL %q: %w", rawURL, err)
	}

	// Extract token from path: /v1/register/<TOKEN>
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(segments) < 3 || segments[1] != "register" {
		return "", "", fmt.Errorf("expected URL path /v1/register/<token>, got %q", u.Path)
	}
	token = segments[len(segments)-1]

	// Base URL is everything before /v1/register
	u.Path = path.Dir(path.Dir(u.Path))
	if u.Path == "." {
		u.Path = ""
	}
	baseURL = u.String()

	return baseURL, token, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
