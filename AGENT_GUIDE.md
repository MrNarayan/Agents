# GitHub Copilot CLI Agent - Quick Start Guide

## Overview
GitHub Copilot CLI Agent is a terminal-first agent system that manages GitHub issues, pull requests, and code automation through a fleet of specialized agents.

## Installation

```bash
brew tap narayanmishra/copilot-cli
brew install copilot-cli
```

## Getting Started

### 1. Configure Your Tokens
```bash
copilot-cli config set github_token ghp_xxxxxxxxxxxxxxxxxxxx
copilot-cli config set copilot_token ghu_xxxxxxxxxxxxxxxxxxxx
```

### 2. View All Available Agents
```bash
copilot-cli agent
```

### 3. Get Details About a Specific Agent
```bash
copilot-cli agent plan
copilot-cli agent generate
copilot-cli agent loganalysis
```

## Available Agents

### Orchestrator Agents
- **main** - Routes commands and coordinates all operations
- **fleet** - Orchestrates parallel subagent execution

### Generator Agents
- **generate** - Creates production-ready code from descriptions
- **test** - Generates and executes tests

### Analyzer Agents
- **plan** - Analyzes issues and creates implementation plans
- **review** - Reviews code for quality and security
- **loganalysis** - Analyzes logs and identifies issues

### Executor Agents
- **merge** - Validates and merges pull requests

### Interface Agents
- **copilot** - Interfaces with GitHub Copilot/OpenAI APIs

### Utility Agents
- **config** - Manages configuration and credentials

## Workflow Examples

### Example 1: Complete Feature Implementation
```bash
# Step 1: Plan the implementation
copilot-cli plan 42 -o owner -r repo

# Step 2: Generate the code
copilot-cli generate "Implement feature from issue #42" -b feature/42 -o owner -r repo

# Step 3: Generate tests with fleet
copilot-cli fleet "Generate comprehensive tests" -a 4 -o owner -r repo

# Step 4: Merge when ready
copilot-cli merge 123 -o owner -r repo
```

### Example 2: Analyze Production Logs
```bash
copilot-cli analyze-logs \
  --source file \
  --path /var/log/app.log \
  --format json \
  --type all
```

### Example 3: Parallel Code Generation
```bash
copilot-cli fleet "Generate API endpoints" \
  -a 6 \
  -o myorg \
  -r myrepo
```

## Common Commands

| Command | Purpose | Example |
|---------|---------|---------|
| `/agent` | List all agents | `copilot-cli agent` |
| `/agent [name]` | Show agent details | `copilot-cli agent plan` |
| `/plan` | Create implementation plan | `copilot-cli plan 42 -o owner -r repo` |
| `/generate` | Generate code | `copilot-cli generate "desc" -o owner -r repo` |
| `/fleet` | Run parallel tasks | `copilot-cli fleet "task" -a 4 -o owner -r repo` |
| `/merge` | Merge pull request | `copilot-cli merge 123 -o owner -r repo` |
| `/config` | Manage settings | `copilot-cli config set key value` |

## Agent Descriptions

### Plan Agent
Analyzes GitHub issues and creates detailed implementation plans using AI reasoning.

**Usage:**
```bash
copilot-cli plan <issue-number> -o <owner> -r <repo>
```

**Output:** Structured implementation plan with steps, complexity, and risks

### Generate Agent
Generates production-ready code files based on descriptions and implementation plans.

**Usage:**
```bash
copilot-cli generate "<description>" -o <owner> -r <repo> -b <branch>
```

**Output:** Code files, git branch, commit hash, and PR URL

### Fleet Agent
Orchestrates parallel execution of multiple subagents to handle concurrent tasks efficiently.

**Usage:**
```bash
copilot-cli fleet "<task>" -a <num_agents> -o <owner> -r <repo>
```

**Output:** Results from all agents, aggregated and formatted

### Merge Agent
Validates and merges pull requests with automated checks for quality, tests, and approvals.

**Usage:**
```bash
copilot-cli merge <pr-number> -o <owner> -r <repo>
```

**Output:** Merge status, checks results, branch cleanup status

### Test Agent
Generates and executes tests for generated code to ensure quality and correctness.

**Usage:**
```bash
copilot-cli test <code> --language <lang> -o <owner> -r <repo>
```

**Output:** Test results, coverage percentage, execution time

### Review Agent
Reviews code for quality, security, and best practices using AI-powered analysis.

**Usage:**
```bash
copilot-cli review <code> --language <lang> -o <owner> -r <repo>
```

**Output:** Quality score, issues list, suggestions, review summary

### Log Analysis Agent
Analyzes application logs to identify errors, performance issues, patterns, and anomalies.

**Usage:**
```bash
copilot-cli logs analyze \
  --source file \
  --path /var/log/app.log \
  --format json \
  --type all
```

**Output:** Error summary, performance issues, anomalies, trends, insights

## Configuration

Configuration is stored in `~/.copilot-cli/config.json`:

```json
{
  "github_token": "ghp_xxxxxxxxxxxxxxxxxxxx",
  "copilot_token": "ghu_xxxxxxxxxxxxxxxxxxxx",
  "default_owner": "username",
  "default_repo": "repo-name",
  "fleet_size": 4,
  "model": "gpt-4",
  "temperature": 0.7
}
```

## Troubleshooting

### Agents Not Found
Ensure `.github/agents/` directory exists in your project with agent definition files.

### Token Errors
Verify your GitHub and Copilot tokens are correctly configured:
```bash
copilot-cli config get github_token
```

### Command Not Working
Check that all required flags are provided:
```bash
# Required: owner and repo
copilot-cli plan 42 -o owner -r repo
```

## Directory Structure

```
your-repo/
├── .github/
│   └── agents/
│       ├── agents.manifest.json
│       ├── main.agent.md
│       ├── plan.agent.md
│       ├── generate.agent.md
│       ├── fleet.agent.md
│       ├── merge.agent.md
│       ├── copilot.agent.md
│       ├── config.agent.md
│       ├── test.agent.md
│       ├── review.agent.md
│       └── loganalysis.agent.md
```

## Advanced Features

### Custom Agents
Create your own agent definition files in `.github/agents/` following the naming convention `*.agent.md` and add entries to `agents.manifest.json`.

### Agent Composition
Agents can be composed together using the fleet system for complex workflows.

### Rate Limiting
The CLI respects GitHub API rate limits and will provide appropriate feedback.

## Support & Documentation

For detailed information about each agent, use:
```bash
copilot-cli agent <agent-name>
```

This will display the full agent definition including:
- Capabilities
- Input/Output formats
- Configuration options
- Algorithm details
- Success criteria

## Contributing

To add new agents:
1. Create a new `.agent.md` file in `.github/agents/`
2. Follow the agent definition template
3. Add entry to `agents.manifest.json`
4. Update this guide

## License

MIT License - see LICENSE file for details
