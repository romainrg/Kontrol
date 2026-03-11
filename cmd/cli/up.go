package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	flagDetached       bool
	flagUpgrade        bool
	flagConfirmUpgrade bool
	flagRollback       bool
)

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Deploy or update a stack",
	Long: `Deploy a new stack or update an existing one.
Reads docker-compose.yml and kontrol-compose.yml from the current directory.`,
	RunE: runUp,
}

func init() {
	upCmd.Flags().BoolVarP(&flagDetached, "detach", "d", false, "Run in detached mode")
	upCmd.Flags().BoolVar(&flagUpgrade, "upgrade", false, "Upgrade existing services if stack exists")
	upCmd.Flags().BoolVar(&flagConfirmUpgrade, "confirm-upgrade", false, "Confirm a running upgrade")
	upCmd.Flags().BoolVar(&flagRollback, "rollback", false, "Rollback services to previous version")
}

func runUp(cmd *cobra.Command, args []string) error {
	if flagStack == "" {
		return fmt.Errorf("--stack flag is required")
	}
	if flagEnv == "" {
		return fmt.Errorf("--env flag is required")
	}

	client := newClientFromFlags()

	// Handle confirm-upgrade
	if flagConfirmUpgrade {
		fmt.Printf("Confirming upgrade for stack %q...\n", flagStack)
		// Resolve stack and confirm all services
		stacks, err := client.ListStacks(flagEnv)
		if err != nil {
			return fmt.Errorf("listing stacks: %w", err)
		}
		stackID := findStackID(stacks, flagStack)
		if stackID == "" {
			return fmt.Errorf("stack %q not found in environment %q", flagStack, flagEnv)
		}
		services, err := client.ListServicesByStack(stackID)
		if err != nil {
			return fmt.Errorf("listing services: %w", err)
		}
		for _, svc := range services {
			svcID, _ := svc["id"].(string)
			if svcID != "" {
				if err := client.ConfirmUpgrade(svcID); err != nil {
					fmt.Fprintf(os.Stderr, "warning: confirm upgrade for service %s: %v\n", svcID, err)
				}
			}
		}
		fmt.Println("Upgrade confirmed.")
		return nil
	}

	// Handle rollback
	if flagRollback {
		fmt.Printf("Rolling back stack %q...\n", flagStack)
		stacks, err := client.ListStacks(flagEnv)
		if err != nil {
			return fmt.Errorf("listing stacks: %w", err)
		}
		stackID := findStackID(stacks, flagStack)
		if stackID == "" {
			return fmt.Errorf("stack %q not found in environment %q", flagStack, flagEnv)
		}
		services, err := client.ListServicesByStack(stackID)
		if err != nil {
			return fmt.Errorf("listing services: %w", err)
		}
		for _, svc := range services {
			svcID, _ := svc["id"].(string)
			if svcID != "" {
				if err := client.RollbackService(svcID); err != nil {
					fmt.Fprintf(os.Stderr, "warning: rollback service %s: %v\n", svcID, err)
				}
			}
		}
		fmt.Println("Rollback initiated.")
		return nil
	}

	// Read docker-compose.yml from CWD
	dockerCompose, err := os.ReadFile("docker-compose.yml")
	if err != nil {
		return fmt.Errorf("reading docker-compose.yml: %w", err)
	}

	// Read optional kontrol-compose.yml
	var kontrolCompose []byte
	if data, err := os.ReadFile("kontrol-compose.yml"); err == nil {
		kontrolCompose = data
	}

	fmt.Printf("Deploying stack %q to environment %q...\n", flagStack, flagEnv)

	if err := client.DeployStack(flagEnv, flagStack, dockerCompose, kontrolCompose, flagUpgrade); err != nil {
		return fmt.Errorf("deploying stack: %w", err)
	}

	fmt.Println("Stack deployed successfully.")
	if !flagDetached {
		fmt.Println("Use -d flag to run in detached mode.")
	}

	return nil
}

func findStackID(stacks []map[string]interface{}, name string) string {
	for _, s := range stacks {
		if n, ok := s["name"].(string); ok && n == name {
			if id, ok := s["id"].(string); ok {
				return id
			}
		}
	}
	return ""
}
