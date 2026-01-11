# Performance Agent for Go

Guide for performance optimization and profiling in Go.

## Quick Start

Use `rules.md` as system prompt for Go performance analysis.

## Go Performance Tools

- **pprof**: Built-in profiler
- **benchstat**: Statistical comparison
- **trace**: Execution trace analysis
- **delve**: Debugger for detailed inspection

## Common Go Performance Issues

1. **N+1 Queries**: Loop with query per item
2. **Allocations**: Frequent memory allocations
3. **Goroutine Leaks**: Unbounded goroutine growth
4. **Hot Loops**: Complex operations in loops
5. **Locks**: Contention on mutexes

## Performance Profiling Workflow

```
1. Establish baseline
   go test -bench=. -benchmem -cpuprofile=cpu.prof

2. Profile
   go tool pprof cpu.prof

3. Identify hot spots
   (pprof) top

4. Optimize

5. Compare
   go test -bench=. -benchmem > after.txt
   benchstat before.txt after.txt
```

## Performance Optimization Checklist

- [ ] Benchmarks established
- [ ] Profile shows bottleneck
- [ ] Optimization reduces allocations
- [ ] Goroutine count stable
- [ ] Memory usage reasonable
- [ ] Benchmark improvement verified
- [ ] Readability not sacrificed
- [ ] No new memory leaks
- [ ] Changes tested in production-like environment

## Example Optimizations

### String Concatenation
```go
// SLOW
for _, s := range strings {
    result += s  // Allocates each iteration
}

// FAST
var buf strings.Builder
for _, s := range strings {
    buf.WriteString(s)  // Single allocation
}
result := buf.String()
```

### Memory Reuse
```go
// Inefficient
func process(items []Item) {
    for _, item := range items {
        data := []byte{}  // Allocates each iteration
        data = transform(item, data)
    }
}

// Efficient
func process(items []Item) {
    data := make([]byte, 0, 1024)  // Pre-allocated
    for _, item := range items {
        data = data[:0]  // Reuse
        data = transform(item, data)
    }
}
```
