# Observability Agent README

Integration guide for implementing observability recommendations.

## Quick Start

Use `rules.md` as system prompt when asking for observability guidance on your infrastructure/application.

## Common Use Cases

### 1. Audit Existing System
```
Analyze current system observability:
- What's monitored?
- What's missing?
- What could be improved?
- Priority of improvements?
```

### 2. Design Observability for New Feature
```
Plan observability for:
- New microservice
- Database migration
- API endpoint
- Background job
```

### 3. Troubleshoot Production Issue
```
With observability guidance:
- What metrics/logs to check?
- How to trace the problem?
- What to monitor going forward?
```

### 4. Improve Alert Strategy
```
Review alerting:
- Which metrics should alert?
- What thresholds make sense?
- How to reduce alert fatigue?
```

## Integration with N8N Workflows

### Workflow: Monitor System Health

```
1. Collect Metrics → 2. Check Thresholds → 3. Generate Report → 4. Send Alerts
```

### Workflow: Analyze Incident

```
1. Get Logs → 2. Correlate Events → 3. Find Root Cause → 4. Recommend Fix
```

## Key Questions for the Agent

- "How observable is our [service]?"
- "What are critical metrics we're missing?"
- "Should we alert on [metric]?"
- "How to trace [problem] through our system?"
- "What's our current observability debt?"

## Output Examples

### Audit Report
```markdown
## Observability Audit Report

### System: Order Processing Service

#### Logs ✅ Good
- Structured JSON format
- Request correlation IDs
- Error context included

#### Metrics 🟡 Needs Work  
- Missing: P95 latency
- Missing: Database query time
- Missing: Queue depth tracking

#### Traces ⚠️ Critical Gap
- No distributed tracing implemented
- Cannot trace requests across services

### Recommendations
1. Implement OpenTelemetry instrumentation
2. Add latency percentiles to metrics
3. Set up log correlation
```

### Implementation Guide
```markdown
## Observability Plan: Payment Service

### Phase 1: Foundation (Week 1-2)
- [ ] Add structured logging
- [ ] Instrument request handlers
- [ ] Setup metrics collection

### Phase 2: Advanced (Week 3-4)
- [ ] Implement distributed tracing
- [ ] Create dashboards
- [ ] Setup alerting

### Phase 3: Optimization (Week 5+)
- [ ] Anomaly detection
- [ ] SLO/SLI tracking
- [ ] Cost optimization
```

## Metrics Collection Patterns

### RED Method (for services)
- **Rate**: Requests per second
- **Errors**: Error rate
- **Duration**: Response time

### USE Method (for resources)
- **Utilization**: How much capacity used
- **Saturation**: How full the resource is
- **Errors**: How many errors occurred

## N8N Integration Example

```json
{
  "name": "Observability Analysis",
  "nodes": [
    {
      "name": "Code/Config",
      "type": "httpRequest",
      "method": "GET",
      "url": "{{$env.REPO_URL}}/raw/code.py"
    },
    {
      "name": "Observability Agent",
      "type": "openai",
      "systemPrompt": "{{$node['Load Rules'].data}}",
      "messages": "Analyze observability of:\n{{$node['Code/Config'].data}}"
    },
    {
      "name": "Store Report",
      "type": "postgres",
      "query": "INSERT INTO observability_reports..."
    }
  ]
}
```

## Common Metrics to Track

### Business Metrics
- Customer transactions per second
- Successful order completion rate
- Revenue impact of issues
- Customer-visible errors

### Application Metrics
- Request rate
- Error rate
- Response time (p50, p95, p99)
- Database connection pool usage
- Cache hit rate

### Infrastructure Metrics
- CPU usage
- Memory usage
- Disk I/O
- Network bandwidth
- Container/pod resource limits

## Alert Strategy

### Alert if:
✅ Error rate > 1%
✅ P99 latency > threshold
✅ Service down
✅ Data not received in 5 minutes
✅ CPU sustained > 80% for 5 minutes

### Don't alert on:
❌ Warnings
❌ Minor metric deviations
❌ Things no one will act on
❌ Known scheduled maintenance

## Further Reading

- OpenTelemetry docs: https://opentelemetry.io
- Prometheus best practices: https://prometheus.io/docs
- SRE book: https://sre.google
