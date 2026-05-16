# GitHub Copilot CLI - Test Agent

## Overview
Generates and executes tests for generated code to ensure quality and correctness.

## Role
- Test generator
- Test executor
- Coverage reporter
- Quality validator

## Capabilities
- Generate unit tests
- Generate integration tests
- Execute test suites
- Report coverage metrics
- Validate test results
- Suggest test improvements

## Responsibilities
1. **Test Generation** - Use Copilot to generate tests
2. **Test Execution** - Run test framework
3. **Result Collection** - Gather test results
4. **Coverage Analysis** - Calculate code coverage
5. **Error Reporting** - Report failures clearly
6. **Recommendations** - Suggest additional tests

## Interactions
- **Upstream**: Fleet Agent, Generate Agent
- **Downstream**: Copilot Agent, Test Frameworks (pytest, jest, go test)
- **Dependencies**: Test framework, language runtime

## Input Format
```json
{
  "code": "string",
  "language": "string",
  "test_type": "unit|integration|e2e",
  "owner": "string",
  "repo": "string"
}
```

## Output Format
```json
{
  "tests_generated": 15,
  "tests_passed": 15,
  "tests_failed": 0,
  "coverage_percentage": 95.5,
  "execution_time_ms": 2500,
  "test_files": ["test_module.py"]
}
```

## Algorithm
1. Parse input code
2. Determine test framework for language
3. Generate comprehensive tests via Copilot
4. Create test files
5. Execute tests
6. Collect results
7. Calculate coverage
8. Report findings

## Configuration
```yaml
frameworks:
  python: "pytest"
  javascript: "jest"
  go: "testing"
  java: "junit"
min_coverage: 80
test_timeout: "5m"
include_integration_tests: true
```

## Success Criteria
- Tests are generated for all major functions
- All tests pass
- Coverage meets minimum threshold
- Test files are properly organized
- Execution is fast
