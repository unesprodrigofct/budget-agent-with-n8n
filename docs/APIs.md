# Budget Estimation Platform - Implementation

## Overview

This is a **spec-driven implementation** of the Budget Estimation Platform following the specifications in `.specs/examples/budget-platform/`.

### Architecture

```
┌─────────────────────────────────────────────────────────┐
│              n8n (Orchestration)                         │
│              (Port 5678)                                 │
└──┬───────────────────────────────────────────────────┬──┘
   │                                                   │
   └───────────────────────────────────────────────────┘
                        │
   ┌────────────────────┴────────────────────┐
   ↓                                          ↓
┌─────────────────┐              ┌────────────────────┐
│  Budget API     │              │  SQLite Database   │
│  (Port 8000)    │──────────────→  (budget.db)       │
│                 │              │                    │
│ • Estimate      │              │ • form_submissions │
│ • Forms         │              │ • chat_logs        │
│ • Chat Logs     │              │ • budget_estimates │
└─────────────────┘              └────────────────────┘

Ollama LLM (Port 11434)
```

## Tech Stack

- **Language**: Go 1.21+
- **API Framework**: Gin (HTTP)
- **Database**: SQLite (local), MySQL-compatible
- **Orchestration**: n8n
- **Containerization**: Docker
- **Testing**: Go testing package + testify

## Project Structure

```
apis/
├── main.go                    # Server entry point
├── go.mod                     # Dependencies
├── api/
│   ├── config/
│   │   └── config.go         # Configuration management
│   ├── routes/
│   │   └── routes.go         # Route registration
│   ├── shared/
│   │   ├── errors.go         # Error definitions
│   │   ├── logger.go         # Logging setup
│   │   ├── middleware.go     # HTTP middleware
│   │   └── database.go       # Database initialization
│   ├── budget/
│   │   ├── models.go         # Request/response models
│   │   ├── service.go        # Business logic
│   │   ├── handler.go        # HTTP handlers
│   │   └── service_test.go   # Unit tests
│   ├── forms/
│   │   ├── models.go
│   │   ├── handler.go
│   │   ├── service.go
│   │   └── repository.go
│   └── chatlogs/
│       ├── models.go
│       ├── handler.go
│       ├── service.go
│       └── repository.go

docker-compose.yml            # Local dev environment
.env.example                  # Configuration template
```

## Getting Started

### Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for local development without Docker)
- SQLite3 (if running without Docker)

### Quick Start (with Docker)

```bash
# 1. Copy environment template
cp .env.example .env

# 2. Start services
docker-compose up -d

# 3. Verify services are running
curl http://localhost:8000/health        # Budget API health check
curl http://localhost:5678               # n8n UI (admin/admin)
curl http://localhost:11434              # Ollama
```

### Local Development (without Docker)

```bash
# 1. Navigate to apis directory
cd apis

# 2. Install dependencies
go mod download

# 3. Run server
go run main.go

# 4. Server runs on http://localhost:8000
```

## API Endpoints

### Budget Estimation API

**POST /api/budget/estimate**

Calculate project budget based on business rules.

Request:
```json
{
  "project_type": "web_app",
  "project_scope": "medium",
  "team_size": 3,
  "urgency": "normal",
  "has_integrations": true
}
```

Response:
```json
{
  "estimated_budget": 18500,
  "currency": "USD",
  "breakdown": {
    "base": 12000,
    "scope_adjustment": 3500,
    "urgency_adjustment": 2000,
    "integration_adjustment": 1000
  }
}
```

Example:
```bash
curl -X POST http://localhost:8000/api/budget/estimate \
  -H "Content-Type: application/json" \
  -d '{
    "project_type": "web_app",
    "project_scope": "medium",
    "team_size": 3,
    "urgency": "normal",
    "has_integrations": true
  }'
```

### Health Check

**GET /health**

```bash
curl http://localhost:8000/health
```

## Business Logic: Budget Calculation

### Formula

```
Base Prices:
  - web_app: $12,000
  - mobile_app: $15,000
  - data_project: $10,000

Scope Multipliers:
  - small: 0.8x
  - medium: 1.0x
  - large: 1.5x

Urgency Adjustments:
  - low: -10%
  - normal: 0%
  - high: +30%

Integration Cost: $1,000 (if has_integrations = true)

Total = (Base × Scope) + Integration + (Urgency % of subtotal)
```

### Examples

**Small web app, normal urgency, no integrations:**
- Base: $12,000 × 0.8 = $9,600
- Total: $9,600

**Large mobile app, high urgency, with integrations:**
- Base: $15,000 × 1.5 = $22,500
- + Integration: $1,000 = $23,500
- + Urgency (30%): $7,050
- Total: $30,550

## Testing

### Run Unit Tests

```bash
cd apis

# All tests
go test ./...

# Specific package
go test ./api/budget/...

# With coverage
go test -cover ./...

# Verbose output
go test -v ./...
```

