# Phase 5: Tasks Breakdown – Budget Estimation Platform

## Overview

This document breaks down the implementation plan into specific, actionable tasks.

**Each task is**:
- ✅ Implementable by one person
- ✅ Completable in 1-3 days
- ✅ Has clear acceptance criteria
- ✅ Has defined dependencies

**Estimated Total Effort**: 8-10 developer-days

---

## Task Dependency Graph

```
Phase 1: Setup (Day 1)
├─ Task 1.1: Project setup
├─ Task 1.2: Database setup
└─ Task 1.3: Route structure

Phase 2: Budget Service (Day 2)
└─ Task 2.1: Budget estimation handler & service

Phase 3: Forms Service (Days 3-4)
├─ Task 3.1: Forms table & repository
├─ Task 3.2: Forms handler & service
└─ Task 3.3: Forms tests

Phase 4: Chat Logs Service (Days 5-6)
├─ Task 4.1: Chat logs table & repository
├─ Task 4.2: Chat logs handler & service
└─ Task 4.3: Chat logs tests

Phase 5: Integration (Days 7-8)
├─ Task 5.1: n8n workflow
├─ Task 5.2: End-to-end integration tests
└─ Task 5.3: Documentation & deployment

Phase 6: Polish (Day 9-10)
├─ Task 6.1: Error handling & logging
├─ Task 6.2: Performance testing
└─ Task 6.3: Code review & refactoring
```

---

## Phase 1: Project Setup

### Task 1.1: Project Initialization

**Objective**: Set up Go project structure, dependencies, and Docker

**Effort**: 2-3 hours

**Acceptance Criteria**:
- [ ] Go project initialized with go.mod
- [ ] Dependencies installed: gin, database/sql, testify
- [ ] Dockerfile builds successfully
- [ ] docker-compose.yml runs locally
- [ ] Project runs: `docker-compose up`

**Deliverables**:
- `go.mod` with dependencies
- `Dockerfile` with Go 1.21
- `docker-compose.yml` with services
- `.env.example`
- `main.go` (basic server setup)

**Dependencies**: None

---

### Task 1.2: Database Setup

**Objective**: Create SQLite/MySQL database schema with migrations

**Effort**: 2-3 hours

**Acceptance Criteria**:
- [ ] Schema file defines all tables (form_submissions, chat_logs, budget_estimations)
- [ ] Migrations are version controlled
- [ ] Database initializes on startup
- [ ] Schema supports both SQLite and MySQL
- [ ] Indexes are defined for performance

**Deliverables**:
- `db/schema.sql` (complete schema)
- `db/migrations/001_initial_schema.sql`
- Database initialization code
- Test database setup

**Dependencies**:
- Task 1.1 (project setup)

---

### Task 1.3: Route Structure & Middleware

**Objective**: Set up HTTP router, middleware, and error handling

**Effort**: 2 hours

**Acceptance Criteria**:
- [ ] Gin router configured
- [ ] Middleware added: logging, recovery, CORS, timeout
- [ ] Error response format consistent
- [ ] Health check endpoint at GET /health
- [ ] Server starts on ports 8001, 8002, 8003

**Deliverables**:
- `api/routes.go` (route registration)
- `api/shared/middleware.go` (middleware)
- `api/shared/errors.go` (error types)
- `api/shared/logger.go` (logging setup)

**Dependencies**:
- Task 1.1 (project setup)

---

## Phase 2: Budget Service

### Task 2.1: Budget Estimation Endpoint

**Objective**: Implement POST /estimate with calculation logic

**Effort**: 4 hours

**Acceptance Criteria**:
- [ ] Endpoint accepts POST /estimate with JSON body
- [ ] Validates all input fields (project_type, scope, team_size, urgency, integrations)
- [ ] Calculates budget correctly (business logic verified)
- [ ] Returns itemized breakdown (base, adjustments)
- [ ] Returns error for invalid input (400)
- [ ] Unit tests cover all calculation scenarios
- [ ] Integration test calls endpoint

