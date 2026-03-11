package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop a stack",
	Long:  `Stop all services in the current stack without removing them.`,
	RunE:  runStop,
}

func runStop(cmd *cobra.Command, args []string) error {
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

	fmt.Printf("Stopping stack %q...\n", flagStack)
	if err := client.StopStack(flagEnv, stackID); err != nil {
		return fmt.Errorf("stopping stack: %w", err)
	}

	fmt.Println("Stack stopped.")
	return nil
}
