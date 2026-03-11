package network

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"text/template"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/rs/zerolog"
)

type LBStore interface {
	GetService(ctx context.Context, id uuid.UUID) (*models.Service, error)
	ListServicesByStack(ctx context.Context, stackID uuid.UUID) ([]*models.Service, error)
	ListHealthyContainersByService(ctx context.Context, serviceID uuid.UUID) ([]*models.Container, error)
}

type LBConfigGenerator struct {
	store  LBStore
	logger zerolog.Logger
}

func NewLBConfigGenerator(store LBStore, logger zerolog.Logger) *LBConfigGenerator {
	return &LBConfigGenerator{
		store:  store,
		logger: logger.With().Str("component", "lb").Logger(),
	}
}

type haproxyTemplateData struct {
	Frontends []haproxyFrontend
	Backends  []haproxyBackend
}

type haproxyFrontend struct {
	Name       string
	BindPort   int
	Protocol   string
	ACLs       []haproxyACL
	DefaultBk  string
}

type haproxyACL struct {
	Name       string
	Condition  string
	BackendRef string
}

type haproxyBackend struct {
	Name    string
	Servers []haproxyServer
	Mode    string
}

type haproxyServer struct {
	Name    string
	Address string
	Port    int
}

var haproxyConfigTmpl = template.Must(template.New("haproxy").Parse(`global
    daemon
    maxconn 4096
    log stdout format raw local0

defaults
    mode tcp
    timeout connect 5000ms
    timeout client 50000ms
    timeout server 50000ms
    log global
    option tcplog
    retries 3

{{- range .Frontends}}

frontend {{.Name}}
    bind *:{{.BindPort}}
    mode {{.Protocol}}
{{- range .ACLs}}
    acl {{.Name}} {{.Condition}}
    use_backend {{.BackendRef}} if {{.Name}}
{{- end}}
{{- if .DefaultBk}}
    default_backend {{.DefaultBk}}
{{- end}}
{{- end}}

{{- range .Backends}}

backend {{.Name}}
    mode {{.Mode}}
    balance roundrobin
{{- range .Servers}}
    server {{.Name}} {{.Address}}:{{.Port}} check
{{- end}}
{{- end}}
`))

func (g *LBConfigGenerator) GenerateConfig(ctx context.Context, serviceID uuid.UUID) (string, error) {
	svc, err := g.store.GetService(ctx, serviceID)
	if err != nil {
		return "", fmt.Errorf("getting LB service: %w", err)
	}

	if !svc.IsLB || svc.LBConfig == nil {
		return "", fmt.Errorf("service %s is not a load balancer", svc.Name)
	}

	g.logger.Info().Str("service", svc.Name).Int("port_rules", len(svc.LBConfig.PortRules)).Msg("generating HAProxy config")

	stackServices, err := g.store.ListServicesByStack(ctx, svc.StackID)
	if err != nil {
		return "", fmt.Errorf("listing stack services: %w", err)
	}

	serviceByName := make(map[string]*models.Service)
	for _, s := range stackServices {
		serviceByName[s.Name] = s
	}

	data := haproxyTemplateData{}

	for i, rule := range svc.LBConfig.PortRules {
		targetSvc, ok := serviceByName[rule.Service]
		if !ok {
			g.logger.Warn().Str("service", rule.Service).Msg("target service not found in stack")
			continue
		}

		containers, err := g.store.ListHealthyContainersByService(ctx, targetSvc.ID)
		if err != nil {
			g.logger.Warn().Err(err).Str("service", rule.Service).Msg("failed to list healthy containers")
			continue
		}

		backendName := fmt.Sprintf("bk_%s_%d", rule.Service, rule.TargetPort)
		frontendName := fmt.Sprintf("ft_%d", rule.SourcePort)

		mode := "tcp"
		if rule.Protocol == "http" || rule.Protocol == "https" {
			mode = "http"
		}

		frontend := haproxyFrontend{
			Name:     frontendName,
			BindPort: rule.SourcePort,
			Protocol: mode,
		}

		if rule.Hostname != "" {
			aclName := fmt.Sprintf("host_%d", i)
			frontend.ACLs = append(frontend.ACLs, haproxyACL{
				Name:       aclName,
				Condition:  fmt.Sprintf("hdr(host) -i %s", rule.Hostname),
				BackendRef: backendName,
			})
		}

		if rule.Path != "" {
			aclName := fmt.Sprintf("path_%d", i)
			frontend.ACLs = append(frontend.ACLs, haproxyACL{
				Name:       aclName,
				Condition:  fmt.Sprintf("path_beg %s", rule.Path),
				BackendRef: backendName,
			})
		}

		if len(frontend.ACLs) == 0 {
			frontend.DefaultBk = backendName
		}

		data.Frontends = append(data.Frontends, frontend)

		backend := haproxyBackend{
			Name: backendName,
			Mode: mode,
		}

		for j, ctr := range containers {
			if ctr.OverlayIP == "" {
				continue
			}
			backend.Servers = append(backend.Servers, haproxyServer{
				Name:    fmt.Sprintf("%s_%d", rule.Service, j),
				Address: ctr.OverlayIP,
				Port:    rule.TargetPort,
			})
		}

		data.Backends = append(data.Backends, backend)
	}

	var buf bytes.Buffer
	if err := haproxyConfigTmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("rendering HAProxy config: %w", err)
	}

	g.logger.Info().
		Int("frontends", len(data.Frontends)).
		Int("backends", len(data.Backends)).
		Msg("HAProxy config generated")

	return buf.String(), nil
}

func (g *LBConfigGenerator) ReloadHAProxy() error {
	g.logger.Info().Msg("reloading HAProxy")

	cmd := exec.Command("kill", "-USR2", "1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Fallback: try haproxy runtime socket
		sockCmd := exec.Command("sh", "-c", `echo "reload" | socat stdio unix-connect:/var/run/haproxy/admin.sock`)
		var sockStderr bytes.Buffer
		sockCmd.Stderr = &sockStderr
		if sockErr := sockCmd.Run(); sockErr != nil {
			return fmt.Errorf("HAProxy reload failed (SIGUSR2: %s, socket: %s)", stderr.String(), sockStderr.String())
		}
	}

	g.logger.Info().Msg("HAProxy reloaded")
	return nil
}
