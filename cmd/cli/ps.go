package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var psCmd = &cobra.Command{
	Use:   "ps",
	Short: "List containers in a stack",
	Long:  `List all containers for all services in the current stack.`,
	RunE:  runPs,
}

func runPs(cmd *cobra.Command, args []string) error {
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

	// Get services
	services, err := client.ListServicesByStack(stackID)
	if err != nil {
		return fmt.Errorf("listing services: %w", err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSERVICE\tIMAGE\tSTATE\tHEALTH\tHOST")

	for _, svc := range services {
		svcID, _ := svc["id"].(string)
		svcName, _ := svc["name"].(string)
		if svcID == "" {
			continue
		}

		containers, err := client.ListContainersByService(svcID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: listing containers for %s: %v\n", svcName, err)
			continue
		}

		for _, ctr := range containers {
			name, _ := ctr["name"].(string)
			image, _ := ctr["image"].(string)
			state, _ := ctr["state"].(string)
			health, _ := ctr["health_state"].(string)
			hostID, _ := ctr["host_id"].(string)

			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
				name, svcName, image, state, health, hostID)
		}
	}

	w.Flush()
	return nil
}
