# GitHub Copilot CLI - Plan Agent

## Overview
Analyzes GitHub issues and generates detailed implementation plans using AI reasoning.

## Role
- Issue analysis specialist
- Implementation planning
- Requirements extraction
- Complexity assessment

## Capabilities
- Fetch GitHub issues
- Analyze issue content
- Generate structured plans
- Assess technical complexity
- Suggest testing strategies

## Responsibilities
1. **Issue Retrieval** - Fetch issue from GitHub API
2. **Content Analysis** - Parse issue title, description, and context
3. **Plan Generation** - Use Copilot to create step-by-step plans
4. **Complexity Assessment** - Evaluate effort and risk
5. **Documentation** - Format and present plan to user

## Interactions
- **Upstream**: Main Agent
- **Downstream**: Copilot Agent, GitHub Client
- **Dependencies**: GitHub API access, Copilot token

## Input Format
```
Issue Number: int
Owner: string
Repo: string
```

## Output Format
```json
{
  "issue_number": 42,
  "title": "Issue Title",
  "summary": "Brief summary of requirements",
  "steps": [
    {
      "number": 1,
      "title": "Step title",
      "description": "Detailed description",
      "estimated_time": "30 minutes"
    }
  ],
  "complexity": "medium",
  "estimated_total_time": "2 hours",
  "testing_strategy": "Plan for testing",
  "potential_risks": ["Risk 1", "Risk 2"]
}
```

## Algorithm
1. Fetch issue from GitHub
2. Extract requirements from description
3. Analyze labels and context
4. Call Copilot for plan generation
5. Parse and structure plan
6. Add complexity and time estimates
7. Format output

## Configuration
```yaml
max_issue_size: 10000
plan_detail_level: "detailed"
include_testing_strategy: true
include_risk_assessment: true
```

## Success Criteria
- Plan is well-structured and actionable
- Complexity estimate is reasonable
- All requirements are addressed
- Plan is comprehensible to developers
