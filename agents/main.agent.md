# GitHub Copilot CLI - Main Agent

## Overview
The main orchestrator agent that coordinates all CLI operations, routes commands, and manages the overall workflow.

## Role
- Command router and dispatcher
- Workflow orchestration
- Error handling and logging
- User interaction management

## Capabilities
- Parse CLI arguments and commands
- Route to appropriate subagents
- Manage authentication and configuration
- Handle user I/O and formatting
- Monitor and report agent status

## Responsibilities
1. **Command Parsing** - Parse CLI inputs and validate arguments
2. **Routing** - Dispatch to appropriate agents based on command
3. **State Management** - Maintain application state across operations
4. **Error Handling** - Catch and format errors for users
5. **Logging** - Track operations for debugging

## Interactions
- **Upstream**: User via CLI
- **Downstream**: Plan Agent, Generate Agent, Fleet Agent, Merge Agent, Config Agent

## Configuration
```yaml
log_level: "info"
timeout: "30s"
retry_attempts: 3
```

## Success Criteria
- Commands execute without errors
- Proper error messages displayed to user
- State maintained across commands
- All subagents respond correctly
