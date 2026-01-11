# Phase 2: Feature Specification – Budget Estimation Platform

## Overview

A system that calculates project budgets based on business rules, stores form submissions for audit, and logs chat interactions for analysis.

**Key**: This document describes **WHAT** we're building and **WHY**, with **NO mention** of technology stack.

---

## Business Requirements

### Functional Requirements

#### FR1: Budget Estimation
The system must calculate estimated project budgets based on:
- Project type (web app, mobile app, data project, etc.)
- Project scope (small, medium, large)
- Team size
- Urgency (low, normal, high)
- External integrations needed

**Business Logic**:
- Base price depends on project type
- Scope adjusts base price (small = -20%, medium = 0%, large = +50%)
- Urgency adds percentage (low = -10%, normal = 0%, high = +30%)
- Each integration adds a fixed cost
- Total = base × scope_multiplier + urgency_adjustment + (integrations × integration_cost)

#### FR2: Form Submission Storage
The system must store all form submissions for:
- Audit trail (compliance, traceability)
- Analysis (trends, patterns)
- Replication (same inputs → same output)

Each submission includes:
- Form ID (which form was filled)
- User answers to form questions
- Timestamp (when submitted)
- Calculated result (budget)

#### FR3: Chat Log Storage
The system must store chat interactions:
- Session ID (grouping related messages)
- Speaker (user or system)
- Message text
- Timestamp

Used for:
- Training data for future AI models
- Compliance (conversation history)
- Debugging (understanding user intent)

#### FR4: Orchestration
A workflow orchestrates:
1. User submits form or sends chat message
2. Form data → Budget Estimation (if applicable)
3. Store answers in Forms API
4. Store result in Chat Logs (if chat-based)
5. Return budget to user

The workflow is repeatable, auditable, visible.

---

### Non-Functional Requirements

| Requirement | Details |
|-------------|---------|
| **Performance** | API responses < 100ms (excluding network) |
| **Availability** | 99.5% uptime in production |
| **Scalability** | Handle 1000 concurrent users |
| **Auditability** | All submissions recorded with timestamp, no deletion |
| **Security** | Input validation, SQL injection prevention, CORS |
| **Reliability** | Graceful error handling, no data loss |
| **Portability** | Runs locally and in cloud identically |
| **Maintainability** | Clear code, comprehensive tests, documented |

---

## System Overview

The system consists of **three independent services** coordinated by a workflow engine.

### Architecture (Conceptual)

```
┌─────────────────────────────────────────────────────┐
│              n8n (Orchestration Layer)              │
│  ┌──────────────────────────────────────────────┐   │
│  │ Workflow: Form Submission → Budget → Storage │   │
│  └──────────────────────────────────────────────┘   │
└──┬───────────────────────────────────────────────┬──┘
   │                                               │
   ├─────────────────┬──────────────────┬─────────┤
   ↓                 ↓                  ↓         ↓
┌──────────┐   ┌──────────┐      ┌──────────┐  ┌────┐
│  Budget  │   │  Forms   │      │ Chat Logs│  │ DB │
│   API    │   │   API    │      │   API    │  └────┘
│          │   │          │      │          │
│Calculates│   │ Stores   │      │  Stores  │
│Budgets   │   │Submissions│     │ Messages │
└──────────┘   └──────────┘      └──────────┘
```

### Three APIs

#### API 1: Budget Estimation Service
**Responsibility**: Calculate project budgets

**Single Operation**: POST /estimate

**Business Logic**:
- Accepts project parameters
- Applies business rules
- Returns itemized budget breakdown
- Always same output for same input (deterministic)

#### API 2: Forms Service
**Responsibility**: Persist form submissions

**Operations**:
- POST /forms/submissions → Store completed form
- GET /forms/submissions/{id} → Retrieve stored form
- GET /forms/submissions → List all (with pagination)

**Business Logic**:
- Accept form answers
- Validate required fields
- Store with timestamp
- Provide retrieval by ID

#### API 3: Chat Logs Service
**Responsibility**: Store chat interactions

**Operation**: POST /chat/logs

**Business Logic**:
- Accept message with session context
- Validate required fields
- Store with timestamp
- Group by session for analytics

---

## Data Model (Conceptual)

### Budget Estimation Calculation

```
Input:
  - project_type: string (web_app, mobile_app, data_project)
  - project_scope: string (small, medium, large)
  - team_size: integer (1-100)
  - urgency: string (low, normal, high)
  - has_integrations: boolean

Output:
  - estimated_budget: number (total in USD)
  - currency: string (USD)
  - breakdown:
      - base: number
      - scope_adjustment: number
      - urgency_adjustment: number
      - integration_adjustment: number
```

### Form Submission

