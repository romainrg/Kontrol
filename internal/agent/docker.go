package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/rs/zerolog"
)

type ContainerConfig struct {
	Name          string            `json:"name"`
	Image         string            `json:"image"`
	Env           map[string]string `json:"env"`
	Ports         []PortMapping     `json:"ports"`
	Volumes       []string          `json:"volumes"`
	Labels        map[string]string `json:"labels"`
	NetworkMode   string            `json:"network_mode"`
	RestartPolicy string            `json:"restart_policy"`
	Privileged    bool              `json:"privileged"`
}

type PortMapping struct {
	HostPort      int    `json:"host"`
	ContainerPort int    `json:"container"`
	Protocol      string `json:"proto"`
}

type ContainerInfo struct {
	DockerID string `json:"ID"`
	Name     string `json:"Names"`
	Image    string `json:"Image"`
	State    string `json:"State"`
	Pid      int    `json:"Pid"`
}

type AuthConfig struct {
	ServerAddress string `json:"server_address"`
	Username      string `json:"username"`
	Password      string `json:"password"`
}

type ContainerInspect struct {
	ID    string `json:"Id"`
	Name  string `json:"Name"`
	State struct {
		Status     string `json:"Status"`
		Running    bool   `json:"Running"`
		Pid        int    `json:"Pid"`
		ExitCode   int    `json:"ExitCode"`
		StartedAt  string `json:"StartedAt"`
		FinishedAt string `json:"FinishedAt"`
	} `json:"State"`
	Config struct {
		Image  string            `json:"Image"`
		Env    []string          `json:"Env"`
		Labels map[string]string `json:"Labels"`
	} `json:"Config"`
	NetworkSettings struct {
		IPAddress string `json:"IPAddress"`
	} `json:"NetworkSettings"`
}

type DockerClient struct {
	logger zerolog.Logger
}

func NewDockerClient(logger zerolog.Logger) *DockerClient {
	return &DockerClient{
		logger: logger.With().Str("component", "docker").Logger(),
	}
}

func (d *DockerClient) CreateContainer(ctx context.Context, config ContainerConfig) (string, error) {
	args := []string{"create"}

	if config.Name != "" {
		args = append(args, "--name", config.Name)
	}

	for k, v := range config.Env {
		args = append(args, "-e", fmt.Sprintf("%s=%s", k, v))
	}

	for _, p := range config.Ports {
		proto := p.Protocol
		if proto == "" {
			proto = "tcp"
		}
		args = append(args, "-p", fmt.Sprintf("%d:%d/%s", p.HostPort, p.ContainerPort, proto))
	}

	for _, v := range config.Volumes {
		args = append(args, "-v", v)
	}

	for k, v := range config.Labels {
		args = append(args, "--label", fmt.Sprintf("%s=%s", k, v))
	}

	if config.NetworkMode != "" {
		args = append(args, "--network", config.NetworkMode)
	}

	if config.RestartPolicy != "" {
		args = append(args, "--restart", config.RestartPolicy)
	}

	if config.Privileged {
		args = append(args, "--privileged")
	}

	args = append(args, config.Image)

	d.logger.Debug().Strs("args", args).Msg("creating container")

	cmd := exec.CommandContext(ctx, "docker", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("docker create failed: %s: %w", stderr.String(), err)
	}

	dockerID := strings.TrimSpace(stdout.String())
	d.logger.Info().Str("docker_id", dockerID).Str("image", config.Image).Msg("container created")
	return dockerID, nil
}

func (d *DockerClient) StartContainer(ctx context.Context, dockerID string) error {
	d.logger.Debug().Str("docker_id", dockerID).Msg("starting container")

	cmd := exec.CommandContext(ctx, "docker", "start", dockerID)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker start failed: %s: %w", stderr.String(), err)
	}

	d.logger.Info().Str("docker_id", dockerID).Msg("container started")
	return nil
}

func (d *DockerClient) StopContainer(ctx context.Context, dockerID string, timeout int) error {
	d.logger.Debug().Str("docker_id", dockerID).Int("timeout", timeout).Msg("stopping container")

	cmd := exec.CommandContext(ctx, "docker", "stop", "-t", fmt.Sprintf("%d", timeout), dockerID)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker stop failed: %s: %w", stderr.String(), err)
	}

	d.logger.Info().Str("docker_id", dockerID).Msg("container stopped")
	return nil
}

