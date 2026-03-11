package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"

	"github.com/kontrol-sh/kontrol/internal/events"
)

const (
	heartbeatInterval = 5 * time.Second
	writeWait         = 10 * time.Second
	pongWait          = 30 * time.Second
	pingInterval      = 25 * time.Second
	sendBufferSize    = 256
)

type Agent struct {
	serverURL string
	hostID    uuid.UUID
	token     string
	conn      *websocket.Conn
	docker    *DockerClient
	logger    zerolog.Logger
	stopCh    chan struct{}
	sendCh    chan []byte
	mu        sync.Mutex
}

type registrationResponse struct {
	HostID        uuid.UUID `json:"host_id"`
	EnvironmentID uuid.UUID `json:"environment_id"`
	WebSocketURL  string    `json:"websocket_url"`
}

func NewAgent(serverURL, token string, logger zerolog.Logger) *Agent {
	return &Agent{
		serverURL: strings.TrimRight(serverURL, "/"),
		token:     token,
		docker:    NewDockerClient(logger),
		logger:    logger.With().Str("component", "agent").Logger(),
		stopCh:    make(chan struct{}),
		sendCh:    make(chan []byte, sendBufferSize),
	}
}

func (a *Agent) Run(ctx context.Context) error {
	a.logger.Info().Str("server", a.serverURL).Msg("starting agent")

	reg, err := a.register(ctx)
	if err != nil {
		return fmt.Errorf("registration failed: %w", err)
	}

	a.hostID = reg.HostID
	a.logger = a.logger.With().Str("host_id", a.hostID.String()).Logger()
	a.logger.Info().Str("environment_id", reg.EnvironmentID.String()).Msg("registered with server")

	if err := a.connectWS(ctx); err != nil {
		return fmt.Errorf("websocket connection failed: %w", err)
	}
	defer a.conn.Close()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		a.readPump()
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		a.writePump()
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		a.heartbeatLoop(ctx)
	}()

	select {
	case <-ctx.Done():
		a.logger.Info().Msg("context cancelled, shutting down agent")
	case <-a.stopCh:
		a.logger.Info().Msg("stop signal received, shutting down agent")
	}

	a.mu.Lock()
	_ = a.conn.WriteMessage(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, "agent shutting down"))
	a.mu.Unlock()

	// Signal stop to goroutines (safe if already closed by readPump)
	select {
	case <-a.stopCh:
	default:
		close(a.stopCh)
	}

	wg.Wait()

	return nil
}

func (a *Agent) register(ctx context.Context) (*registrationResponse, error) {
	registerURL := fmt.Sprintf("%s/v1/register/%s", a.serverURL, a.token)
	a.logger.Debug().Str("url", registerURL).Msg("registering with server")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, registerURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending registration request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registration returned status %d", resp.StatusCode)
	}

	var reg registrationResponse
	if err := json.NewDecoder(resp.Body).Decode(&reg); err != nil {
		return nil, fmt.Errorf("decoding registration response: %w", err)
	}

	return &reg, nil
}

func (a *Agent) connectWS(ctx context.Context) error {
	u, err := url.Parse(a.serverURL)
	if err != nil {
		return fmt.Errorf("parsing server URL: %w", err)
	}

	scheme := "ws"
	if u.Scheme == "https" {
		scheme = "wss"
	}

	wsURL := fmt.Sprintf("%s://%s/v1/connectbackend?token=%s", scheme, u.Host, a.token)
	a.logger.Debug().Str("url", wsURL).Msg("connecting to websocket")

	headers := http.Header{}
	headers.Set("X-Host-ID", a.hostID.String())

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		return fmt.Errorf("dialing websocket: %w", err)
	}

	a.conn = conn
	a.logger.Info().Msg("websocket connected")
	return nil
}

func (a *Agent) readPump() {
	defer func() {
		select {
		case <-a.stopCh:
		default:
			close(a.stopCh)
		}
	}()

	a.conn.SetReadDeadline(time.Now().Add(pongWait))
	a.conn.SetPongHandler(func(string) error {
		a.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := a.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				a.logger.Error().Err(err).Msg("websocket read error")
			} else {
				a.logger.Debug().Err(err).Msg("websocket closed")
			}
			return
		}

		var msg events.Message
		if err := json.Unmarshal(message, &msg); err != nil {
			a.logger.Warn().Err(err).Str("raw", string(message)).Msg("invalid message format")
			continue
		}

		a.logger.Debug().Str("type", msg.Type).Msg("received message")
		a.dispatch(msg)
	}
}

func (a *Agent) dispatch(msg events.Message) {
	switch msg.Type {
	case events.ContainerCreate:
		go a.handleContainerCreate(msg)
	case events.ContainerStart:
		go a.handleContainerStart(msg)
	case events.ContainerStop:
		go a.handleContainerStop(msg)
	case events.ContainerRemove:
		go a.handleContainerRemove(msg)
	case events.ImagePull:
		go a.handleImagePull(msg)
	case events.ExecRun:
		go a.handleExec(msg)
	default:
		a.logger.Warn().Str("type", msg.Type).Msg("unknown message type")
	}
}

