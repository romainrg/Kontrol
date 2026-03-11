package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	flagFollow bool
	flagTail   int
)

var logsCmd = &cobra.Command{
	Use:   "logs [service]",
	Short: "View logs for a service",
	Long:  `View logs for a service in the current stack. Use -f to follow live output.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runLogs,
}

func init() {
	logsCmd.Flags().BoolVarP(&flagFollow, "follow", "f", false, "Follow log output")
	logsCmd.Flags().IntVar(&flagTail, "tail", 100, "Number of lines to show from the end")
}

func runLogs(cmd *cobra.Command, args []string) error {
	if flagStack == "" {
		return fmt.Errorf("--stack flag is required")
	}
	if flagEnv == "" {
		return fmt.Errorf("--env flag is required")
	}

	client := newClientFromFlags()

	// Resolve stack
	stacks, err := client.ListStacks(flagEnv)
	if err != nil {
		return fmt.Errorf("listing stacks: %w", err)
	}
	stackID := findStackID(stacks, flagStack)
	if stackID == "" {
		return fmt.Errorf("stack %q not found in environment %q", flagStack, flagEnv)
	}

	// If a specific service is given, show logs for that service only
	var serviceName string
	if len(args) > 0 {
		serviceName = args[0]
	}

	services, err := client.ListServicesByStack(stackID)
	if err != nil {
		return fmt.Errorf("listing services: %w", err)
	}

	for _, svc := range services {
		name, _ := svc["name"].(string)
		if serviceName != "" && name != serviceName {
			continue
		}

		svcID, _ := svc["id"].(string)
		if svcID == "" {
			continue
		}

		// Fetch logs via API
		path := fmt.Sprintf("/v1/services/%s/logs?tail=%d&follow=%t", svcID, flagTail, flagFollow)
		var logs struct {
			Lines []string `json:"lines"`
		}
		if err := client.Do("GET", path, nil, &logs); err != nil {
			fmt.Printf("[%s] error fetching logs: %v\n", name, err)
			continue
		}

		for _, line := range logs.Lines {
			fmt.Printf("[%s] %s\n", name, line)
		}
	}

	if flagFollow {
		fmt.Println("(follow mode: WebSocket streaming not yet implemented in CLI)")
	}

	return nil
}
