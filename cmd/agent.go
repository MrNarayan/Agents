package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// Agent represents an agent in the manifest
type Agent struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	File        string `json:"file"`
	Command     string `json:"command,omitempty"`
}

// AgentManifest represents the agents manifest structure
type AgentManifest struct {
	Agents []Agent `json:"agents"`
}

var agentCmd = &cobra.Command{
	Use:   "agent [agent-name]",
	Short: "List available agents or show details about a specific agent",
	Long: `View available agents and their capabilities.

Use 'copilot-cli agent' to list all agents
Use 'copilot-cli agent [agent-name]' to view details about a specific agent`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return listAgents()
		}
		return showAgentDetails(args[0])
	},
}

func listAgents() error {
	fmt.Println("\n📦 Available Agents\n" + strings.Repeat("=", 70))

	manifest, err := loadAgentManifest()
	if err != nil {
		return err
	}

	if len(manifest.Agents) == 0 {
		fmt.Println("No agents found")
		return nil
	}

	// Group agents by type
	agentsByType := make(map[string][]Agent)
	for _, agent := range manifest.Agents {
		agentsByType[agent.Type] = append(agentsByType[agent.Type], agent)
	}

	// Display agents grouped by type
	types := []string{"orchestrator", "generator", "analyzer", "executor", "interface", "utility"}
	typeEmojis := map[string]string{
		"orchestrator": "🎯",
		"generator":    "💻",
		"analyzer":     "🔍",
		"executor":     "⚡",
		"interface":    "🔌",
		"utility":      "⚙️",
	}

	for _, agentType := range types {
		if agents, exists := agentsByType[agentType]; exists && len(agents) > 0 {
			fmt.Printf("\n%s %s\n", typeEmojis[agentType], strings.ToUpper(agentType))
			fmt.Println(strings.Repeat("-", 70))

			for _, agent := range agents {
				status := "✓"
				if agent.Status != "active" {
					status = "⊘"
				}
				fmt.Printf("  %s %-15s | %s\n", status, agent.Name, agent.Description)
				if agent.Command != "" {
					fmt.Printf("    → Command: copilot-cli %s\n", agent.Command)
				}
			}
		}
	}

	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("Use 'copilot-cli agent <agent-name>' to see full details")
	fmt.Println("Example: copilot-cli agent plan\n")

	return nil
}

func showAgentDetails(agentName string) error {
	manifest, err := loadAgentManifest()
	if err != nil {
		return err
	}

	// Find agent in manifest
	var agent *Agent
	for i := range manifest.Agents {
		if manifest.Agents[i].Name == agentName {
			agent = &manifest.Agents[i]
			break
		}
	}

	if agent == nil {
		return fmt.Errorf("agent '%s' not found", agentName)
	}

	// Read the agent file
	agentsDir, err := getAgentsDir()
	if err != nil {
		return err
	}

	agentFile := filepath.Join(agentsDir, agent.File)
	content, err := os.ReadFile(agentFile)
	if err != nil {
		return fmt.Errorf("failed to read agent file: %w", err)
	}

	fmt.Printf("\n%s\n", string(content))
	return nil
}

func loadAgentManifest() (*AgentManifest, error) {
	agentsDir, err := getAgentsDir()
	if err != nil {
		return nil, err
	}

	manifestPath := filepath.Join(agentsDir, "agents.manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read agent manifest: %w", err)
	}

	var manifest AgentManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse agent manifest: %w", err)
	}

	return &manifest, nil
}

func getAgentsDir() (string, error) {
	// Try to find agents directory relative to executable
	ex, err := os.Executable()
	if err != nil {
		return "", err
	}

	// Check in .github/agents directory
	projectRoot := filepath.Join(filepath.Dir(ex), "..", "..", ".github", "agents")
	if _, err := os.Stat(projectRoot); err == nil {
		return projectRoot, nil
	}

	// Check in current directory
	if _, err := os.Stat(".github/agents"); err == nil {
		return ".github/agents", nil
	}

	// Check in home directory
	home, err := os.UserHomeDir()
	if err == nil {
		agentsDir := filepath.Join(home, ".copilot-cli", ".github", "agents")
		if _, err := os.Stat(agentsDir); err == nil {
			return agentsDir, nil
		}
	}

	return "", fmt.Errorf("agents directory not found at .github/agents")
}

func init() {
	// Agent command flags
	agentCmd.Flags().BoolP("detailed", "d", false, "Show detailed information")
	agentCmd.Flags().StringP("format", "f", "text", "Output format (text, json, yaml)")
}
