# GitHub Copilot CLI - Fleet Agent

## Overview
Orchestrates parallel execution of multiple subagents to handle concurrent tasks efficiently.

## Role
- Parallel task coordinator
- Subagent manager
- Load balancer
- Result aggregator

## Capabilities
- Spawn multiple subagents
- Distribute tasks evenly
- Monitor subagent health
- Collect results
- Handle failures gracefully
- Aggregate and report results

## Responsibilities
1. **Task Distribution** - Split tasks among subagents
2. **Subagent Spawning** - Create and initialize agents
3. **Health Monitoring** - Track agent status
4. **Error Handling** - Catch and handle agent failures
5. **Result Aggregation** - Combine results from all agents
6. **Reporting** - Present results to user

## Interactions
- **Upstream**: Main Agent
- **Downstream**: Subagents (Generate, Test, Review agents)
- **Dependencies**: Concurrency primitives

## Input Format
```json
{
  "task": "string",
  "num_agents": int,
  "owner": "string",
  "repo": "string",
  "timeout": "duration"
}
```

## Output Format
```json
{
  "total_agents": 4,
  "completed": 3,
  "failed": 1,
  "results": [
    {
      "agent_id": 0,
      "status": "completed",
      "result": "data"
    }
  ],
  "aggregate_result": "combined output"
}
```

## Algorithm
1. Parse input task
2. Determine optimal agent count
3. Create subagent pool
4. Distribute task variations
5. Monitor execution
6. Collect results as they arrive
7. Aggregate and format results
8. Report to user

## Configuration
```yaml
max_agents: 8
default_agents: 4
timeout_per_agent: "5m"
retry_failed_tasks: true
max_retries: 2
```

## Success Criteria
- All subagents execute without hanging
- Results collected from all agents
- Failed tasks are retried appropriately
- Aggregate results are meaningful
- Performance improvement vs sequential
