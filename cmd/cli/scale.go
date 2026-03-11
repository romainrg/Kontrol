package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var scaleCmd = &cobra.Command{
	Use:   "scale [service=count ...]",
	Short: "Scale services in a stack",
	Long:  `Set the desired scale for one or more services. Example: kontrol-compose scale web=3 worker=4`,
	Args:  cobra.MinimumNArgs(1),
	RunE:  runScale,
}

func runScale(cmd *cobra.Command, args []string) error {
	if flagStack == "" {
		return fmt.Errorf("--stack flag is required")
	}
	if flagEnv == "" {
		return fmt.Errorf("--env flag is required")
	}

	// Parse service=count pairs
	targets := make(map[string]int)
	for _, arg := range args {
		parts := strings.SplitN(arg, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid scale argument %q, expected format: service=count", arg)
		}
		count, err := strconv.Atoi(parts[1])
		if err != nil {
			return fmt.Errorf("invalid count %q for service %q: %w", parts[1], parts[0], err)
		}
		if count < 0 {
			return fmt.Errorf("count must be >= 0 for service %q", parts[0])
		}
		targets[parts[0]] = count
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

	// Get services
	services, err := client.ListServicesByStack(stackID)
	if err != nil {
		return fmt.Errorf("listing services: %w", err)
	}

	for svcName, count := range targets {
		svcID := findServiceID(services, svcName)
		if svcID == "" {
			fmt.Printf("warning: service %q not found in stack %q, skipping\n", svcName, flagStack)
			continue
		}

		fmt.Printf("Scaling %s to %d...\n", svcName, count)
		if err := client.ScaleService(svcID, count); err != nil {
			return fmt.Errorf("scaling %s: %w", svcName, err)
		}
		fmt.Printf("Service %s scaled to %d.\n", svcName, count)
	}

	return nil
}

func findServiceID(services []map[string]interface{}, name string) string {
	for _, s := range services {
		if n, ok := s["name"].(string); ok && n == name {
			if id, ok := s["id"].(string); ok {
				return id
			}
		}
	}
	return ""
}
