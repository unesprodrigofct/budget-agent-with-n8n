# Phase 1: Constitution – Budget Estimation Platform

## Project Vision

Build a **portfolio-grade backend system** that demonstrates:
- Clear separation of concerns
- Deterministic business logic
- Professional API design
- Scalable orchestration
- Production-ready architecture

A local-first platform that calculates project budgets, stores submissions, and logs interactions through well-designed Go APIs orchestrated by n8n.

---

## Core Principles

### 1. Specification First
- Specs define behavior before code is written
- Business rules are declarative, not procedural
- Contracts are explicit and tested

### 2. Separation of Concerns
- **API Layer**: HTTP, validation, serialization
- **Service Layer**: Business logic, rules, orchestration
- **Repository Layer**: Data persistence, queries
- **Domain Layer**: Pure business objects, no framework dependencies

### 3. n8n as Orchestrator, Not Computation
- n8n handles **routing and workflow coordination**
- **No business logic** lives in n8n
- Services are consumed, not created, by n8n
- Workflows are **declarative**, repeatable

### 4. Stateless, Deterministic APIs
- Given same input, always same output
- No implicit state or side effects
- Testable in isolation
- Horizontally scalable

### 5. Local-First Design
- Everything runs locally with Docker
- SQLite for development, MySQL-compatible for production
- No external dependencies (except N8N)
- Self-contained, portable

### 6. Type Safety & Clarity
- Go's static typing catches errors early
- Clear struct definitions = clear contracts
- Interface-based design for flexibility
- No surprises at runtime

---

## Tech Stack Standards

### Languages
- **Backend**: Go (1.21+)
  - Why: Fast, compiled, concurrent, statically typed, excellent for APIs
  - Not Python: Performance, clarity, production readiness for this use case
- **Orchestration**: n8n
  - Why: Visual workflows, easy debugging, no code required
  - Hosted or self-hosted deployment

### API Style
- **Protocol**: REST over HTTP/JSON
- **Spec**: OpenAPI 3.0 (for documentation and client generation)
- **Framework**: Gin (lightweight, fast, modular)
- **Transport**: JSON request/response bodies

### Data Storage
- **Local**: SQLite
- **Production**: MySQL-compatible (RDS, Cloud SQL, etc.)
- **Schema**: Version controlled, migrations as code
- **ORM**: Not required; queries written explicitly for clarity

### Infrastructure
- **Containerization**: Docker
- **Orchestration**: Docker Compose (local), Kubernetes (production)
- **Databases**: Run as containers
- **Storage**: Local volumes for SQLite, managed DBs for production

### Code Organization
```
apis/
├── budget/            # Budget estimation service
├── forms/             # Form submission service
├── chat-logs/         # Chat logging service
├── shared/            # Shared models, errors
└── main.go            # Server setup, routes

n8n/
└── workflows/         # n8n workflow definitions

db/
└── migrations/        # SQL migrations (version controlled)
```

---

## Development Standards

### Code Style
- ✅ Clear, idiomatic Go
- ✅ Interface-based design over concrete types
- ✅ Explicit error handling (`if err != nil`)
- ✅ Receiver methods, not static functions
- ✅ Comments for "why", not "what"

### Testing Standards
- ✅ Unit tests for business logic
- ✅ Integration tests for APIs
- ✅ Test coverage > 80%
- ✅ Table-driven tests for scenarios
- ✅ Mocks for external dependencies

### API Standards
- ✅ Consistent naming (snake_case for JSON keys)
- ✅ HTTP status codes follow RFC 7231
- ✅ Error responses have consistent format
- ✅ Pagination where needed
- ✅ Request validation before processing

### Documentation Standards
- ✅ OpenAPI 3.0 for API contracts
- ✅ Code comments for non-obvious logic
- ✅ README for each service
- ✅ Spec files stay up-to-date with code
- ✅ Changelog for breaking changes

---

