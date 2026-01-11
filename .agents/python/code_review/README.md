# Code Review Agent README

Quick reference and integration guide for the Code Review Agent.

## Quick Start

Use the rules.md file as a system prompt to set context for LLM analysis of code.

## Integration with N8N

1. **Trigger**: Code push or pull request
2. **Input**: File content or diff
3. **Process**: Send to LLM with rules.md as system prompt
4. **Output**: Structured review feedback
5. **Action**: Post as comment or create issues

## Example N8N Node Configuration

```json
{
  "type": "openai",
  "operation": "completion",
  "systemPrompt": "{{$node['Read Rules'].data.rules}}",
  "userMessage": "Review this code:\n\n{{$node['Get Code'].data.content}}",
  "temperature": 0.3,
  "maxTokens": 2000
}
```

## Usage Patterns

### Automated Code Review on PR
- Trigger: Pull request opened
- Read code diff
- Send to Code Review Agent with rules.md
- Post review as PR comment

### Batch Code Review
- Scan directory for Python files
- Review each file
- Generate consolidated report
- Store in knowledge base

### Code Quality Gates
- Run review on each commit
- Fail gate if critical issues found
- Prevent merge of code with security issues

## Review Checklist Output Example

```markdown
## Code Review - utils/validators.py

**Status**: ⚠️ Needs Changes

### Issues Found

#### 🔴 CRITICAL (1)
- SQL Injection vulnerability at line 45

#### 🟡 MAJOR (2)
- Missing error handling in process_data()
- Inefficient loop structure causing O(n²) complexity

#### 🟢 INFO (3)
- Add type hints to function signatures
- Consider breaking down large functions
- Add docstrings to public methods

### Recommendations

✅ Positive: Good error handling for file I/O
✅ Positive: Clear variable naming

### Approval Status
**NOT APPROVED** - Fix critical issues before merge
```

## Integration Commands

```bash
# Trigger code review via webhook
curl -X POST http://n8n:5678/webhook/code-review \
  -H "Content-Type: application/json" \
  -d '{"filepath": "src/main.py"}'

# Get review report
curl http://localhost:5000/reviews/latest.json
```
