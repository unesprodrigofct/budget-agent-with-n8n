# Refactor Agent for Go

Guide for refactoring Go applications effectively.

## Quick Start

Use `rules.md` as system prompt for Go refactoring guidance.

## Go Refactoring Priorities

1. **Correctness**: Does it work?
2. **Readability**: Can others understand it?
3. **Performance**: Is it fast enough?

## Common Go Refactoring Opportunities

- Extract interfaces for testing
- Break down large packages
- Introduce context parameters
- Reduce goroutine complexity
- Consolidate error handling
- Improve error wrapping
- Simplify complex logic
- Table-driven tests
- Remove dead code

## Go Refactoring Checklist

- [ ] All goroutines properly managed
- [ ] Error handling consistent
- [ ] No resource leaks
- [ ] Interfaces minimal and focused
- [ ] Packages have single purpose
- [ ] Tests are table-driven
- [ ] No tight coupling
- [ ] Performance benchmarks OK
- [ ] Code follows Go conventions
- [ ] Naming is clear and idiomatic