**Deliverables**:
- `api/budget/models.go` (request/response structs)
- `api/budget/handler.go` (HTTP handler)
- `api/budget/service.go` (calculation logic)
- `api/budget/handler_test.go` (tests)
- `api/budget/service_test.go` (tests)

**Test Scenarios**:
- [ ] Small web app (baseline)
- [ ] Large data project (high cost)
- [ ] High urgency adds 30%
- [ ] With integrations adds $1000
- [ ] Invalid project_type returns error
- [ ] Missing field returns error

**Dependencies**:
- Task 1.1 (project setup)
- Task 1.3 (routes & middleware)

---

## Phase 3: Forms Service

### Task 3.1: Forms Data Layer

**Objective**: Create form_submissions table and repository

**Effort**: 3 hours

**Acceptance Criteria**:
- [ ] form_submissions table created (id, form_id, answers, created_at)
- [ ] UUID primary key
- [ ] JSON column for flexible answers
- [ ] Indexes on form_id and created_at
- [ ] FormSubmissionRepository struct implements CRUD
- [ ] Create, GetByID, List methods work
- [ ] Tests cover database operations

**Deliverables**:
- Schema in `db/schema.sql`
- `api/forms/models.go` (FormSubmission struct)
- `api/forms/repository.go` (CRUD operations)
- `api/forms/repository_test.go` (tests)

**Test Scenarios**:
- [ ] Create submission with valid data
- [ ] Retrieve submission by ID
- [ ] List submissions with pagination
- [ ] Handle missing submission (error)

**Dependencies**:
- Task 1.2 (database setup)

---

### Task 3.2: Forms HTTP Handlers & Service

**Objective**: Implement POST/GET forms endpoints

**Effort**: 3 hours

**Acceptance Criteria**:
- [ ] POST /forms/submissions creates and returns ID
- [ ] GET /forms/submissions/{id} retrieves full record
- [ ] GET /forms/submissions lists with pagination
- [ ] Validates form_id and answers present
- [ ] Service layer does validation before repo call
- [ ] Error handling for invalid input (400)
- [ ] Error handling for not found (404)

**Deliverables**:
- `api/forms/handler.go` (three endpoints)
- `api/forms/service.go` (validation logic)
- `api/forms/handler_test.go` (integration tests)

**Test Scenarios**:
- [ ] POST creates with ID returned
- [ ] POST rejects missing form_id
- [ ] GET retrieves stored submission
- [ ] GET returns 404 for unknown ID
- [ ] List returns paginated results

**Dependencies**:
- Task 3.1 (repository)
- Task 1.3 (routes)

---

### Task 3.3: Forms Testing & Edge Cases

**Objective**: Comprehensive tests for edge cases

**Effort**: 2 hours

**Acceptance Criteria**:
- [ ] Test with empty answers object (should fail)
- [ ] Test with very long form_id (should fail)
- [ ] Test concurrent POST requests
- [ ] Test pagination boundaries
- [ ] Test with special characters in answers
- [ ] 80%+ code coverage

**Deliverables**:
- Extended test cases in handler and service tests

**Dependencies**:
- Task 3.2 (handlers)

---

## Phase 4: Chat Logs Service

### Task 4.1: Chat Logs Data Layer

**Objective**: Create chat_logs table and repository

**Effort**: 2.5 hours

**Acceptance Criteria**:
- [ ] chat_logs table created (id, session_id, actor, message, created_at)
- [ ] Indexes on session_id and created_at
- [ ] ChatLogRepository implements Create and List
- [ ] Tests verify database operations

**Deliverables**:
- Schema in `db/schema.sql`
- `api/chat_logs/models.go` (ChatLog struct)
- `api/chat_logs/repository.go` (CRUD)
- `api/chat_logs/repository_test.go` (tests)