```
Input:
  - form_id: string (identifier for form template)
  - answers: object (key-value pairs of answers)

Stored Data:
  - submission_id: uuid
  - form_id: string
  - answers: object
  - created_at: timestamp
  - estimated_budget: number (from Budget API call)
```

### Chat Message

```
Input:
  - session_id: uuid (groups related messages)
  - actor: string (user, system)
  - message: string (message text)
  - timestamp: timestamp

Stored Data:
  - log_id: uuid
  - session_id: uuid
  - actor: string
  - message: string
  - created_at: timestamp
```

---

## Use Cases

### Use Case 1: User Gets Budget Estimate

**Actor**: User (via form or chat)

**Flow**:
1. User enters project details (type, scope, team, urgency, integrations)
2. System calls Budget Estimation API
3. Budget API calculates based on business rules
4. System stores submission in Forms API
5. System returns budget to user

**Acceptance Criteria**:
- ✅ Budget is calculated correctly
- ✅ Submission is stored
- ✅ User sees itemized breakdown
- ✅ Response time < 100ms

### Use Case 2: User Asks Budget Question in Chat

**Actor**: User (via chatbot)

**Flow**:
1. User sends message: "What's the budget for a large web app?"
2. System stores message in Chat Logs API
3. System calls Budget Estimation API with parsed parameters
4. System responds with budget
5. System stores response in Chat Logs API

**Acceptance Criteria**:
- ✅ Chat messages are stored
- ✅ Budget is calculated
- ✅ Complete conversation is recoverable
- ✅ Session groups related messages

### Use Case 3: Audit Review

**Actor**: Compliance officer

**Flow**:
1. Officer queries all form submissions for a date range
2. Officer reviews itemized breakdowns
3. Officer verifies business rules were applied correctly
4. Officer exports for audit trail

**Acceptance Criteria**:
- ✅ All submissions retrievable with filters
- ✅ Budget calculations are reproducible
- ✅ Timestamps are accurate
- ✅ No data modification possible

---

## Edge Cases & Error Scenarios

### Invalid Input
- What if `project_type` is unknown?
  - **Action**: Return error with list of valid types
- What if `team_size` is 0 or negative?
  - **Action**: Return error, require positive number
- What if `urgency` has a typo?
  - **Action**: Return error with suggestions

### Missing Data
- What if form answers are incomplete?
  - **Action**: Return error, specify required fields
- What if chat message is empty?
  - **Action**: Accept (may be typing indicator), log anyway

### Edge Case: Very Large Values
- What if `team_size` is 10,000?
  - **Action**: Accept, calculate correctly (may be outsourced team)
- What if budget exceeds financial limits?
  - **Action**: Calculate correctly, add warning if > $1M

### Concurrent Requests
- What if same user submits 100 budget requests simultaneously?
  - **Action**: Process all, store all, return all

### Out-of-Service
- What if Budget API is temporarily down?
  - **Action**: Return error, don't store incomplete submission
- What if database is full?
  - **Action**: Return error, prevent data corruption

---

## Success Metrics

### Functional Metrics
- ✅ 100% of budgets match expected calculation
- ✅ 100% of submissions stored successfully
- ✅ All edge cases handled gracefully

### Performance Metrics
- ✅ Budget calculation < 50ms
- ✅ Form storage < 30ms
- ✅ Chat log storage < 20ms
- ✅ End-to-end orchestration < 150ms

### Quality Metrics
- ✅ Test coverage > 80%
- ✅ No critical bugs in production
- ✅ Audit trail is complete
- ✅ Documentation is current

### User Metrics
- ✅ Calculations match user expectations
- ✅ No data loss
- ✅ Consistent behavior

---

## Constraints & Assumptions

### Constraints
- Must run on local developer machine
- Must have clear separation of services
- n8n orchestrates, not computes
- No external APIs except n8n

### Assumptions
- Users understand budget categories
- Business rules don't change frequently (versioned if they do)
- SQLite is sufficient for development
- Up to 10,000 submissions per month

---

## Acceptance Criteria

### Before Deployment
- [ ] All 3 APIs implemented and tested
- [ ] Budget calculations verified correct
- [ ] Forms storage working
- [ ] Chat logging working
- [ ] n8n workflow defined and tested
- [ ] Documentation complete
- [ ] Edge cases handled
- [ ] Performance acceptable
- [ ] No sensitive data in logs

### Ongoing
- [ ] All requests monitored
- [ ] Errors tracked
- [ ] Audit trail maintained
- [ ] Code review process followed

---

## Open Questions for Clarification

- [ ] Are there other project types beyond web_app, mobile_app, data_project?
- [ ] Do business rules change, or are they stable?
- [ ] Are there maximum/minimum budget values?
- [ ] Should budget results be cached?
- [ ] Is real-time analytics needed, or historical?
- [ ] Should users be able to export their submissions?

---

**Next**: Read `03-api-spec.md` to see how these requirements become API contracts
