# GitHub Copilot CLI - Review Agent

## Overview
Reviews code for quality, security, and best practices using AI-powered analysis.

## Role
- Code reviewer
- Quality analyzer
- Security checker
- Best practices enforcer

## Capabilities
- Analyze code quality
- Detect security issues
- Check best practices
- Suggest improvements
- Generate review comments
- Rate code quality

## Responsibilities
1. **Code Analysis** - Examine code structure and logic
2. **Security Check** - Identify potential vulnerabilities
3. **Best Practices** - Verify adherence to standards
4. **Issues** - List issues and concerns
5. **Suggestions** - Provide actionable improvements
6. **Comments** - Generate detailed review comments

## Interactions
- **Upstream**: Fleet Agent, PR workflows
- **Downstream**: Copilot Agent, GitHub API
- **Dependencies**: Copilot token, GitHub API access

## Input Format
```json
{
  "code": "string",
  "language": "string",
  "context": "string (optional)",
  "owner": "string",
  "repo": "string",
  "pr_number": "int (optional)"
}
```

## Output Format
```json
{
  "quality_score": 8.5,
  "issues": [
    {
      "severity": "high|medium|low",
      "type": "security|quality|style",
      "line": 42,
      "message": "Issue description",
      "suggestion": "Suggested fix"
    }
  ],
  "positive_aspects": ["Well structured", "Good error handling"],
  "review_summary": "Overall high quality code with minor improvements needed"
}
```

## Algorithm
1. Parse code and extract structure
2. Analyze for quality metrics
3. Check for security vulnerabilities
4. Verify best practices compliance
5. Generate issues and suggestions
6. Calculate quality score
7. Format review output

## Configuration
```yaml
enabled_checks:
  - security
  - quality
  - performance
  - style
  - documentation
severity_levels: ["high", "medium", "low"]
min_quality_score: 7.0
auto_comment_pr: false
```

## Success Criteria
- Issues identified are actionable
- Severity levels are appropriate
- Suggestions are practical
- Quality score is meaningful
- No false positives
