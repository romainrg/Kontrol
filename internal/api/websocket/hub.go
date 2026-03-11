package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"

	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/store"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingInterval   = 54 * time.Second
	maxMessageSize = 512 * 1024
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type AgentConn struct {
	HostID uuid.UUID
	Conn   *websocket.Conn
	Send   chan []byte
}

type SubscriberConn struct {
	EnvID uuid.UUID
	Conn  *websocket.Conn
	Send  chan []byte
}

type Hub struct {
	agents      map[uuid.UUID]*AgentConn
	subscribers map[uuid.UUID][]*SubscriberConn
	store       store.Store
	eventBus    events.Bus
	logger      zerolog.Logger
	mu          sync.RWMutex
}

func NewHub(store store.Store, eventBus events.Bus, logger zerolog.Logger) *Hub {
	return &Hub{
		agents:      make(map[uuid.UUID]*AgentConn),
		subscribers: make(map[uuid.UUID][]*SubscriberConn),
		store:       store,
		eventBus:    eventBus,
		logger:      logger.With().Str("component", "ws-hub").Logger(),
	}
}

func (h *Hub) Run(ctx context.Context) {
	h.logger.Info().Msg("WebSocket hub started")

	h.eventBus.SubscribeAll(func(msg events.Message) {
		h.broadcastEventToAllSubscribers(msg)
	})

	<-ctx.Done()
	h.logger.Info().Msg("WebSocket hub stopping")

	h.mu.Lock()
	defer h.mu.Unlock()

	for hostID, ac := range h.agents {
		close(ac.Send)
		ac.Conn.Close()
		delete(h.agents, hostID)
	}

	for envID, subs := range h.subscribers {
		for _, sc := range subs {
			close(sc.Send)
			sc.Conn.Close()
		}
		delete(h.subscribers, envID)
	}
}

func (h *Hub) RegisterAgent(hostID uuid.UUID, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if existing, ok := h.agents[hostID]; ok {
		h.logger.Warn().Str("host_id", hostID.String()).Msg("replacing existing agent connection")
		close(existing.Send)
		existing.Conn.Close()
	}

	ac := &AgentConn{
		HostID: hostID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}
	h.agents[hostID] = ac

	h.logger.Info().Str("host_id", hostID.String()).Msg("agent registered")

	h.eventBus.Publish(events.Message{
		Type:      events.HostConnected,
		Timestamp: time.Now(),
	})
}

func (h *Hub) UnregisterAgent(hostID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if ac, ok := h.agents[hostID]; ok {
		close(ac.Send)
		ac.Conn.Close()
		delete(h.agents, hostID)

		h.logger.Info().Str("host_id", hostID.String()).Msg("agent unregistered")

		h.eventBus.Publish(events.Message{
			Type:      events.HostDisconnected,
			Timestamp: time.Now(),
		})
	}
}

func (h *Hub) SendToHost(hostID uuid.UUID, msg events.Message) error {
	h.mu.RLock()
	ac, ok := h.agents[hostID]
	h.mu.RUnlock()

	if !ok {
		return fmt.Errorf("no agent connection for host %s", hostID)
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshaling message: %w", err)
	}

	select {
	case ac.Send <- data:
		h.logger.Debug().
			Str("host_id", hostID.String()).
			Str("type", msg.Type).
			Msg("message sent to agent")
		return nil
	default:
		return fmt.Errorf("agent send buffer full for host %s", hostID)
	}
}

func (h *Hub) BroadcastToSubscribers(envID uuid.UUID, msg events.Message) {
	h.mu.RLock()
	subs := h.subscribers[envID]
	h.mu.RUnlock()

	if len(subs) == 0 {
		return
	}

	data, err := json.Marshal(msg)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to marshal broadcast message")
		return
	}

	for _, sc := range subs {
		select {
		case sc.Send <- data:
		default:
			h.logger.Warn().Str("env_id", envID.String()).Msg("subscriber send buffer full")
		}
	}
}

func (h *Hub) broadcastEventToAllSubscribers(msg events.Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	for _, subs := range h.subscribers {
		for _, sc := range subs {
			select {
			case sc.Send <- data:
			default:
			}
		}
	}
}

