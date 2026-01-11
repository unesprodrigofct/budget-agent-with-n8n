# Phase 4: Implementation Plan – Budget Estimation Platform

## Overview

This document defines **HOW** we'll build the system described in the specifications.

**Based on**: Constitution, Feature Spec, and API Spec

**Scope**: Architecture, tech stack, database schema, deployment

---

## Architecture Overview

### Conceptual Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    n8n Workflows                         │
│  ┌──────────────────────────────────────────────────┐   │
│  │ Workflow: Form Submission → Budget → Storage     │   │
│  │ - Listens on webhook (form submitted)            │   │
│  │ - Calls Budget Estimation API                    │   │
│  │ - Stores in Forms API                            │   │
│  │ - Stores in Chat Logs API                        │   │
│  │ - Returns response to user                       │   │
│  └──────────────────────────────────────────────────┘   │
└───┬───────────────────────────────────────────────┬─────┘
    │                                               │
    │ HTTP REST                                     │ HTTP REST
    ↓                                               ↓
┌─────────────────────────────────────────────────────────┐
│                  Go Microservices                        │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  Budget Estimation Service (Port 8001)                 │
│  ├─ Handler: POST /estimate                            │
│  ├─ Service: CalculateEstimate (business logic)        │
│  └─ No persistence (stateless)                         │
│                                                         │
│  Forms Service (Port 8002)                             │
│  ├─ Handler: POST /forms/submissions                   │
│  ├─ Handler: GET /forms/submissions/{id}               │
│  ├─ Handler: GET /forms/submissions                    │
│  ├─ Service: StoreSubmission (validation)              │
│  ├─ Repository: FormSubmissionRepository               │
│  └─ Database: form_submissions table                   │
│                                                         │
│  Chat Logs Service (Port 8003)                         │
│  ├─ Handler: POST /chat/logs                           │
│  ├─ Handler: GET /chat/logs/{session_id}               │
│  ├─ Service: StoreMessage (validation)                 │
│  ├─ Repository: ChatLogRepository                      │
│  └─ Database: chat_logs table                          │
│                                                         │
└─────────────────────────────┬───────────────────────────┘
                              │
                              │ SQL
                              ↓
                    ┌──────────────────┐
                    │   SQLite / MySQL │
                    ├──────────────────┤
                    │  form_submissions│
                    │  chat_logs       │
                    │  budget_calcs    │
                    └──────────────────┘
```

### Folder Structure

```
budget-platform/
├── docker-compose.yml             # Local development
├── .env                            # Configuration
├── README.md                       # Documentation
│
├── api/                            # Go APIs
│   ├── main.go                     # Server startup
│   ├── routes.go                   # Route registration
│   ├── config/
│   │   └── config.go               # Configuration management
│   │
│   ├── budget/
│   │   ├── handler.go              # HTTP handlers
│   │   ├── service.go              # Business logic
│   │   └── models.go               # Domain models
│   │
│   ├── forms/
│   │   ├── handler.go              # HTTP handlers
│   │   ├── service.go              # Business logic
│   │   ├── repository.go           # Data access
│   │   └── models.go               # Domain models
│   │
│   ├── chat_logs/
│   │   ├── handler.go              # HTTP handlers
│   │   ├── service.go              # Business logic
│   │   ├── repository.go           # Data access
│   │   └── models.go               # Domain models
│   │
│   └── shared/
│       ├── errors.go               # Error types
│       ├── database.go             # DB connection
│       ├── middleware.go           # HTTP middleware
│       └── logger.go               # Logging
│
├── db/
│   ├── schema.sql                  # Schema definition
│   ├── seeds.sql                   # Test data
│   └── migrations/
│       ├── 001_initial_schema.sql
│       ├── 002_add_indexes.sql
│       └── ...
│
├── n8n/
│   └── workflows/
│       ├── form_submission.json    # Main orchestration
│       ├── chat_interaction.json   # Chat workflow
│       └── README.md
│
├── tests/
│   ├── budget_test.go
│   ├── forms_test.go
│   ├── chat_logs_test.go
│   └── integration_test.go
│
├── Dockerfile                      # Container definition
└── go.mod                          # Dependency management
```

---

## Technology Stack

### Languages & Frameworks
- **Language**: Go 1.21+
- **HTTP Framework**: Gin (fast, modular, middleware support)
- **Database Driver**: database/sql + sqlc or sqlx (explicit queries)
- **Logging**: log/slog (Go 1.21 standard library)
- **Testing**: testing.T (standard library) + testify for assertions

**Why Gin over Echo/Chi?**
- Community: Large, proven in production
- Performance: Excellent routing and middleware handling
- Simplicity: Minimal boilerplate, easy to learn
- Ecosystem: Rich middleware library

### Data Storage

#### Local Development
- **Database**: SQLite
- **Connection**: `file:budget.db?mode=memory` for testing, `file:budget.db` for development
- **No ORM**: Raw SQL queries (clarity, control, no hidden costs)

#### Production
- **Database**: MySQL 8.0+
- **Connection**: Cloud SQL or RDS
- **Schema**: Identical to SQLite (MySQL-compatible)

#### Schema Overview

```sql
-- form_submissions table
CREATE TABLE form_submissions (
    id                  UUID PRIMARY KEY,
    form_id             VARCHAR(100) NOT NULL,
    answers             JSON NOT NULL,           -- Flexible key-value pairs
    estimated_budget    DECIMAL(10, 2),          -- Calculated budget
    created_at          TIMESTAMP NOT NULL DEFAULT NOW(),
    INDEX(form_id),
    INDEX(created_at)
);