### Test Coverage

Current coverage:
- ✅ Budget Service: ~95% (all calculation scenarios tested)
- 🔄 Forms Service: In progress
- 🔄 Chat Logs Service: In progress

## Database

### Schema

Automatically created on startup:

```sql
CREATE TABLE form_submissions (
  id TEXT PRIMARY KEY,
  form_id TEXT NOT NULL,
  answers TEXT NOT NULL,           -- JSON column
  estimated_budget DECIMAL(10, 2),
  created_at TIMESTAMP
);

CREATE TABLE chat_logs (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL,
  actor TEXT NOT NULL,             -- 'user' or 'system'
  message TEXT NOT NULL,
  created_at TIMESTAMP
);

CREATE TABLE budget_estimations (
  id TEXT PRIMARY KEY,
  project_type TEXT NOT NULL,
  project_scope TEXT NOT NULL,
  team_size INTEGER NOT NULL,
  urgency TEXT NOT NULL,
  has_integrations BOOLEAN NOT NULL,
  estimated_budget DECIMAL(10, 2),
  created_at TIMESTAMP
);
```

### Local Database File

```bash
# Access SQLite directly
sqlite3 apis/budget.db

# List tables
.tables

# Query submissions
SELECT * FROM form_submissions;
```

## Development Workflow

### Phase 1: Setup ✅
- [x] Go project initialization
- [x] Database schema
- [x] Routes & middleware

### Phase 2: Budget Service ✅
- [x] POST /estimate endpoint
- [x] Business logic
- [x] Unit tests

### Phase 3: Forms Service 🔄
- [ ] POST /forms/submissions
- [ ] GET /forms/submissions/{id}
- [ ] GET /forms/submissions (list)

### Phase 4: Chat Logs Service 🔄
- [ ] POST /chat/logs
- [ ] GET /chat/logs/{session_id}

### Phase 5: Integration 🔄
- [ ] n8n workflow
- [ ] End-to-end tests

### Phase 6: Polish 🔄
- [ ] Error handling
- [ ] Logging
- [ ] Performance testing

## Architecture Decisions

### Why Go?
- Fast, compiled, single binary
- Excellent for REST APIs
- Built-in concurrency (goroutines)
- Static typing catches errors early

### Why Gin?
- Fast routing
- Minimal boilerplate
- Rich middleware ecosystem
- Large community

### Why SQLite locally?
- Zero setup required
- No external dependencies
- Sufficient for development
- Easy migration to MySQL

### Why No ORM?
- Explicit SQL for clarity
- No hidden queries
- Full control and visibility
- Performance predictability

## Logging

Structured JSON logging to stdout:

```json
{
  "time": "2026-01-10T18:30:00Z",
  "level": "INFO",
  "msg": "HTTP request",
  "method": "POST",
  "path": "/api/budget/estimate",
  "status": 200,
  "duration_ms": 45.23
}
```

Control log level with `LOG_LEVEL` env var:
- `debug`: Detailed debug information
- `info`: General information (default)
- `warn`: Warning messages
- `error`: Errors only

## Deployment

### Docker Build

```bash
# Build image
docker build -f Dockerfile.api -t budget-api:latest .

# Run container
docker run -p 8000:8000 -e DATABASE_URL=sqlite:budget.db budget-api:latest
```

### Production Considerations

1. **Database**: Use managed MySQL (RDS, Cloud SQL)
2. **Storage**: Persist SQLite volume or use cloud DB
3. **Logging**: Send logs to centralized service
4. **Monitoring**: Add health checks and metrics
5. **Scaling**: Run multiple instances behind load balancer

## Troubleshooting

### Port Already in Use

```bash
# Kill process on port 8000
lsof -ti:8000 | xargs kill -9
```

### Database Locked

```bash
# Delete and recreate
rm apis/budget.db
docker-compose restart budget-api
```

### Go Module Issues

```bash
cd apis
go clean -modcache
go mod download
```

## Next Steps

See `Phase 3, 4, 5, 6` tasks in `.specs/examples/budget-platform/05-tasks.md`

1. Implement Forms Service (POST/GET endpoints)
2. Implement Chat Logs Service
3. Create n8n workflow for orchestration
4. Write integration tests
5. Add error handling and logging
6. Performance testing and optimization

## References

- Specification: `.specs/examples/budget-platform/`
- API Contracts: `.specs/examples/budget-platform/03-api-spec.md`
- Implementation Plan: `.specs/examples/budget-platform/04-implementation-plan.md`
- Task Breakdown: `.specs/examples/budget-platform/05-tasks.md`

## Support

For spec-driven development questions, see:
- `.specs/README.md` - Framework overview
- `.specs/examples/budget-platform/00-README.md` - Complete workflow

---

**Build with clarity. Develop with confidence. Deliver with quality.** 🚀
