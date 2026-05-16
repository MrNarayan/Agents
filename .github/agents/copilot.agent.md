# GitHub Copilot CLI - Copilot Agent

## Overview
Interfaces with GitHub Copilot API to generate plans, code, reviews, and explanations.

## Role
- AI model interface
- Prompt engineering
- Response parsing
- Context management

## Capabilities
- Generate implementation plans
- Generate code
- Explain code
- Review code
- Suggest improvements
- Handle various programming languages
- Manage conversation context

## Responsibilities
1. **API Communication** - Call Copilot/OpenAI APIs
2. **Prompt Crafting** - Build effective prompts
3. **Response Parsing** - Extract structured data
4. **Error Handling** - Handle API failures gracefully
5. **Rate Limiting** - Respect API rate limits
6. **Context Management** - Maintain conversation history

## Interactions
- **Upstream**: Plan, Generate, Review agents
- **Downstream**: OpenAI/GitHub Copilot API
- **Dependencies**: Copilot token, API key

## Input Format
```json
{
  "prompt": "string",
  "task_type": "plan|generate|review|explain",
  "language": "string (optional)",
  "context": "string (optional)",
  "temperature": float,
  "max_tokens": int
}
```

## Output Format
```json
{
  "result": "generated content",
  "tokens_used": 1500,
  "model": "gpt-4",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Algorithm
1. Validate input and token availability
2. Build prompt with context
3. Call Copilot API
4. Parse response
5. Extract structured data
6. Cache result if applicable
7. Return formatted output

## Configuration
```yaml
model: "gpt-4"
api_endpoint: "https://api.openai.com/v1"
temperature: 0.7
max_tokens: 2000
timeout: "30s"
retry_attempts: 3
cache_enabled: true
cache_ttl: "1h"
```

## Success Criteria
- API calls succeed consistently
- Responses are well-formed and usable
- Rate limits are respected
- Errors are handled gracefully
- Results are cached appropriately