**Dependencies**:
- Task 1.2 (database setup)

---

### Task 4.2: Chat Logs Handlers & Service

**Objective**: Implement POST/GET chat endpoints

**Effort**: 3 hours

**Acceptance Criteria**:
- [ ] POST /chat/logs stores message with auto-timestamp
- [ ] GET /chat/logs/{session_id} retrieves all messages
- [ ] Validates actor is 'user' or 'system'
- [ ] Validates message is 1-5000 characters
- [ ] Service validates before repo
- [ ] Returns error for invalid input

**Deliverables**:
- `api/chat_logs/handler.go` (two endpoints)
- `api/chat_logs/service.go` (validation)
- `api/chat_logs/handler_test.go` (tests)

**Dependencies**:
- Task 4.1 (repository)
- Task 1.3 (routes)

---

### Task 4.3: Chat Logs Testing

**Objective**: Comprehensive tests

**Effort**: 2 hours

**Acceptance Criteria**:
- [ ] Test POST with valid data
- [ ] Test POST rejects invalid actor
- [ ] Test GET retrieves session messages in order
- [ ] Test timestamp is auto-generated
- [ ] Test 80%+ code coverage

**Dependencies**:
- Task 4.2 (handlers)

---

## Phase 5: Integration

### Task 5.1: n8n Workflow Setup

**Objective**: Create n8n workflow orchestrating the APIs

**Effort**: 2 hours

**Acceptance Criteria**:
- [ ] n8n workflow triggers on webhook
- [ ] Step 1: Call POST /estimate
- [ ] Step 2: Call POST /forms/submissions
- [ ] Step 3: Call POST /chat/logs
- [ ] Workflow returns final budget to user
- [ ] Error handling: if step fails, return error

**Deliverables**:
- `n8n/workflows/form_submission.json` (exported workflow)
- `n8n/README.md` (how to import and use)

**Workflow Details**:
```
1. Webhook Trigger
   └─ POST body: form_id, answers, session_id, user_message

2. HTTP Call: Budget Estimation
   ├─ URL: POST http://localhost:8001/estimate
   ├─ Body: answers (project_type, scope, team_size, urgency, integrations)
   └─ Output: estimated_budget, breakdown

3. HTTP Call: Forms Storage
   ├─ URL: POST http://localhost:8002/forms/submissions
   ├─ Body: form_id, answers
   └─ Output: submission_id

4. HTTP Call: Chat Logs Storage
   ├─ URL: POST http://localhost:8003/chat/logs
   ├─ Body: session_id, actor, message
   └─ Output: log_id

5. Respond
   └─ Return JSON: submission_id, estimated_budget, breakdown
```

**Dependencies**:
- Task 2.1 (budget service)
- Task 3.2 (forms service)
- Task 4.2 (chat service)

---

### Task 5.2: Integration Tests

**Objective**: End-to-end test of full workflow

**Effort**: 2 hours

**Acceptance Criteria**:
- [ ] Create test that calls all three APIs
- [ ] Verify data flows through n8n workflow correctly
- [ ] Test error handling (one service fails)
- [ ] Test database contains submitted data after workflow
- [ ] Performance test: full flow < 150ms

**Deliverables**:
- `tests/integration_test.go` (full workflow test)

**Test Scenario**:
```
1. Call workflow webhook with form data
2. Verify budget was calculated correctly
3. Verify submission was stored in forms table
4. Verify messages were stored in chat_logs table
5. Verify response contains all expected fields
```

**Dependencies**:
- All service tasks (2.1, 3.2, 4.2)
- Task 5.1 (workflow)

---

### Task 5.3: Documentation & Initial Deployment

**Objective**: Document how to build, run, and deploy

**Effort**: 2 hours

**Acceptance Criteria**:
- [ ] README.md with project overview
- [ ] README includes: architecture diagram, API endpoints, tech stack
- [ ] CONTRIBUTING.md with setup instructions
- [ ] DEPLOYMENT.md with production setup
- [ ] docker-compose up works end-to-end
- [ ] All APIs accessible and responding

