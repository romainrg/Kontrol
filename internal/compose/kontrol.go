package compose

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// KontrolFile represents a parsed kontrol-compose.yml.
type KontrolFile struct {
	Version  string                     `yaml:"version"`
	Services map[string]KontrolService  `yaml:"services"`
}

// KontrolService represents Kontrol-specific service configuration
// that extends the docker-compose service definition.
type KontrolService struct {
	Scale           int                    `yaml:"scale,omitempty"`
	UpgradeStrategy *KontrolUpgradeStrategy `yaml:"upgrade_strategy,omitempty"`
	HealthCheck     *KontrolHealthCheck    `yaml:"health_check,omitempty"`
	SchedulingRules []KontrolSchedulingRule `yaml:"scheduling_rules,omitempty"`
	Labels          map[string]string      `yaml:"labels,omitempty"`
	IsLB            bool                   `yaml:"is_lb,omitempty"`
	LBConfig        *KontrolLBConfig       `yaml:"lb_config,omitempty"`
	SidekickOf      string                 `yaml:"sidekick_of,omitempty"`
}

// KontrolUpgradeStrategy defines the rolling upgrade behavior.
type KontrolUpgradeStrategy struct {
	BatchSize  int  `yaml:"batch_size,omitempty"`
	IntervalMS int  `yaml:"interval_ms,omitempty"`
	StartFirst bool `yaml:"start_first,omitempty"`
}

// KontrolHealthCheck defines health check parameters.
type KontrolHealthCheck struct {
	Port               int    `yaml:"port"`
	Protocol           string `yaml:"protocol"`
	Path               string `yaml:"path,omitempty"`
	IntervalMS         int    `yaml:"interval_ms,omitempty"`
	TimeoutMS          int    `yaml:"timeout_ms,omitempty"`
	HealthyThreshold   int    `yaml:"healthy_threshold,omitempty"`
	UnhealthyThreshold int    `yaml:"unhealthy_threshold,omitempty"`
	Strategy           string `yaml:"strategy,omitempty"`
}

// KontrolSchedulingRule defines affinity/anti-affinity scheduling.
type KontrolSchedulingRule struct {
	Type     string `yaml:"type"`
	Field    string `yaml:"field"`
	Operator string `yaml:"operator"`
	Value    string `yaml:"value"`
}

// KontrolLBConfig defines load balancer configuration.
type KontrolLBConfig struct {
	PortRules      []KontrolLBPortRule `yaml:"port_rules"`
	SSLTermination bool                `yaml:"ssl_termination,omitempty"`
	Certs          []KontrolCert       `yaml:"certs,omitempty"`
}

// KontrolLBPortRule defines a single load balancer routing rule.
type KontrolLBPortRule struct {
	SourcePort int    `yaml:"source_port"`
	TargetPort int    `yaml:"target_port"`
	Protocol   string `yaml:"protocol"`
	Service    string `yaml:"service,omitempty"`
	Hostname   string `yaml:"hostname,omitempty"`
	Path       string `yaml:"path,omitempty"`
}

// KontrolCert references a TLS certificate.
type KontrolCert struct {
	Name string `yaml:"name"`
}

// ParseKontrolCompose parses a kontrol-compose.yml from raw YAML bytes.
func ParseKontrolCompose(data []byte) (*KontrolFile, error) {
	var kf KontrolFile
	if err := yaml.Unmarshal(data, &kf); err != nil {
		return nil, fmt.Errorf("parsing kontrol-compose YAML: %w", err)
	}
	if kf.Services == nil {
		kf.Services = make(map[string]KontrolService)
	}
	return &kf, nil
}