func (d *DockerClient) RemoveContainer(ctx context.Context, dockerID string, force bool) error {
	d.logger.Debug().Str("docker_id", dockerID).Bool("force", force).Msg("removing container")

	args := []string{"rm"}
	if force {
		args = append(args, "-f")
	}
	args = append(args, dockerID)

	cmd := exec.CommandContext(ctx, "docker", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker rm failed: %s: %w", stderr.String(), err)
	}

	d.logger.Info().Str("docker_id", dockerID).Msg("container removed")
	return nil
}

func (d *DockerClient) PullImage(ctx context.Context, image string, authConfig *AuthConfig) error {
	d.logger.Debug().Str("image", image).Msg("pulling image")

	args := []string{"pull", image}

	cmd := exec.CommandContext(ctx, "docker", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if authConfig != nil && authConfig.Username != "" {
		cmd.Env = append(cmd.Environ(),
			fmt.Sprintf("DOCKER_AUTH_CONFIG={\"auths\":{\"%s\":{\"username\":\"%s\",\"password\":\"%s\"}}}",
				authConfig.ServerAddress, authConfig.Username, authConfig.Password),
		)
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker pull failed: %s: %w", stderr.String(), err)
	}

	d.logger.Info().Str("image", image).Msg("image pulled")
	return nil
}

func (d *DockerClient) ListContainers(ctx context.Context) ([]ContainerInfo, error) {
	cmd := exec.CommandContext(ctx, "docker", "ps", "-a", "--format", "{{json .}}")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("docker ps failed: %s: %w", stderr.String(), err)
	}

	var containers []ContainerInfo
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		var info ContainerInfo
		if err := json.Unmarshal([]byte(line), &info); err != nil {
			d.logger.Warn().Err(err).Str("line", line).Msg("failed to parse container info")
			continue
		}
		containers = append(containers, info)
	}

	return containers, nil
}

func (d *DockerClient) InspectContainer(ctx context.Context, dockerID string) (*ContainerInspect, error) {
	cmd := exec.CommandContext(ctx, "docker", "inspect", dockerID)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("docker inspect failed: %s: %w", stderr.String(), err)
	}

	var results []ContainerInspect
	if err := json.Unmarshal(stdout.Bytes(), &results); err != nil {
		return nil, fmt.Errorf("parsing inspect output: %w", err)
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no inspect result for container %s", dockerID)
	}

	return &results[0], nil
}

func (d *DockerClient) ContainerLogs(ctx context.Context, dockerID string, follow bool, tail int) (io.ReadCloser, error) {
	args := []string{"logs"}
	if follow {
		args = append(args, "-f")
	}
	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}
	args = append(args, dockerID)

	cmd := exec.CommandContext(ctx, "docker", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("creating stdout pipe: %w", err)
	}

	cmd.Stderr = cmd.Stdout

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("docker logs failed: %w", err)
	}

	return &cmdReadCloser{cmd: cmd, reader: stdout}, nil
}

func (d *DockerClient) ExecInContainer(ctx context.Context, dockerID string, cmd []string) (io.ReadWriteCloser, error) {
	args := append([]string{"exec", "-i", dockerID}, cmd...)

	c := exec.CommandContext(ctx, "docker", args...)
	stdin, err := c.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("creating stdin pipe: %w", err)
	}

	stdout, err := c.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("creating stdout pipe: %w", err)
	}

	c.Stderr = c.Stdout

	if err := c.Start(); err != nil {
		return nil, fmt.Errorf("docker exec failed: %w", err)
	}

	return &execReadWriteCloser{
		cmd:    c,
		reader: stdout,
		writer: stdin,
	}, nil
}

type cmdReadCloser struct {
	cmd    *exec.Cmd
	reader io.ReadCloser
}

func (c *cmdReadCloser) Read(p []byte) (int, error) {
	return c.reader.Read(p)
}

func (c *cmdReadCloser) Close() error {
	_ = c.reader.Close()
	return c.cmd.Wait()
}

type execReadWriteCloser struct {
	cmd    *exec.Cmd
	reader io.ReadCloser
	writer io.WriteCloser
}

func (e *execReadWriteCloser) Read(p []byte) (int, error) {
	return e.reader.Read(p)
}

func (e *execReadWriteCloser) Write(p []byte) (int, error) {
	return e.writer.Write(p)
}

func (e *execReadWriteCloser) Close() error {
	_ = e.writer.Close()
	_ = e.reader.Close()
	return e.cmd.Wait()
}
