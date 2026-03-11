package agent

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

type HealthProber struct {
	logger zerolog.Logger
}

func NewHealthProber(logger zerolog.Logger) *HealthProber {
	return &HealthProber{
		logger: logger.With().Str("component", "healthprober").Logger(),
	}
}

func (p *HealthProber) ProbeTCP(ctx context.Context, host string, port int, timeout time.Duration) (bool, error) {
	addr := fmt.Sprintf("%s:%d", host, port)
	p.logger.Debug().Str("addr", addr).Dur("timeout", timeout).Msg("probing TCP")

	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		p.logger.Debug().Err(err).Str("addr", addr).Msg("TCP probe failed")
		return false, nil
	}
	conn.Close()

	p.logger.Debug().Str("addr", addr).Msg("TCP probe succeeded")
	return true, nil
}

func (p *HealthProber) ProbeHTTP(ctx context.Context, url string, timeout time.Duration) (bool, int, error) {
	p.logger.Debug().Str("url", url).Dur("timeout", timeout).Msg("probing HTTP")

	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, 0, fmt.Errorf("creating HTTP probe request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		p.logger.Debug().Err(err).Str("url", url).Msg("HTTP probe failed")
		return false, 0, nil
	}
	defer resp.Body.Close()

	healthy := resp.StatusCode >= 200 && resp.StatusCode < 400
	p.logger.Debug().Str("url", url).Int("status", resp.StatusCode).Bool("healthy", healthy).Msg("HTTP probe result")

	return healthy, resp.StatusCode, nil
}
