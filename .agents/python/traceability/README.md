# Traceability Agent README

Guide to implementing distributed tracing and audit trails.

## Quick Start

Use `rules.md` as system prompt when designing traceability for distributed systems.

## Key Concepts

### Trace vs Log
- **Trace**: Complete request journey across services
- **Log**: Point-in-time event
- **Together**: Full operational picture

### Trace ID
Unique identifier linking all spans in a request:
```
trace_id: "4bf92f3577b34da6a3ce929d0e0e4736"
```

### Span
Single operation within a trace:
```
{
  "trace_id": "4bf92f...",
  "span_id": "7d2d5e...",
  "parent_span_id": "3f5a23...",
  "operation": "http.request",
  "duration_ms": 145
}
```

## Common Use Cases

### 1. Debug Slow Request
```
Find trace for request
→ Identify slowest span
→ Check database query
→ Find missing index
```

### 2. Trace Data Flow
```
Where did this data come from?
→ API → Service A → Service B
→ Database → External API
→ Cache hit percentage
```

### 3. Compliance Audit
```
Who accessed customer data on Jan 10?
→ Query audit logs
→ Check authorization
→ Document findings
→ Generate report
```

### 4. Investigate Issue
```
Error in Service B
→ Trace all related requests
→ Check Service A calls
→ Review database operations
→ Find root cause
```

## Implementation Checklist

```
□ Trace context propagation (W3C Trace Context)
□ Automatic HTTP instrumentation
□ Database query tracing
□ Cache operation tracing
□ External service call tracing
□ Error tracking in spans
□ Custom span attributes
□ Audit log implementation
□ Log immutability
□ Proper retention policies
```

## N8N Integration

### Workflow: Trace Investigation

```
1. Incident Alert
   ↓
2. Extract trace_id from error
   ↓
3. Query Jaeger for trace
   ↓
4. Analyze span durations
   ↓
5. Find root cause
   ↓
6. Create incident ticket
```

### Workflow: Audit Report

```
1. Trigger: Compliance audit request
   ↓
2. Query audit logs for date range
   ↓
3. Filter by action/user/resource
   ↓
4. Correlate with transactions
   ↓
5. Generate compliance report
```

## Output Format Examples

### Trace Timeline View
```
Timeline for trace: 4bf92f3577b34da6a3ce929d0e0e4736

0ms    ┌─ HTTP Request (api-gateway)
       │
5ms    ├─ Auth Check (auth-service)
       │  └─ DB Query (2ms)
       │
10ms   ├─ Process Order (order-service) ⚠️ SLOW
       │  ├─ Validate Items (3ms)
       │  ├─ Check Inventory (45ms)
       │  │  └─ External API Call (40ms)
       │  └─ Create Record (5ms)
       │
60ms   └─ Response

Total: 60ms
```

### Audit Log Entry
```json
{
  "timestamp": "2024-01-10T14:30:45.123Z",
  "audit_id": "audit_789456",
  "user_id": "user_456",
  "action": "UPDATE",
  "resource_type": "invoice",
  "resource_id": "inv_12345",
  "previous_state": {"amount": 100, "status": "draft"},
  "new_state": {"amount": 120, "status": "confirmed"},
  "change_reason": "Customer requested increase",
  "approver": "admin_001",
  "ip_address": "192.168.1.100",
  "session_id": "sess_xyz789"
}
```

## Trace Context Propagation

### HTTP Headers
```
traceparent: 00-4bf92f3577b34da6a3ce929d0e0e4736-7d2d5e5d1e8b1234-01
tracestate: vendor=value
baggage: userId=user_456,environment=production
```

### Message Queue
```json
{
  "message_id": "msg_123",
  "trace_context": {
    "trace_id": "4bf92f...",
    "parent_span_id": "7d2d5e...",
    "span_id": "new_span_id"
  },
  "payload": {...}
}
```

## Performance Considerations

### Sampling Strategy
- **Always on**: Critical paths, errors, slow requests
- **Probabilistic**: 1 in 100 requests
- **Adaptive**: More sampling during high load

### Storage Optimization
- Sample less important traces
- Compress old traces
- Archive after 30 days
- Delete after 1 year (check compliance)

## Compliance Mapping

### GDPR
- Track data access (who, when, why)
- Document data transfers
- Implement right to be forgotten
- Audit log all modifications

### HIPAA
- Authenticate all data access
- Log all ePHI access
- Immutable audit logs
- 6+ year retention

### PCI-DSS
- Track cardholder data access
- Multi-factor authentication logs
- System activity logs
- 1+ year retention (3 months online)

## Tools Setup

### Jaeger Setup (Docker)
```bash
docker run -p 6831:6831/udp -p 16686:16686 jaegertracing/all-in-one:latest
```

### OpenTelemetry Collector
```bash
docker-compose up -f otel-collector-config.yaml
```

### Trace Visualization
Access at: http://localhost:16686

## Debugging With Traces

### Find Slow Request
```sql
SELECT * FROM traces 
WHERE duration_ms > 1000
AND timestamp > NOW() - INTERVAL 1 HOUR
ORDER BY duration_ms DESC
```

### Find Errors
```sql
SELECT DISTINCT trace_id 
FROM spans 
WHERE status = 'ERROR'
AND timestamp > NOW() - INTERVAL 1 HOUR
```

### Find User's Activities
```sql
SELECT * FROM audit_logs
WHERE user_id = 'user_456'
AND timestamp > NOW() - INTERVAL 7 DAYS
```

## Further Resources

- OpenTelemetry: https://opentelemetry.io
- W3C Trace Context: https://www.w3.org/TR/trace-context/
- Jaeger: https://www.jaegertracing.io
- Semantic Conventions: https://opentelemetry.io/docs/specs/semconv/
