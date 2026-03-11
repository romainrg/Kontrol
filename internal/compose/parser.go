package compose

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// ComposeFile represents a parsed docker-compose.yml.
type ComposeFile struct {
	Version  string                    `yaml:"version"`
	Services map[string]ComposeService `yaml:"services"`
	Volumes  map[string]ComposeVolume  `yaml:"volumes,omitempty"`
	Networks map[string]ComposeNetwork `yaml:"networks,omitempty"`
}

// ComposeService represents a service definition in docker-compose.yml.
type ComposeService struct {
	Image       string            `yaml:"image"`
	Build       *ComposeBuild     `yaml:"build,omitempty"`
	Command     StringOrSlice     `yaml:"command,omitempty"`
	Entrypoint  StringOrSlice     `yaml:"entrypoint,omitempty"`
	Ports       []string          `yaml:"ports,omitempty"`
	Expose      []string          `yaml:"expose,omitempty"`
	Volumes     []string          `yaml:"volumes,omitempty"`
	Environment MapOrSlice        `yaml:"environment,omitempty"`
	EnvFile     StringOrSlice     `yaml:"env_file,omitempty"`
	Labels      MapOrSlice        `yaml:"labels,omitempty"`
	Links       []string          `yaml:"links,omitempty"`
	DependsOn   DependsOn         `yaml:"depends_on,omitempty"`
	NetworkMode string            `yaml:"network_mode,omitempty"`
	Networks    ServiceNetworks   `yaml:"networks,omitempty"`
	Restart     string            `yaml:"restart,omitempty"`
	Hostname    string            `yaml:"hostname,omitempty"`
	DomainName  string            `yaml:"domainname,omitempty"`
	DNS         StringOrSlice     `yaml:"dns,omitempty"`
	ExtraHosts  []string          `yaml:"extra_hosts,omitempty"`
	WorkingDir  string            `yaml:"working_dir,omitempty"`
	User        string            `yaml:"user,omitempty"`
	Privileged  bool              `yaml:"privileged,omitempty"`
	CapAdd      []string          `yaml:"cap_add,omitempty"`
	CapDrop     []string          `yaml:"cap_drop,omitempty"`
	Devices     []string          `yaml:"devices,omitempty"`
	Logging     *ComposeLogging   `yaml:"logging,omitempty"`
	HealthCheck *ComposeHC        `yaml:"healthcheck,omitempty"`
	Deploy      *ComposeDeploy    `yaml:"deploy,omitempty"`
	StdinOpen   bool              `yaml:"stdin_open,omitempty"`
	Tty         bool              `yaml:"tty,omitempty"`
	MemLimit    string            `yaml:"mem_limit,omitempty"`
	CPUs        string            `yaml:"cpus,omitempty"`
	Ulimits     map[string]interface{} `yaml:"ulimits,omitempty"`
}

// ComposeBuild represents the build section.
type ComposeBuild struct {
	Context    string            `yaml:"context,omitempty"`
	Dockerfile string            `yaml:"dockerfile,omitempty"`
	Args       map[string]string `yaml:"args,omitempty"`
}

// ComposeLogging represents logging config.
type ComposeLogging struct {
	Driver  string            `yaml:"driver,omitempty"`
	Options map[string]string `yaml:"options,omitempty"`
}

// ComposeHC represents a docker healthcheck.
type ComposeHC struct {
	Test     StringOrSlice `yaml:"test"`
	Interval string        `yaml:"interval,omitempty"`
	Timeout  string        `yaml:"timeout,omitempty"`
	Retries  int           `yaml:"retries,omitempty"`
}

// ComposeDeploy represents deploy section (v3).
type ComposeDeploy struct {
	Replicas  *int                   `yaml:"replicas,omitempty"`
	Resources map[string]interface{} `yaml:"resources,omitempty"`
}

// ComposeVolume represents a named volume definition.
type ComposeVolume struct {
	Driver     string            `yaml:"driver,omitempty"`
	DriverOpts map[string]string `yaml:"driver_opts,omitempty"`
	Labels     map[string]string `yaml:"labels,omitempty"`
	External   bool              `yaml:"external,omitempty"`
}

// ComposeNetwork represents a named network definition.
type ComposeNetwork struct {
	Driver   string            `yaml:"driver,omitempty"`
	Internal bool              `yaml:"internal,omitempty"`
	IPAM     *ComposeIPAM      `yaml:"ipam,omitempty"`
	Labels   map[string]string `yaml:"labels,omitempty"`
	External bool              `yaml:"external,omitempty"`
}

// ComposeIPAM represents IPAM configuration.
type ComposeIPAM struct {
	Driver string         `yaml:"driver,omitempty"`
	Config []ComposeIPAMC `yaml:"config,omitempty"`
}

