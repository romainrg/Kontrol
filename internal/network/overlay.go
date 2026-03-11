package network

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

type Peer struct {
	PublicKey      string    `json:"public_key"`
	Endpoint      string    `json:"endpoint"`
	AllowedIPs    string    `json:"allowed_ips"`
	LastHandshake time.Time `json:"last_handshake"`
}

type OverlayManager struct {
	subnet string
	logger zerolog.Logger
}

func NewOverlayManager(subnet string, logger zerolog.Logger) *OverlayManager {
	return &OverlayManager{
		subnet: subnet,
		logger: logger.With().Str("component", "overlay").Logger(),
	}
}

func (o *OverlayManager) SetupInterface(ctx context.Context, privateKey string, listenPort int) error {
	o.logger.Info().Int("listen_port", listenPort).Msg("setting up WireGuard interface")

	if err := runCmd(ctx, "ip", "link", "add", "wg0", "type", "wireguard"); err != nil {
		if !strings.Contains(err.Error(), "already exists") {
			return fmt.Errorf("creating wg0 interface: %w", err)
		}
		o.logger.Debug().Msg("wg0 interface already exists")
	}

	cmd := exec.CommandContext(ctx, "wg", "set", "wg0",
		"private-key", "/dev/stdin",
		"listen-port", strconv.Itoa(listenPort),
	)
	cmd.Stdin = strings.NewReader(privateKey)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("configuring wg0: %s: %w", stderr.String(), err)
	}

	if err := runCmd(ctx, "ip", "addr", "add", o.subnet, "dev", "wg0"); err != nil {
		if !strings.Contains(err.Error(), "already") {
			return fmt.Errorf("assigning address to wg0: %w", err)
		}
	}

	if err := runCmd(ctx, "ip", "link", "set", "wg0", "up"); err != nil {
		return fmt.Errorf("bringing wg0 up: %w", err)
	}

	o.logger.Info().Msg("WireGuard interface wg0 configured and up")
	return nil
}

func (o *OverlayManager) AddPeer(ctx context.Context, publicKey, endpoint, allowedIPs string) error {
	o.logger.Info().
		Str("public_key", publicKey[:8]+"...").
		Str("endpoint", endpoint).
		Str("allowed_ips", allowedIPs).
		Msg("adding WireGuard peer")

	args := []string{"set", "wg0", "peer", publicKey, "allowed-ips", allowedIPs}
	if endpoint != "" {
		args = append(args, "endpoint", endpoint)
	}
	args = append(args, "persistent-keepalive", "25")

	if err := runCmd(ctx, "wg", args...); err != nil {
		return fmt.Errorf("adding peer: %w", err)
	}

	o.logger.Info().Str("public_key", publicKey[:8]+"...").Msg("peer added")
	return nil
}

func (o *OverlayManager) RemovePeer(ctx context.Context, publicKey string) error {
	o.logger.Info().Str("public_key", publicKey[:8]+"...").Msg("removing WireGuard peer")

	if err := runCmd(ctx, "wg", "set", "wg0", "peer", publicKey, "remove"); err != nil {
		return fmt.Errorf("removing peer: %w", err)
	}

	o.logger.Info().Str("public_key", publicKey[:8]+"...").Msg("peer removed")
	return nil
}

func (o *OverlayManager) GetPeers(ctx context.Context) ([]Peer, error) {
	cmd := exec.CommandContext(ctx, "wg", "show", "wg0", "dump")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("wg show failed: %s: %w", stderr.String(), err)
	}

	var peers []Peer
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")

	// First line is the interface itself, skip it
	for i := 1; i < len(lines); i++ {
		line := lines[i]
		if line == "" {
			continue
		}

		// dump format: public-key	preshared-key	endpoint	allowed-ips	latest-handshake	transfer-rx	transfer-tx	persistent-keepalive
		fields := strings.Split(line, "\t")
		if len(fields) < 5 {
			o.logger.Warn().Str("line", line).Msg("unexpected wg dump format")
			continue
		}

		peer := Peer{
			PublicKey:  fields[0],
			Endpoint:   fields[2],
			AllowedIPs: fields[3],
		}

		if ts, err := strconv.ParseInt(fields[4], 10, 64); err == nil && ts > 0 {
			peer.LastHandshake = time.Unix(ts, 0)
		}

		peers = append(peers, peer)
	}

	return peers, nil
}

func runCmd(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %s: %w", name, strings.Join(args, " "), stderr.String(), err)
	}
	return nil
}