func (a *Agent) writePump() {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case message, ok := <-a.sendCh:
			if !ok {
				return
			}
			a.mu.Lock()
			a.conn.SetWriteDeadline(time.Now().Add(writeWait))
			err := a.conn.WriteMessage(websocket.TextMessage, message)
			a.mu.Unlock()
			if err != nil {
				a.logger.Error().Err(err).Msg("websocket write error")
				return
			}
		case <-ticker.C:
			a.mu.Lock()
			a.conn.SetWriteDeadline(time.Now().Add(writeWait))
			err := a.conn.WriteMessage(websocket.PingMessage, nil)
			a.mu.Unlock()
			if err != nil {
				a.logger.Error().Err(err).Msg("websocket ping error")
				return
			}
		case <-a.stopCh:
			return
		}
	}
}

func (a *Agent) heartbeatLoop(ctx context.Context) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			a.sendHeartbeat(ctx)
		case <-ctx.Done():
			return
		case <-a.stopCh:
			return
		}
	}
}

type heartbeatData struct {
	HostID     uuid.UUID       `json:"host_id"`
	CPUUsed    float64         `json:"cpu_used"`
	MemUsedMB  int             `json:"mem_used_mb"`
	DiskUsedGB int             `json:"disk_used_gb"`
	Containers []ContainerInfo `json:"containers"`
}

func (a *Agent) sendHeartbeat(ctx context.Context) {
	cpuUsed := collectCPUUsage()
	memUsed := collectMemUsage()
	diskUsed := collectDiskUsage()

	containers, err := a.docker.ListContainers(ctx)
	if err != nil {
		a.logger.Warn().Err(err).Msg("failed to list containers for heartbeat")
		containers = nil
	}

	data := heartbeatData{
		HostID:     a.hostID,
		CPUUsed:    cpuUsed,
		MemUsedMB:  memUsed,
		DiskUsedGB: diskUsed,
		Containers: containers,
	}

	raw, err := json.Marshal(data)
	if err != nil {
		a.logger.Error().Err(err).Msg("failed to marshal heartbeat")
		return
	}

	a.send(events.Message{
		Type:      events.HostHeartbeat,
		Data:      raw,
		Timestamp: time.Now(),
	})
}

func (a *Agent) send(msg events.Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		a.logger.Error().Err(err).Str("type", msg.Type).Msg("failed to marshal message")
		return
	}

	select {
	case a.sendCh <- data:
	default:
		a.logger.Warn().Str("type", msg.Type).Msg("send buffer full, dropping message")
	}
}

func (a *Agent) sendReply(replyType string, success bool, payload interface{}, errMsg string) {
	var data json.RawMessage
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			a.logger.Error().Err(err).Msg("failed to marshal reply payload")
			return
		}
		data = raw
	} else if errMsg != "" {
		raw, _ := json.Marshal(map[string]string{"error": errMsg})
		data = raw
	}

	a.send(events.Message{
		Type:      replyType,
		Data:      data,
		Success:   &success,
		Timestamp: time.Now(),
	})
}

type containerCreatePayload struct {
	ContainerID uuid.UUID       `json:"container_id"`
	Config      ContainerConfig `json:"config"`
}

type containerCreateResult struct {
	ContainerID uuid.UUID `json:"container_id"`
	DockerID    string    `json:"docker_id"`
}

func (a *Agent) handleContainerCreate(msg events.Message) {
	var payload containerCreatePayload
	if err := json.Unmarshal(msg.Data, &payload); err != nil {
		a.logger.Error().Err(err).Msg("invalid container.create payload")
		a.sendReply(events.ContainerCreateReply, false, nil, "invalid payload")
		return
	}

	a.logger.Info().Str("container_id", payload.ContainerID.String()).Str("image", payload.Config.Image).Msg("creating container")

	dockerID, err := a.docker.CreateContainer(context.Background(), payload.Config)
	if err != nil {
		a.logger.Error().Err(err).Msg("container create failed")
		a.sendReply(events.ContainerCreateReply, false, nil, err.Error())
		return
	}

	a.sendReply(events.ContainerCreateReply, true, containerCreateResult{
		ContainerID: payload.ContainerID,
		DockerID:    dockerID,
	}, "")
}

type containerActionPayload struct {
	ContainerID uuid.UUID `json:"container_id"`
	DockerID    string    `json:"docker_id"`
	Timeout     int       `json:"timeout,omitempty"`
	Force       bool      `json:"force,omitempty"`
}

func (a *Agent) handleContainerStart(msg events.Message) {
	var payload containerActionPayload
	if err := json.Unmarshal(msg.Data, &payload); err != nil {
		a.logger.Error().Err(err).Msg("invalid container.start payload")
		a.sendReply(events.ContainerStartReply, false, nil, "invalid payload")
		return
	}

	a.logger.Info().Str("docker_id", payload.DockerID).Msg("starting container")

	if err := a.docker.StartContainer(context.Background(), payload.DockerID); err != nil {
		a.logger.Error().Err(err).Msg("container start failed")
		a.sendReply(events.ContainerStartReply, false, nil, err.Error())
		return
	}

	a.sendReply(events.ContainerStartReply, true, map[string]interface{}{
		"container_id": payload.ContainerID,
		"docker_id":    payload.DockerID,
	}, "")
}

