# Code Review Agent for Go

Guide for comprehensive code reviews of Go applications.

## Quick Start

Use `rules.md` as system prompt when reviewing Go code.

## Common Go Issues to Watch

- Goroutine leaks
- Unchecked errors
- Race conditions
- Resource leaks (files, connections)
- Non-idiomatic patterns
- Missing context propagation
- Inefficient concurrent code

## Example Review

```markdown
## Go Code Review: payment-service

### File: payment.go

#### 🔴 CRITICAL
1. Goroutine leak detected (line 45)
   - startWorker() launches goroutine but no way to stop it
   - Recommendation: Add context support

#### 🟡 MAJOR
1. Error not wrapped (line 23)
   - Should include context about what failed
   - Change: return fmt.Errorf("processing payment %s: %w", id, err)

2. Non-idiomatic error check (line 67)
   - Using if x != "" then check
   - Go idiom: if len(x) > 0

#### 🟢 INFO
1. Consider table-driven tests
2. Could use context.Background() helper
```

## Tools for Go Code Review

- `go vet`: Static analysis
- `golangci-lint`: Comprehensive linting
- `go test -race`: Race condition detector
- `go mod tidy`: Dependency management

## Integration with N8N

```
1. Code submitted for review
2. Run automated checks (vet, lint)
3. Send to Code Review Agent
4. Generate feedback
5. Post review as comment
```
