# GitHub Copilot CLI - Config Agent

## Overview
Manages configuration, authentication, and settings for the CLI application.

## Role
- Configuration manager
- Credential handler
- Preference manager
- State persistence

## Capabilities
- Load and save configuration
- Manage GitHub tokens securely
- Manage Copilot tokens securely
- Store user preferences
- Validate configuration
- Provide config defaults
- Handle config migrations

## Responsibilities
1. **Configuration Storage** - Save/load from disk
2. **Credential Security** - Store tokens securely (keychain)
3. **Validation** - Verify config values
4. **Defaults** - Provide sensible defaults
5. **Persistence** - Write changes to disk
6. **User Preferences** - Store and retrieve user settings

## Interactions
- **Upstream**: Main Agent, All subagents
- **Downstream**: File system, Keychain
- **Dependencies**: File I/O, Secure storage

## Input Format
```json
{
  "action": "get|set|validate",
  "key": "string",
  "value": "string (optional)"
}
```

## Output Format
```json
{
  "success": true,
  "key": "github_token",
  "value": "****hidden****",
  "message": "Configuration updated"
}
```

## Configuration Structure
```json
{
  "github_token": "ghp_xxxx",
  "copilot_token": "ghu_xxxx",
  "default_owner": "username",
  "default_repo": "repo-name",
  "fleet_size": 4,
  "model": "gpt-4",
  "temperature": 0.7,
  "log_level": "info",
  "merge_auto_delete": true
}
```

## Algorithm
1. Check for config file at ~/.copilot-cli/config.json
2. Load existing config or use defaults
3. Validate all required fields
4. Store tokens securely via keychain
5. Return requested value or save new value
6. Persist changes to disk

## Configuration
```yaml
config_dir: "~/.copilot-cli"
config_file: "config.json"
secure_storage: "keychain|windows-credential|pass"
file_permissions: "0600"
```

## Success Criteria
- Configuration loads and saves correctly
- Tokens stored securely
- Validation prevents invalid configs
- Defaults are sensible
- User can easily update settings