## Compliance & Security Standards

### Security
- ✅ Input validation on all endpoints
- ✅ SQL injection prevention (parameterized queries)
- ✅ CORS headers as needed
- ✅ Rate limiting for public APIs
- ✅ No sensitive data in logs

### Reliability
- ✅ Graceful error handling
- ✅ Retry logic for transient failures
- ✅ Request timeout settings
- ✅ Health check endpoints
- ✅ Structured logging for debugging

### Auditability
- ✅ All submissions recorded with timestamp
- ✅ Chat logs preserved for compliance
- ✅ No data deletion, only logical archiving
- ✅ API requests logged with request/response summary

---

## Deployment Strategy

### Local Development
```bash
# Everything runs locally
docker-compose up

# Services available at:
# - Budget API: http://localhost:8001
# - Forms API: http://localhost:8002
# - Chat Logs API: http://localhost:8003
# - n8n: http://localhost:5678
# - Database: localhost:3306 (MySQL) or SQLite file
```

### Production
- Containerized services in Kubernetes
- Cloud-managed databases (RDS, Cloud SQL)
- n8n as managed service
- CDN for static content
- Cloud logging and monitoring

---

## Success Criteria

### Portfolio Quality
- ✅ System design diagram in README
- ✅ All APIs documented with examples
- ✅ Code is clean and idiomatic
- ✅ Tests demonstrate understanding

### Technical Quality
- ✅ All endpoints working, tested
- ✅ Error handling comprehensive
- ✅ Performance acceptable (< 100ms response time)
- ✅ No memory leaks, no goroutine leaks

### Architectural Quality
- ✅ Clear separation of layers
- ✅ Services are loosely coupled
- ✅ Easy to add new endpoints
- ✅ Easy to change storage layer

---

## Decision Log

### Why Go Instead of Python?
- **Performance**: Compiled, single binary, fast HTTP handling
- **Clarity**: Static typing catches errors; explicit is better than implicit
- **Deployment**: No runtime, no dependencies to manage
- **Concurrency**: Native goroutines for handling multiple requests
- **Portfolio**: Shows understanding of production-grade systems

### Why Gin Instead of Echo/Chi?
- **Community**: Large, well-maintained, widely used
- **Speed**: Excellent performance for REST APIs
- **Simplicity**: Easy to understand, minimal boilerplate
- **Middleware**: Rich ecosystem of middleware

### Why SQLite for Local?
- **Zero Setup**: File-based, no server to run
- **Complete**: Handles joins, transactions, constraints
- **Testable**: Easy to create test databases
- **Production Path**: MySQL migration is straightforward

### Why n8n for Orchestration?
- **Visual**: Non-programmers can understand workflows
- **Debuggable**: Can see data flow at each step
- **Self-Hosted**: Can run locally and in cloud
- **Integration**: 900+ integrations built-in

---

## Team Alignment

### Before Starting Code
- [ ] Team agrees on Go as primary language
- [ ] n8n is approved for orchestration
- [ ] Database strategy is clear (SQLite → MySQL)
- [ ] API versioning strategy is decided
- [ ] Error handling patterns are defined

### Code Review Checklist
- [ ] Follows Go idioms and style guide
- [ ] Separation of concerns is maintained
- [ ] Tests cover happy path and edge cases
- [ ] No business logic in HTTP handlers
- [ ] Errors are handled explicitly

### Deployment Checklist
- [ ] All environments use same code
- [ ] Configuration is environment-specific, not code-specific
- [ ] Migrations are testable and reversible
- [ ] Rollback procedure is documented

---

## References

- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Effective Go](https://golang.org/doc/effective_go)
- [12 Factor App](https://12factor.net/)
- [REST API Best Practices](https://restfulapi.net/)
- [OpenAPI 3.0 Specification](https://spec.openapis.org/oas/v3.0.0)

---

**Next**: Read `02-feature-spec.md` to understand what we're building