**Deliverables**:
- `README.md` (complete project documentation)
- `CONTRIBUTING.md` (setup and development guide)
- `DEPLOYMENT.md` (production deployment guide)

**Dependencies**:
- All previous tasks

---

## Phase 6: Polish

### Task 6.1: Error Handling & Logging

**Objective**: Implement comprehensive error handling and structured logging

**Effort**: 2 hours

**Acceptance Criteria**:
- [ ] All errors logged with context (request ID, user, action)
- [ ] Structured JSON logs
- [ ] Error codes consistent across all services
- [ ] No sensitive data in logs
- [ ] Health check endpoint working

**Deliverables**:
- Enhanced `api/shared/logger.go`
- Consistent error logging across all handlers

**Dependencies**:
- All service tasks

---

### Task 6.2: Performance & Load Testing

**Objective**: Verify performance meets spec (< 100ms per endpoint)

**Effort**: 2 hours

**Acceptance Criteria**:
- [ ] Load test: 100 concurrent requests/second
- [ ] Budget endpoint: < 50ms
- [ ] Forms POST: < 30ms
- [ ] Chat POST: < 20ms
- [ ] Database queries optimized with indexes
- [ ] No goroutine leaks

**Deliverables**:
- Load test script
- Performance report

**Dependencies**:
- All services complete

---

### Task 6.3: Code Review & Refactoring

**Objective**: Clean up code, verify idioms, prepare for production

**Effort**: 2-3 hours

**Acceptance Criteria**:
- [ ] All code follows Go style guide (gofmt, golint)
- [ ] Functions are well-documented
- [ ] Error handling is explicit (no silent failures)
- [ ] Interfaces are minimal and clear
- [ ] No dead code or unused imports
- [ ] Code review checklist passed

**Deliverables**:
- Refactored code
- Documented functions and packages

**Dependencies**:
- All previous tasks

---

## Summary

| Phase | Tasks | Days | Effort |
|-------|-------|------|--------|
| 1: Setup | 3 tasks | 1 | 6-8 hours |
| 2: Budget | 1 task | 1 | 4 hours |
| 3: Forms | 3 tasks | 2 | 8 hours |
| 4: Chat | 3 tasks | 2 | 7 hours |
| 5: Integration | 3 tasks | 2 | 6 hours |
| 6: Polish | 3 tasks | 2 | 6 hours |
| **Total** | **16 tasks** | **~10 days** | **~37 hours** |

**Notes**:
- Estimates assume Go experience
- Tasks can be parallelized (forms and chat independently)
- Code review happens continuously (not separate phase)

---

## Execution Tips

### Day 1: Setup
```bash
# Task 1.1, 1.2, 1.3
go mod init budget-api
# Create schema, docker-compose, routes
docker-compose up  # Verify everything runs
```

### Day 2: Budget
```bash
# Task 2.1
# Implement /estimate
go test ./api/budget/...
```

### Days 3-4: Forms
```bash
# Task 3.1, 3.2, 3.3
# Database, handlers, tests
go test ./api/forms/...
```

### Days 5-6: Chat
```bash
# Task 4.1, 4.2, 4.3
# Database, handlers, tests
go test ./api/chat_logs/...
```

### Days 7-8: Integration
```bash
# Task 5.1, 5.2, 5.3
# n8n workflow, end-to-end test
go test ./tests/...
```

### Days 9-10: Polish
```bash
# Task 6.1, 6.2, 6.3
# Logging, performance, refactoring
gofmt -s -w .
go vet ./...
```

---

**Ready to start?** Begin with Task 1.1 (Project Initialization)

---

**Previous**: Read `04-implementation-plan.md` for architecture context

**Next**: Start implementing! Follow tasks in order for smooth progression.
