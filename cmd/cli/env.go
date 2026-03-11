package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var envCmd = &cobra.Command{
	Use:   "env",
	Short: "List or switch environments",
	Long:  `List available environments. Use --env flag on other commands to target a specific environment.`,
	RunE:  runEnv,
}

func runEnv(cmd *cobra.Command, args []string) error {
	client := newClientFromFlags()

	envs, err := client.ListEnvironments()
	if err != nil {
		return fmt.Errorf("listing environments: %w", err)
	}

	if len(envs) == 0 {
		fmt.Println("No environments found.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tSTATE\tORCHESTRATION")

	for _, env := range envs {
		id, _ := env["id"].(string)
		name, _ := env["name"].(string)
		state, _ := env["state"].(string)
		orch, _ := env["orchestration"].(string)

		marker := "  "
		if name == flagEnv || id == flagEnv {
			marker = "* "
		}

		fmt.Fprintf(w, "%s%s\t%s\t%s\t%s\n", marker, id, name, state, orch)
	}

	w.Flush()
	return nil
}
