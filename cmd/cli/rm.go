package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Remove a stack",
	Long:  `Remove a stack and all its services and containers.`,
	RunE:  runRm,
}

func runRm(cmd *cobra.Command, args []string) error {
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

	fmt.Printf("Removing stack %q...\n", flagStack)
	if err := client.RemoveStack(flagEnv, stackID); err != nil {
		return fmt.Errorf("removing stack: %w", err)
	}

	fmt.Println("Stack removed.")
	return nil
}
