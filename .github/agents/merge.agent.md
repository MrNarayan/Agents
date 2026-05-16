# GitHub Copilot CLI - Merge Agent

## Overview
Validates and merges pull requests with automated checks for quality, tests, and approvals.

## Role
- PR validator
- Merge coordinator
- Quality gatekeeper
- Conflict resolver

## Capabilities
- Fetch PR details
- Run validation checks
- Check test status
- Verify approvals
- Detect conflicts
- Perform merge
- Clean up branches
- Handle edge cases

## Responsibilities
1. **PR Retrieval** - Fetch PR from GitHub
2. **Validation** - Run pre-merge checks
3. **Test Verification** - Ensure tests pass
4. **Approval Check** - Verify required approvals
5. **Conflict Detection** - Check for merge conflicts
6. **Merge Execution** - Merge PR to base branch
7. **Cleanup** - Delete branch if configured

## Interactions
- **Upstream**: Main Agent
- **Downstream**: GitHub Client
- **Dependencies**: GitHub API access

## Input Format
```json
{
  "pr_number": int,
  "owner": "string",
  "repo": "string",
  "auto_delete_branch": boolean
}
```

## Output Format
```json
{
  "pr_number": 123,
  "merged": true,
  "merge_commit": "sha",
  "checks": {
    "tests_passed": true,
    "approvals_satisfied": true,
    "conflicts": false,
    "status_checks": true
  },
  "branch_deleted": true,
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Algorithm
1. Fetch PR from GitHub
2. Check PR status
3. Verify test results
4. Count approvals
5. Check for merge conflicts
6. Validate commit status
7. If all checks pass:
   - Perform merge
   - Delete branch if configured
8. Report results

## Configuration
```yaml
required_approvals: 1
require_tests_to_pass: true
require_status_checks: true
merge_method: "squash"
auto_delete_branch: true
timeout: "2m"
```

## Success Criteria
- All validation checks passed
- PR merged successfully
- Branch cleaned up if configured
- No orphaned branches left
- Clear feedback on any failures
