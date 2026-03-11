package main

import (
	"github.com/spf13/cobra"
)

var (
	flagURL       string
	flagAccessKey string
	flagSecretKey string
	flagEnv       string
	flagStack     string
)

var rootCmd = &cobra.Command{
	Use:   "kontrol-compose",
	Short: "Kontrol Compose CLI - manage stacks and services on Kontrol",
	Long: `kontrol-compose is a CLI tool for deploying and managing
Docker Compose stacks on a Kontrol orchestration platform.
CLI for deploying and managing stacks on Kontrol.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagURL, "url", "http://localhost:8080", "Kontrol server URL")
	rootCmd.PersistentFlags().StringVar(&flagAccessKey, "access-key", "", "API access key")
	rootCmd.PersistentFlags().StringVar(&flagSecretKey, "secret-key", "", "API secret key")
	rootCmd.PersistentFlags().StringVar(&flagEnv, "env", "", "Environment name or ID")
	rootCmd.PersistentFlags().StringVar(&flagStack, "stack", "", "Stack name")

	rootCmd.AddCommand(upCmd)
	rootCmd.AddCommand(scaleCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(psCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(rmCmd)
	rootCmd.AddCommand(envCmd)
}
