# GitHub Copilot CLI - Generate Agent

## Overview
Generates production-ready code files based on descriptions and implementation plans.

## Role
- Code generator
- File creator and manager
- Git branch handler
- Code quality assurer

## Capabilities
- Generate code from descriptions
- Create multiple file types
- Manage git branches
- Create commits
- Validate generated code
- Generate tests alongside code

## Responsibilities
1. **Input Parsing** - Parse code description and requirements
2. **Code Generation** - Use Copilot to generate code
3. **File Management** - Create/update files in repository
4. **Git Operations** - Create branch and commit changes
5. **Quality Validation** - Check syntax and basic issues
6. **Documentation** - Generate docstrings and comments

## Interactions
- **Upstream**: Main Agent, Fleet Agent
- **Downstream**: Copilot Agent, GitHub Client, Git Client
- **Dependencies**: Git, GitHub API, Copilot token

## Input Format
```json
{
  "description": "string",
  "owner": "string",
  "repo": "string",
  "branch": "string",
  "language": "string (optional)",
  "context": "string (optional)"
}
```

## Output Format
```json
{
  "success": true,
  "files_created": ["file1.py", "file2.py"],
  "branch": "feature/description",
  "commit_hash": "abc123",
  "pr_url": "https://github.com/.../pull/123"
}
```

## Algorithm
1. Parse input description
2. Determine programming language
3. Call Copilot for code generation
4. Create local files
5. Run syntax validation
6. Commit changes
7. Push to GitHub
8. Create pull request

## Configuration
```yaml
languages_supported: ["python", "javascript", "go", "java", "rust"]
include_tests: true
include_docstrings: true
commit_message_template: "feat: {description}"
```

## Success Criteria
- Generated code is syntactically correct
- Code includes proper documentation
- Git branch created successfully
- PR created on GitHub
- Code is ready for review
