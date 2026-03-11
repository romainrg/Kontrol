package events

import (
	"encoding/json"
	"time"
)

// Host events
const (
	HostHeartbeat    = "host.heartbeat"
	HostConnected    = "host.connected"
	HostDisconnected = "host.disconnected"
)

// Container events
const (
	ContainerCreate       = "container.create"
	ContainerStart        = "container.start"
	ContainerStop         = "container.stop"
	ContainerRemove       = "container.remove"
	ContainerRestart      = "container.restart"
	ContainerCreateReply  = "container.create.reply"
	ContainerStartReply   = "container.start.reply"
	ContainerStopReply    = "container.stop.reply"
	ContainerRemoveReply  = "container.remove.reply"
	ContainerRestartReply = "container.restart.reply"
)

// Health events
const (
	HealthCheckProbe  = "healthcheck.probe"
	HealthCheckResult = "healthcheck.result"
	HealthChanged     = "health.changed"
)

// Service events
const (
	ServiceScale         = "service.scale"
	ServiceUpgrade       = "service.upgrade"
	ServiceRollback      = "service.rollback"
	ServiceFinishUpgrade = "service.finishupgrade"
)

// Image events
const (
	ImagePull      = "image.pull"
	ImagePullReply = "image.pull.reply"
)

// Exec events
const (
	ExecRun = "exec.run"
)

// System events
const (
	SystemReconcile = "system.reconcile"
)

type Message struct {
	Type      string          `json:"type"`
	ReplyTo   string          `json:"reply_to,omitempty"`
	Data      json.RawMessage `json:"data,omitempty"`
	Success   *bool           `json:"success,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
}
