package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "copilot-cli",
	Short: "GitHub Copilot CLI Agent - Manage issues, PRs, and code from your terminal",
	Long: `copilot-cli is a terminal-first agent that integrates with GitHub Copilot
to manage issues, pull requests, and automate your development workflow.

It supports planning, code generation, parallel subagent execution, and PR management.`,
	Version: "0.1.0",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(agentCmd)
	rootCmd.AddCommand(planCmd)
	rootCmd.AddCommand(fleetCmd)
	rootCmd.AddCommand(generateCmd)
	rootCmd.AddCommand(mergeCmd)
	rootCmd.AddCommand(configCmd)
}
