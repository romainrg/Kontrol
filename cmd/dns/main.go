package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/rs/zerolog"

	"github.com/kontrol-sh/kontrol/internal/models"

	"github.com/google/uuid"
)

func main() {
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339}).
		With().Timestamp().Str("component", "kontrol-dns").Logger()

	serverURL := os.Getenv("KONTROL_SERVER_URL")
	if serverURL == "" {
		serverURL = "http://server:8080"
	}

	listenAddr := os.Getenv("KONTROL_DNS_LISTEN")
	if listenAddr == "" {
		listenAddr = ":53"
	}

	logger.Info().
		Str("server_url", serverURL).
		Str("listen", listenAddr).
		Msg("starting kontrol-dns")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := &dnsServer{
		serverURL:  serverURL,
		listenAddr: listenAddr,
		logger:     logger,
	}

	if err := srv.run(ctx); err != nil {
		logger.Fatal().Err(err).Msg("dns server failed")
	}
}

type dnsServer struct {
	serverURL  string
	listenAddr string
	logger     zerolog.Logger
}

func (s *dnsServer) run(ctx context.Context) error {
	pc, err := net.ListenPacket("udp", s.listenAddr)
	if err != nil {
		return fmt.Errorf("listen udp %s: %w", s.listenAddr, err)
	}
	defer pc.Close()

	s.logger.Info().Str("addr", s.listenAddr).Msg("DNS server listening")

	go func() {
		<-ctx.Done()
		pc.Close()
	}()

	buf := make([]byte, 4096)
	for {
		n, addr, err := pc.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				s.logger.Info().Msg("DNS server shutting down")
				return nil
			}
			s.logger.Error().Err(err).Msg("read error")
			continue
		}

		go s.handlePacket(pc, addr, buf[:n])
	}
}

func (s *dnsServer) handlePacket(pc net.PacketConn, addr net.Addr, data []byte) {
	if len(data) < 12 {
		return
	}

	// Parse minimal DNS query to extract the question name
	name, qtype, err := parseDNSQuestion(data)
	if err != nil {
		s.logger.Debug().Err(err).Msg("failed to parse DNS query")
		return
	}

	s.logger.Debug().Str("name", name).Uint16("qtype", qtype).Str("from", addr.String()).Msg("DNS query")

	// Only handle A records (type 1) for .kontrol.internal or short names
	if qtype != 1 {
		resp := buildDNSResponse(data, name, nil)
		pc.WriteTo(resp, addr)
		return
	}

	// Strip .kontrol.internal suffix if present
	lookupName := strings.TrimSuffix(name, ".kontrol.internal.")
	lookupName = strings.TrimSuffix(lookupName, ".")

	// TODO: Query Kontrol server API for service IPs
	// For now, return empty response
	_ = lookupName

	resp := buildDNSResponse(data, name, nil)
	pc.WriteTo(resp, addr)
}

// parseDNSQuestion extracts the question name and type from a DNS packet
func parseDNSQuestion(data []byte) (string, uint16, error) {
	if len(data) < 12 {
		return "", 0, fmt.Errorf("packet too short")
	}

	// Skip header (12 bytes), parse question name
	offset := 12
	var parts []string
	for offset < len(data) {
		length := int(data[offset])
		if length == 0 {
			offset++
			break
		}
		offset++
		if offset+length > len(data) {
			return "", 0, fmt.Errorf("name exceeds packet")
		}
		parts = append(parts, string(data[offset:offset+length]))
		offset += length
	}

	if offset+2 > len(data) {
		return "", 0, fmt.Errorf("no qtype")
	}

	qtype := uint16(data[offset])<<8 | uint16(data[offset+1])
	name := strings.Join(parts, ".") + "."

	return name, qtype, nil
}

// buildDNSResponse builds a minimal DNS response
func buildDNSResponse(query []byte, name string, ips []net.IP) []byte {
	resp := make([]byte, len(query))
	copy(resp, query)

	// Set response flags
	resp[2] = 0x81 // QR=1, Opcode=0, AA=1
	resp[3] = 0x80 // RA=1, RCODE=0

	answerCount := len(ips)
	resp[6] = byte(answerCount >> 8)
	resp[7] = byte(answerCount)

	// Append A records
	for _, ip := range ips {
		ip4 := ip.To4()
		if ip4 == nil {
			continue
		}
		// Name pointer to question
		resp = append(resp, 0xC0, 0x0C)
		// Type A (1)
		resp = append(resp, 0x00, 0x01)
		// Class IN (1)
		resp = append(resp, 0x00, 0x01)
		// TTL 5 seconds
		resp = append(resp, 0x00, 0x00, 0x00, 0x05)
		// RDLENGTH 4
		resp = append(resp, 0x00, 0x04)
		// IP address
		resp = append(resp, ip4[0], ip4[1], ip4[2], ip4[3])
	}

	return resp
}

// Unused for now but required by the import
var (
	_ = uuid.Nil
	_ models.ContainerState
)