func (h *Hub) HandleAgentWS(w http.ResponseWriter, r *http.Request) {
	hostIDStr := r.URL.Query().Get("host_id")
	token := r.URL.Query().Get("token")

	if hostIDStr == "" || token == "" {
		http.Error(w, `{"error":"host_id and token are required"}`, http.StatusBadRequest)
		return
	}

	hostID, err := uuid.Parse(hostIDStr)
	if err != nil {
		http.Error(w, `{"error":"invalid host_id"}`, http.StatusBadRequest)
		return
	}

	host, err := h.store.GetHost(r.Context(), hostID)
	if err != nil {
		h.logger.Error().Err(err).Str("host_id", hostIDStr).Msg("host lookup failed")
		http.Error(w, `{"error":"host not found"}`, http.StatusNotFound)
		return
	}

	if host.RegistrationToken != token {
		http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error().Err(err).Msg("websocket upgrade failed")
		return
	}

	h.RegisterAgent(hostID, conn)

	go h.agentWritePump(hostID)
	go h.agentReadPump(hostID)
}

func (h *Hub) agentReadPump(hostID uuid.UUID) {
	h.mu.RLock()
	ac, ok := h.agents[hostID]
	h.mu.RUnlock()
	if !ok {
		return
	}

	defer h.UnregisterAgent(hostID)

	ac.Conn.SetReadLimit(maxMessageSize)
	ac.Conn.SetReadDeadline(time.Now().Add(pongWait))
	ac.Conn.SetPongHandler(func(string) error {
		ac.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := ac.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				h.logger.Error().Err(err).Str("host_id", hostID.String()).Msg("agent read error")
			}
			return
		}

		var msg events.Message
		if err := json.Unmarshal(message, &msg); err != nil {
			h.logger.Warn().Err(err).Str("host_id", hostID.String()).Msg("invalid message from agent")
			continue
		}

		h.logger.Debug().
			Str("host_id", hostID.String()).
			Str("type", msg.Type).
			Msg("received message from agent")

		h.eventBus.Publish(msg)
	}
}

func (h *Hub) agentWritePump(hostID uuid.UUID) {
	h.mu.RLock()
	ac, ok := h.agents[hostID]
	h.mu.RUnlock()
	if !ok {
		return
	}

	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case message, ok := <-ac.Send:
			if !ok {
				ac.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			ac.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := ac.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				h.logger.Error().Err(err).Str("host_id", hostID.String()).Msg("agent write error")
				return
			}
		case <-ticker.C:
			ac.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := ac.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *Hub) HandleSubscribeWS(w http.ResponseWriter, r *http.Request) {
	envIDStr := r.URL.Query().Get("environment_id")
	if envIDStr == "" {
		http.Error(w, `{"error":"environment_id is required"}`, http.StatusBadRequest)
		return
	}

	envID, err := uuid.Parse(envIDStr)
	if err != nil {
		http.Error(w, `{"error":"invalid environment_id"}`, http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error().Err(err).Msg("websocket upgrade failed")
		return
	}

	sc := &SubscriberConn{
		EnvID: envID,
		Conn:  conn,
		Send:  make(chan []byte, 256),
	}

	h.mu.Lock()
	h.subscribers[envID] = append(h.subscribers[envID], sc)
	h.mu.Unlock()

	h.logger.Info().Str("env_id", envID.String()).Msg("subscriber connected")

	go h.subscriberWritePump(sc)
	go h.subscriberReadPump(sc)
}

func (h *Hub) subscriberReadPump(sc *SubscriberConn) {
	defer h.removeSubscriber(sc)

	sc.Conn.SetReadLimit(maxMessageSize)
	sc.Conn.SetReadDeadline(time.Now().Add(pongWait))
	sc.Conn.SetPongHandler(func(string) error {
		sc.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := sc.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				h.logger.Error().Err(err).Str("env_id", sc.EnvID.String()).Msg("subscriber read error")
			}
			return
		}
	}
}

func (h *Hub) subscriberWritePump(sc *SubscriberConn) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case message, ok := <-sc.Send:
			if !ok {
				sc.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			sc.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := sc.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				h.logger.Error().Err(err).Str("env_id", sc.EnvID.String()).Msg("subscriber write error")
				return
			}
		case <-ticker.C:
			sc.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := sc.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *Hub) removeSubscriber(sc *SubscriberConn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	sc.Conn.Close()

	subs := h.subscribers[sc.EnvID]
	for i, s := range subs {
		if s == sc {
			h.subscribers[sc.EnvID] = append(subs[:i], subs[i+1:]...)
			break
		}
	}

	if len(h.subscribers[sc.EnvID]) == 0 {
		delete(h.subscribers, sc.EnvID)
	}

	h.logger.Info().Str("env_id", sc.EnvID.String()).Msg("subscriber disconnected")
}
