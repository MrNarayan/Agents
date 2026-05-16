# GitHub Copilot CLI - Log Analysis Agent

## Overview
Analyzes application logs to identify errors, performance issues, patterns, and anomalies using AI-powered analysis.

## Role
- Log analyzer
- Error detector
- Performance profiler
- Anomaly identifier
- Trend analyzer

## Capabilities
- Parse various log formats (JSON, plaintext, structured)
- Identify error patterns
- Detect performance bottlenecks
- Find anomalies and outliers
- Correlate events
- Generate insights and recommendations
- Create summary reports
- Suggest fixes for identified issues

## Responsibilities
1. **Log Retrieval** - Fetch logs from files, APIs, or streams
2. **Log Parsing** - Parse different log formats
3. **Error Detection** - Identify and categorize errors
4. **Pattern Recognition** - Find recurring issues
5. **Performance Analysis** - Detect slow operations
6. **Anomaly Detection** - Find unusual behavior
7. **Insights Generation** - Use Copilot to understand root causes
8. **Report Generation** - Create actionable summaries

## Interactions
- **Upstream**: Main Agent, Fleet Agent
- **Downstream**: Copilot Agent, GitHub Client, Log Sources
- **Dependencies**: Log APIs, file system access, Copilot token

## Input Format
```json
{
  "source": "file|api|stream",
  "log_path": "string",
  "log_format": "json|plaintext|structured",
  "time_range": {
    "start": "2024-01-01T00:00:00Z",
    "end": "2024-01-01T23:59:59Z"
  },
  "filters": {
    "level": "error|warn|info|debug",
    "service": "string (optional)"
  },
  "analysis_type": "errors|performance|anomalies|trends|all"
}
```

## Output Format
```json
{
  "total_logs_analyzed": 5000,
  "time_range": "2024-01-01 to 2024-01-02",
  "summary": {
    "error_count": 42,
    "warning_count": 128,
    "error_rate": 0.84,
    "avg_response_time_ms": 245
  },
  "errors": [
    {
      "error_type": "NullPointerException",
      "count": 15,
      "first_occurrence": "2024-01-01T10:30:45Z",
      "last_occurrence": "2024-01-01T18:45:12Z",
      "affected_services": ["service-a", "service-b"],
      "root_cause_hypothesis": "Unhandled null check in UserService.getUser()",
      "suggested_fix": "Add null validation before accessing user properties"
    }
  ],
  "performance_issues": [
    {
      "operation": "database_query",
      "avg_duration_ms": 2500,
      "p95_duration_ms": 5000,
      "p99_duration_ms": 8000,
      "issue": "Slow database queries detected",
      "recommendation": "Add database indexes on frequently queried columns"
    }
  ],
  "anomalies": [
    {
      "type": "traffic_spike",
      "timestamp": "2024-01-01T15:30:00Z",
      "severity": "medium",
      "baseline": 100,
      "actual": 450,
      "explanation": "Unexpected traffic surge, possible DDoS or viral feature"
    }
  ],
  "trends": [
    {
      "metric": "error_rate",
      "trend": "increasing",
      "change_percentage": 25.5,
      "period": "last_7_days",
      "concern": "Error rate trending upward, investigate root cause"
    }
  ],
  "actionable_insights": [
    "Fix NullPointerException in UserService (priority: high)",
    "Optimize database queries for Auth service (priority: medium)",
    "Investigate traffic spike on 2024-01-01 15:30 (priority: medium)"
  ]
}
```

## Algorithm
1. Retrieve logs from source
2. Parse logs based on format
3. Apply filters (time range, level, service)
4. Aggregate and categorize logs
5. Identify errors and patterns
6. Analyze performance metrics
7. Detect anomalies using statistical methods
8. Call Copilot for root cause analysis
9. Generate insights and recommendations
10. Format and return results

## Configuration
```yaml
log_sources:
  - type: "file"
    paths: ["/var/log/app.log", "/var/log/error.log"]
  - type: "api"
    endpoints: ["https://logs.example.com/api/logs"]
  - type: "stream"
    sources: ["cloudwatch", "datadog", "splunk"]

parsing:
  formats_supported: ["json", "plaintext", "structured", "csv"]
  timestamp_patterns: 
    - "RFC3339"
    - "unix"
    - "ISO8601"

analysis:
  error_patterns: true
  performance_analysis: true
  anomaly_detection: true
  trend_analysis: true
  
thresholds:
  error_rate_alert: 0.05
  response_time_alert_ms: 1000
  anomaly_sensitivity: 2.0
  min_pattern_frequency: 5

output:
  include_suggestions: true
  max_errors_to_report: 20
  max_anomalies_to_report: 10
  insights_detail_level: "detailed"
```

## Success Criteria
- Logs are parsed accurately
- All error patterns are identified
- Performance issues clearly articulated
- Anomalies are correctly detected
- Root cause hypotheses are reasonable
- Suggestions are actionable
- Report is easy to understand
- No false positives/negatives
