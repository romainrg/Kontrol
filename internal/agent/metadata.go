package agent

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

const metadataListenAddr = "169.254.169.250:80"

type MetadataServer struct {
	agent  *Agent
	logger zerolog.Logger
	server *http.Server
}

func NewMetadataServer(agent *Agent, logger zerolog.Logger) *MetadataServer {
	return &MetadataServer{
		agent:  agent,
		logger: logger.With().Str("component", "metadata").Logger(),
	}
}

func (m *MetadataServer) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/self/container", m.handleSelfContainer)
	mux.HandleFunc("/self/service", m.handleSelfService)
	mux.HandleFunc("/self/stack", m.handleSelfStack)
	mux.HandleFunc("/services", m.handleServices)
	mux.HandleFunc("/services/", m.handleServiceByName)
	mux.HandleFunc("/containers", m.handleContainers)

	m.server = &http.Server{
		Addr:              metadataListenAddr,
		Handler:           mux,
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 5 * time.Second,
	}

	m.logger.Info().Str("addr", metadataListenAddr).Msg("starting metadata server")

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := m.server.Shutdown(shutdownCtx); err != nil {
			m.logger.Error().Err(err).Msg("metadata server shutdown error")
		}
	}()

	if err := m.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (m *MetadataServer) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func (m *MetadataServer) handleSelfContainer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.respondJSON(w, http.StatusOK, map[string]interface{}{
		"host_id":    m.agent.hostID.String(),
		"message":    "container metadata placeholder",
		"request_ip": r.RemoteAddr,
	})
}

func (m *MetadataServer) handleSelfService(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "service metadata placeholder",
	})
}

func (m *MetadataServer) handleSelfStack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "stack metadata placeholder",
	})
}

func (m *MetadataServer) handleServices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.respondJSON(w, http.StatusOK, map[string]interface{}{
		"services": []interface{}{},
		"message":  "services list placeholder",
	})
}

func (m *MetadataServer) handleServiceByName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimPrefix(r.URL.Path, "/services/")
	if name == "" {
		http.Error(w, "service name required", http.StatusBadRequest)
		return
	}

	m.respondJSON(w, http.StatusOK, map[string]interface{}{
		"name":    name,
		"message": "service metadata placeholder",
	})
}

func (m *MetadataServer) handleContainers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.respondJSON(w, http.StatusOK, map[string]interface{}{
		"containers": []interface{}{},
		"message":    "containers list placeholder",
	})
}