-- chat_logs table
CREATE TABLE chat_logs (
    id                  UUID PRIMARY KEY,
    session_id          UUID NOT NULL,
    actor               VARCHAR(20) NOT NULL,    -- 'user' or 'system'
    message             TEXT NOT NULL,
    created_at          TIMESTAMP NOT NULL DEFAULT NOW(),
    INDEX(session_id),
    INDEX(created_at)
);

-- budget_estimations table (optional, for analytics)
CREATE TABLE budget_estimations (
    id                  UUID PRIMARY KEY,
    project_type        VARCHAR(50) NOT NULL,
    project_scope       VARCHAR(20) NOT NULL,
    team_size           INT NOT NULL,
    urgency             VARCHAR(20) NOT NULL,
    has_integrations    BOOLEAN NOT NULL,
    estimated_budget    DECIMAL(10, 2) NOT NULL,
    created_at          TIMESTAMP NOT NULL DEFAULT NOW(),
    INDEX(created_at)
);
```

### Orchestration & Workflow

- **Tool**: n8n (self-hosted via Docker)
- **Purpose**: Coordinate multi-step workflows
- **Responsibility**: Routing and error handling only
- **Business Logic Location**: Go services, not n8n

#### n8n Workflow: Form Submission

```
1. Webhook Trigger (form submitted)
   ↓
2. HTTP Call: POST /api/budget/estimate
   ↓
3. HTTP Call: POST /api/forms/submissions
   ↓
4. HTTP Call: POST /api/chat/logs (if chat context)
   ↓
5. Respond to User (with budget)
```

---

## API Layer Design

### Handler Pattern

Each endpoint has a handler that:
1. Validates HTTP input (request body, query params)
2. Calls service layer
3. Returns HTTP response (JSON or error)

```go
// budget/handler.go
func (h *Handler) Estimate(c *gin.Context) {
    var req EstimateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{...})
        return
    }
    
    result, err := h.svc.Estimate(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{...})
        return
    }
    
    c.JSON(http.StatusOK, result)
}
```

### Middleware

- **Logging**: Structured logging (request/response summary)
- **Recovery**: Panic recovery (don't crash server)
- **CORS**: Allow n8n and local access
- **Timeout**: 30 second request timeout

---

## Service Layer Design

### Budget Service (Stateless)

Implements business rules for calculation.

```go
type CalculateEstimateRequest struct {
    ProjectType      string
    ProjectScope     string
    TeamSize         int
    Urgency          string
    HasIntegrations  bool
}

type CalculateEstimateResponse struct {
    EstimatedBudget number
    Currency        string
    Breakdown       map[string]number
}

// CalculateEstimate implements business logic
func (s *Service) CalculateEstimate(ctx context.Context, req *CalculateEstimateRequest) (*CalculateEstimateResponse, error)
```

**No persistence**: Just calculation, returns immediately

### Forms Service (Stateful)

Validates and stores form submissions.

```go
type StoreSubmissionRequest struct {
    FormID  string
    Answers map[string]interface{}
}

// StoreSubmission validates and persists
func (s *Service) StoreSubmission(ctx context.Context, req *StoreSubmissionRequest) (string, error)
```

Calls Repository for persistence.

### Chat Logs Service (Stateful)

Validates and stores chat messages.

```go
type StoreMessageRequest struct {
    SessionID string
    Actor     string
    Message   string
}

// StoreMessage validates and persists
func (s *Service) StoreMessage(ctx context.Context, req *StoreMessageRequest) (string, error)
```

Calls Repository for persistence.

---

## Repository Layer Design

### Pattern

Data access abstraction. Repositories:
- Handle SQL queries
- Map database rows to domain models
- Return errors for not found, etc.

```go
// FormSubmissionRepository
type FormSubmissionRepository struct {
    db *sql.DB
}