func (a *Agent) handleContainerStop(msg events.Message) {
	var payload containerActionPayload
	if err := json.Unmarshal(msg.Data, &payload); err != nil {
		a.logger.Error().Err(err).Msg("invalid container.stop payload")
		a.sendReply(events.ContainerStopReply, false, nil, "invalid payload")
		return
	}

	timeout := payload.Timeout
	if timeout == 0 {
		timeout = 10
	}

	a.logger.Info().Str("docker_id", payload.DockerID).Int("timeout", timeout).Msg("stopping container")

	if err := a.docker.StopContainer(context.Background(), payload.DockerID, timeout); err != nil {
		a.logger.Error().Err(err).Msg("container stop failed")
		a.sendReply(events.ContainerStopReply, false, nil, err.Error())
		return
	}

	a.sendReply(events.ContainerStopReply, true, map[string]interface{}{
		"container_id": payload.ContainerID,
		"docker_id":    payload.DockerID,
	}, "")
}

func (a *Agent) handleContainerRemove(msg events.Message) {
	var payload containerActionPayload
	if err := json.Unmarshal(msg.Data, &payload); err != nil {
		a.logger.Error().Err(err).Msg("invalid container.remove payload")
		a.sendReply(events.ContainerRemoveReply, false, nil, "invalid payload")
		return
	}

	a.logger.Info().Str("docker_id", payload.DockerID).Bool("force", payload.Force).Msg("removing container")

	if err := a.docker.RemoveContainer(context.Background(), payload.DockerID, payload.Force); err != nil {
		a.logger.Error().Err(err).Msg("container remove failed")
		a.sendReply(events.ContainerRemoveReply, false, nil, err.Error())
		return
	}

	a.sendReply(events.ContainerRemoveReply, true, map[string]interface{}{
		"container_id": payload.ContainerID,
		"docker_id":    payload.DockerID,
	}, "")
}

type imagePullPayload struct {
	Image      string      `json:"image"`
	AuthConfig *AuthConfig `json:"auth_config,omitempty"`
}

func (a *Agent) handleImagePull(msg events.Message) {
	var payload imagePullPayload
	if err := json.Unmarshal(msg.Data, &payload); err != nil {
		a.logger.Error().Err(err).Msg("invalid image.pull payload")
		a.sendReply(events.ImagePullReply, false, nil, "invalid payload")
		return
	}

	a.logger.Info().Str("image", payload.Image).Msg("pulling image")

	if err := a.docker.PullImage(context.Background(), payload.Image, payload.AuthConfig); err != nil {
		a.logger.Error().Err(err).Msg("image pull failed")
		a.sendReply(events.ImagePullReply, false, nil, err.Error())
		return
	}

	a.sendReply(events.ImagePullReply, true, map[string]string{
		"image": payload.Image,
	}, "")
}

type execPayload struct {
	DockerID string   `json:"docker_id"`
	Command  []string `json:"command"`
}

func (a *Agent) handleExec(msg events.Message) {
	var payload execPayload
	if err := json.Unmarshal(msg.Data, &payload); err != nil {
		a.logger.Error().Err(err).Msg("invalid exec.run payload")
		return
	}

	a.logger.Info().Str("docker_id", payload.DockerID).Strs("cmd", payload.Command).Msg("executing in container")

	rwc, err := a.docker.ExecInContainer(context.Background(), payload.DockerID, payload.Command)
	if err != nil {
		a.logger.Error().Err(err).Msg("exec failed")
		return
	}
	defer rwc.Close()

	buf := make([]byte, 4096)
	n, _ := rwc.Read(buf)
	a.logger.Debug().Str("output", string(buf[:n])).Msg("exec output")
}

func collectCPUUsage() float64 {
	if runtime.GOOS == "linux" {
		cmd := exec.Command("sh", "-c", `top -bn1 | grep "Cpu(s)" | awk '{print $2}'`)
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Run(); err == nil {
			if val, err := strconv.ParseFloat(strings.TrimSpace(out.String()), 64); err == nil {
				return val
			}
		}
	}
	return 0
}

func collectMemUsage() int {
	if runtime.GOOS == "linux" {
		cmd := exec.Command("sh", "-c", `free -m | awk 'NR==2{print $3}'`)
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Run(); err == nil {
			if val, err := strconv.Atoi(strings.TrimSpace(out.String())); err == nil {
				return val
			}
		}
	}
	return 0
}

func collectDiskUsage() int {
	if runtime.GOOS == "linux" {
		cmd := exec.Command("sh", "-c", `df -BG / | awk 'NR==2{print $3}' | tr -d 'G'`)
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Run(); err == nil {
			if val, err := strconv.Atoi(strings.TrimSpace(out.String())); err == nil {
				return val
			}
		}
	}
	return 0
}