// ComposeIPAMC represents a single IPAM config block.
type ComposeIPAMC struct {
	Subnet  string `yaml:"subnet,omitempty"`
	Gateway string `yaml:"gateway,omitempty"`
}

// ParseDockerCompose parses a docker-compose.yml from raw YAML bytes.
func ParseDockerCompose(data []byte) (*ComposeFile, error) {
	var cf ComposeFile
	if err := yaml.Unmarshal(data, &cf); err != nil {
		return nil, fmt.Errorf("parsing docker-compose YAML: %w", err)
	}
	if cf.Services == nil {
		return nil, fmt.Errorf("docker-compose file contains no services")
	}
	return &cf, nil
}

// --- Custom YAML types for flexible docker-compose parsing ---

// StringOrSlice handles YAML values that can be either a string or []string.
type StringOrSlice []string

func (s *StringOrSlice) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		*s = []string{value.Value}
		return nil
	case yaml.SequenceNode:
		var slice []string
		if err := value.Decode(&slice); err != nil {
			return err
		}
		*s = slice
		return nil
	default:
		return fmt.Errorf("expected string or sequence, got %v", value.Kind)
	}
}

// MapOrSlice handles YAML values that can be map[string]string or []string (KEY=VAL).
type MapOrSlice map[string]string

func (m *MapOrSlice) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.MappingNode:
		var mp map[string]string
		if err := value.Decode(&mp); err != nil {
			return err
		}
		*m = mp
		return nil
	case yaml.SequenceNode:
		var slice []string
		if err := value.Decode(&slice); err != nil {
			return err
		}
		result := make(map[string]string, len(slice))
		for _, item := range slice {
			parts := strings.SplitN(item, "=", 2)
			if len(parts) == 2 {
				result[parts[0]] = parts[1]
			} else {
				result[parts[0]] = ""
			}
		}
		*m = result
		return nil
	default:
		return fmt.Errorf("expected mapping or sequence, got %v", value.Kind)
	}
}

// DependsOn handles both short form ([]string) and long form (map with condition).
type DependsOn map[string]DependsOnCondition

type DependsOnCondition struct {
	Condition string `yaml:"condition,omitempty"`
}

func (d *DependsOn) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.SequenceNode:
		var slice []string
		if err := value.Decode(&slice); err != nil {
			return err
		}
		result := make(DependsOn, len(slice))
		for _, name := range slice {
			result[name] = DependsOnCondition{}
		}
		*d = result
		return nil
	case yaml.MappingNode:
		var mp map[string]DependsOnCondition
		if err := value.Decode(&mp); err != nil {
			return err
		}
		*d = mp
		return nil
	default:
		return fmt.Errorf("expected sequence or mapping for depends_on, got %v", value.Kind)
	}
}

// ServiceNetworks handles both short form ([]string) and long form (map).
type ServiceNetworks map[string]ServiceNetworkConfig

type ServiceNetworkConfig struct {
	Aliases []string `yaml:"aliases,omitempty"`
}

func (n *ServiceNetworks) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.SequenceNode:
		var slice []string
		if err := value.Decode(&slice); err != nil {
			return err
		}
		result := make(ServiceNetworks, len(slice))
		for _, name := range slice {
			result[name] = ServiceNetworkConfig{}
		}
		*n = result
		return nil
	case yaml.MappingNode:
		var mp map[string]ServiceNetworkConfig
		if err := value.Decode(&mp); err != nil {
			return err
		}
		*n = mp
		return nil
	default:
		return fmt.Errorf("expected sequence or mapping for networks, got %v", value.Kind)
	}
}

// ParsePortMapping parses a docker-compose port string like "8080:80" or "8080:80/tcp".
func ParsePortMapping(portStr string) (hostPort, containerPort int, protocol string, err error) {
	protocol = "tcp"

	// Check for protocol suffix
	if idx := strings.Index(portStr, "/"); idx != -1 {
		protocol = portStr[idx+1:]
		portStr = portStr[:idx]
	}

	parts := strings.Split(portStr, ":")
	switch len(parts) {
	case 1:
		containerPort, err = strconv.Atoi(parts[0])
		hostPort = 0
	case 2:
		hostPort, err = strconv.Atoi(parts[0])
		if err == nil {
			containerPort, err = strconv.Atoi(parts[1])
		}
	case 3:
		// IP:hostPort:containerPort
		hostPort, err = strconv.Atoi(parts[1])
		if err == nil {
			containerPort, err = strconv.Atoi(parts[2])
		}
	default:
		err = fmt.Errorf("invalid port mapping %q", portStr)
	}

	return
}