func (r *FormSubmissionRepository) Create(ctx context.Context, submission *FormSubmission) error
func (r *FormSubmissionRepository) GetByID(ctx context.Context, id string) (*FormSubmission, error)
func (r *FormSubmissionRepository) List(ctx context.Context, skip, limit int) ([]*FormSubmission, error)
```

**Why not ORM?**
- **Clarity**: SQL is explicit, no hidden queries
- **Control**: Exactly what executes
- **Performance**: No N+1 queries, no unnecessary JOINs
- **Transparency**: Reviews can verify SQL correctness

---

## Error Handling Strategy

### Error Types

```go
type AppError struct {
    Code    string // VALIDATION_ERROR, NOT_FOUND, INTERNAL_ERROR
    Message string
    HTTPStatus int
    Cause   error  // Original error (for logging)
}
```

### Error Handling Pattern

```go
// Validate input
if err := req.Validate(); err != nil {
    return nil, NewAppError("VALIDATION_ERROR", err.Error(), http.StatusBadRequest, err)
}

// Database error
if err := repo.Create(ctx, submission); err != nil {
    if isNotFound(err) {
        return nil, NewAppError("NOT_FOUND", "Submission not found", 404, err)
    }
    return nil, NewAppError("INTERNAL_ERROR", "Database error", 500, err)
}
```

### Logging

- **Info**: API calls (method, endpoint, status, duration)
- **Error**: Errors with context (what failed, why, relevant IDs)
- **Debug**: Request/response bodies (local dev only)

---

## Testing Strategy

### Unit Tests

Test business logic in isolation.

```go
func TestCalculateEstimate_SmallProject(t *testing.T) {
    svc := NewService()
    result, err := svc.CalculateEstimate(context.Background(), &CalculateEstimateRequest{
        ProjectType: "web_app",
        ProjectScope: "small",
        // ...
    })
    
    assert.NoError(t, err)
    assert.Equal(t, 9600, result.EstimatedBudget) // 12000 * 0.8
}
```

### Integration Tests

Test APIs against real database.

```go
func TestPostEstimate_Success(t *testing.T) {
    server := setupTestServer(t)
    defer server.Stop()
    
    resp := httptest.NewRequest("POST", "/estimate", requestBody)
    recorder := httptest.NewRecorder()
    
    server.ServeHTTP(recorder, resp)
    
    assert.Equal(t, http.StatusOK, recorder.Code)
    // Verify response format and content
}
```

### Test Database

- **Isolation**: Each test gets fresh database
- **Cleanup**: Automatic rollback or in-memory SQLite
- **Speed**: Sub-second test execution

---

## Deployment Architecture

### Local (Docker Compose)

```yaml
# docker-compose.yml
services:
  api:
    image: budget-api:latest
    ports:
      - "8001:8001"
      - "8002:8002"
      - "8003:8003"
    environment:
      - DB_URL=sqlite:budget.db
  
  n8n:
    image: n8nio/n8n
    ports:
      - "5678:5678"
    volumes:
      - n8n_data:/home/node/.n8n
```

### Production (Kubernetes)

```yaml
# kubernetes deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: budget-api
spec:
  replicas: 3  # Horizontal scaling
  containers:
    - name: budget-api
      image: budget-api:v1.0.0
      env:
        - name: DB_URL
          valueFrom:
            secretKeyRef:
              name: db-credentials
              key: url
```

---

## Configuration Management

### Environment Variables

```
# Development
DB_URL=sqlite:budget.db
LOG_LEVEL=debug
PORT=8000

# Production
DB_URL=mysql://user:pass@prod-db.com/budget
LOG_LEVEL=info
PORT=8000
```

**Never**: Hardcode secrets or config
**Always**: Use environment variables

---

## Monitoring & Observability

### Logging
- Structured JSON logs
- Fields: timestamp, level, message, request_id, error details

### Metrics (Future)
- Request count by endpoint
- Response time percentiles
- Error rate
- Database query performance

### Health Checks
- GET /health → database connection status
- Used by load balancers for service availability

---

## Summary: Key Decisions

| Decision | Rationale |
|----------|-----------|
| **Go** | Performance, simplicity, production-ready |
| **Gin** | Fast, minimal boilerplate, large community |
| **Raw SQL** | Clarity, control, no hidden performance costs |
| **n8n** | Visual workflows, easy debugging, no code |
| **SQLite locally** | Zero setup, sufficient for development |
| **Separate services** | Clear concerns, independent scaling |
| **Stateless APIs** | Horizontally scalable, simple deployment |
| **Explicit errors** | No surprises, clear debugging |
| **Comprehensive tests** | Confidence in production behavior |

---

**Next**: Read `05-tasks.md` to see the specific work items
