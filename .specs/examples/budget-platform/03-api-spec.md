# Phase 3: API Specification – Budget Estimation Platform

## Overview

This document defines the exact API contracts (endpoints, request/response formats, error handling) for the three services.

**Based on**: Feature specification requirements

**Purpose**: Any client (web, mobile, n8n, etc.) can integrate based on these contracts.

---

## API 1: Budget Estimation Service

### Service Purpose
Calculate estimated project budgets based on predefined business rules.

### Base URL
```
http://localhost:8001
```

### Authentication
None required (local development)

---

## Endpoint: POST /estimate

### Purpose
Calculate budget for a given project configuration.

### Request

**Method**: POST

**Content-Type**: application/json

**URL**: `POST http://localhost:8001/estimate`

### Request Body

```json
{
  "project_type": "web_app",
  "project_scope": "medium",
  "team_size": 3,
  "urgency": "normal",
  "has_integrations": true
}
```

### Request Fields

| Field | Type | Required | Description | Example |
|-------|------|----------|-------------|---------|
| `project_type` | string | Yes | Type of project | web_app, mobile_app, data_project |
| `project_scope` | string | Yes | Scope of project | small, medium, large |
| `team_size` | integer | Yes | Number of team members | 1-100 |
| `urgency` | string | Yes | Time pressure | low, normal, high |
| `has_integrations` | boolean | Yes | Third-party integrations required | true, false |

### Request Validation

```
✓ project_type: must be one of [web_app, mobile_app, data_project]
✓ project_scope: must be one of [small, medium, large]
✓ team_size: must be integer between 1-100
✓ urgency: must be one of [low, normal, high]
✓ has_integrations: must be boolean
✓ All fields required
```

### Response (Success)

**Status Code**: 200 OK

**Content-Type**: application/json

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

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `estimated_budget` | number | Total estimated cost |
| `currency` | string | Currency code (always USD) |
| `breakdown` | object | Itemized cost components |
| `breakdown.base` | number | Base cost for project type |
| `breakdown.scope_adjustment` | number | Cost adjustment for scope |
| `breakdown.urgency_adjustment` | number | Cost adjustment for urgency |
| `breakdown.integration_adjustment` | number | Cost for integrations |

### Business Logic (Calculation)

```
Base Prices by Project Type:
  - web_app: $12,000
  - mobile_app: $15,000
  - data_project: $10,000

Scope Multipliers:
  - small: 0.8x
  - medium: 1.0x
  - large: 1.5x

Urgency Additions:
  - low: -10% of (base × scope_multiplier)
  - normal: 0%
  - high: +30% of (base × scope_multiplier)

Integration Cost:
  - has_integrations: true → +$1,000
  - has_integrations: false → $0

Formula:
  budget_before_urgency = base × scope_multiplier + (has_integrations ? 1000 : 0)
  estimated_budget = budget_before_urgency + (urgency_adjustment % of budget_before_urgency)

breakdown fields:
  base = base price for project_type
  scope_adjustment = (base × scope_multiplier) - base
  urgency_adjustment = urgency % of (base × scope_multiplier + integration cost)
  integration_adjustment = has_integrations ? 1000 : 0
```

### Response (Error)

**Status Code**: 400 Bad Request

```json
{
  "error": "VALIDATION_ERROR",
  "message": "Invalid project_type: must be one of [web_app, mobile_app, data_project]",
  "code": "INVALID_PROJECT_TYPE"
}
```

### Error Codes

| Status | Code | Message | Cause |
|--------|------|---------|-------|
| 400 | VALIDATION_ERROR | Invalid project_type | Unknown project type |
| 400 | VALIDATION_ERROR | Invalid project_scope | Unknown scope |
| 400 | VALIDATION_ERROR | team_size must be 1-100 | Out of range |
| 400 | VALIDATION_ERROR | Invalid urgency | Unknown urgency |
| 400 | MISSING_FIELD | Missing required field: {field} | Field not provided |
| 500 | INTERNAL_ERROR | Calculation failed | Server error |

### cURL Example

```bash
curl -X POST http://localhost:8001/estimate \
  -H "Content-Type: application/json" \
  -d '{
    "project_type": "web_app",
    "project_scope": "medium",
    "team_size": 3,
    "urgency": "normal",
    "has_integrations": true
  }'
```

### Response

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

---

## API 2: Forms Service

### Service Purpose
Store and retrieve form submissions for audit and analysis.

### Base URL
```
http://localhost:8002
```

---

## Endpoint: POST /forms/submissions

### Purpose
Store a completed form submission.

### Request

**Method**: POST

**URL**: `POST http://localhost:8002/forms/submissions`

### Request Body

```json
{
  "form_id": "budget_form_v1",
  "answers": {
    "project_type": "web_app",
    "project_scope": "medium",
    "team_size": 3,
    "urgency": "normal",
    "has_integrations": true
  }
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `form_id` | string | Yes | Identifier for form template |
| `answers` | object | Yes | Form question-answer pairs |

### Validation

```
✓ form_id: required, max 100 chars
✓ answers: required, object with at least 1 key
✓ No sensitive data (passwords, etc.)
```

### Response (Success)

**Status Code**: 201 Created

```json
{
  "submission_id": "550e8400-e29b-41d4-a716-446655440000",
  "form_id": "budget_form_v1",
  "created_at": "2026-01-10T18:30:00Z"
}
```

### Response (Error)

**Status Code**: 400 Bad Request

```json
{
  "error": "VALIDATION_ERROR",
  "message": "Missing required field: form_id",
  "code": "MISSING_FIELD"
}
```

### cURL Example

```bash
curl -X POST http://localhost:8002/forms/submissions \
  -H "Content-Type: application/json" \
  -d '{
    "form_id": "budget_form_v1",
    "answers": {
      "project_type": "web_app",
      "project_scope": "medium",
      "team_size": 3,
      "urgency": "normal",
      "has_integrations": true
    }
  }'
```

---

## Endpoint: GET /forms/submissions/{id}

### Purpose
Retrieve a previously stored form submission.

### Request

**Method**: GET

**URL**: `GET http://localhost:8002/forms/submissions/550e8400-e29b-41d4-a716-446655440000`

### Response (Success)

**Status Code**: 200 OK

```json
{
  "submission_id": "550e8400-e29b-41d4-a716-446655440000",
  "form_id": "budget_form_v1",
  "answers": {
    "project_type": "web_app",
    "project_scope": "medium",
    "team_size": 3,
    "urgency": "normal",
    "has_integrations": true
  },
  "created_at": "2026-01-10T18:30:00Z"
}
```

### Response (Not Found)

**Status Code**: 404 Not Found

```json
{
  "error": "NOT_FOUND",
  "message": "Form submission not found",
  "code": "SUBMISSION_NOT_FOUND"
}
```

### cURL Example

```bash
curl http://localhost:8002/forms/submissions/550e8400-e29b-41d4-a716-446655440000
```

---

## Endpoint: GET /forms/submissions

### Purpose
List all form submissions with pagination.

### Request

**Method**: GET

**URL**: `GET http://localhost:8002/forms/submissions?skip=0&limit=10`

### Query Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `skip` | integer | 0 | Number of results to skip |
| `limit` | integer | 10 | Number of results to return (max 100) |

### Response (Success)

**Status Code**: 200 OK

```json
{
  "data": [
    {
      "submission_id": "550e8400-e29b-41d4-a716-446655440000",
      "form_id": "budget_form_v1",
      "created_at": "2026-01-10T18:30:00Z"
    },
    {
      "submission_id": "550e8400-e29b-41d4-a716-446655440001",
      "form_id": "budget_form_v1",
      "created_at": "2026-01-10T18:35:00Z"
    }
  ],
  "pagination": {
    "skip": 0,
    "limit": 10,
    "total": 42
  }
}
```

### cURL Example

```bash
curl "http://localhost:8002/forms/submissions?skip=0&limit=10"
```

---

## API 3: Chat Logs Service

### Service Purpose
Store chat interactions for training and compliance.

### Base URL
```
http://localhost:8003
```

---

## Endpoint: POST /chat/logs

### Purpose
Store a chat message.

### Request

**Method**: POST

**URL**: `POST http://localhost:8003/chat/logs`

### Request Body

```json
{
  "session_id": "550e8400-e29b-41d4-a716-446655440000",
  "actor": "user",
  "message": "I need a budget for a medium web app with 3 people, normal urgency, with integrations"
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `session_id` | string | Yes | Groups related messages |
| `actor` | string | Yes | Who sent message (user, system) |
| `message` | string | Yes | Message content (1-5000 chars) |

### Validation

```
✓ session_id: required, UUID format
✓ actor: required, must be 'user' or 'system'
✓ message: required, 1-5000 characters
✓ timestamp auto-generated server-side
```

### Response (Success)

**Status Code**: 201 Created

```json
{
  "log_id": "550e8400-e29b-41d4-a716-446655440010",
  "session_id": "550e8400-e29b-41d4-a716-446655440000",
  "created_at": "2026-01-10T18:31:00Z"
}
```

### Response (Error)

**Status Code**: 400 Bad Request

```json
{
  "error": "VALIDATION_ERROR",
  "message": "Invalid actor: must be 'user' or 'system'",
  "code": "INVALID_ACTOR"
}
```

### cURL Example

```bash
curl -X POST http://localhost:8003/chat/logs \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "550e8400-e29b-41d4-a716-446655440000",
    "actor": "user",
    "message": "I need a budget for a medium web app"
  }'
```

---

## Endpoint: GET /chat/logs/{session_id}

### Purpose
Retrieve all messages in a session.

### Request

**Method**: GET

**URL**: `GET http://localhost:8003/chat/logs/550e8400-e29b-41d4-a716-446655440000`

### Response (Success)

**Status Code**: 200 OK

```json
{
  "session_id": "550e8400-e29b-41d4-a716-446655440000",
  "messages": [
    {
      "log_id": "550e8400-e29b-41d4-a716-446655440010",
      "actor": "user",
      "message": "I need a budget for a medium web app",
      "created_at": "2026-01-10T18:31:00Z"
    },
    {
      "log_id": "550e8400-e29b-41d4-a716-446655440011",
      "actor": "system",
      "message": "Budget estimated at $18,500",
      "created_at": "2026-01-10T18:31:01Z"
    }
  ]
}
```

### cURL Example

```bash
curl http://localhost:8003/chat/logs/550e8400-e29b-41d4-a716-446655440000
```

---

## Health Check Endpoints

### GET /health

All services should support a health check endpoint.

**Response**: 200 OK

```json
{
  "status": "healthy",
  "service": "budget-api",
  "timestamp": "2026-01-10T18:31:00Z"
}
```

---

## Error Response Format

All error responses follow this format:

```json
{
  "error": "ERROR_CODE",
  "message": "Human-readable error message",
  "code": "SPECIFIC_ERROR_CODE"
}
```

### Common HTTP Status Codes

| Status | Meaning |
|--------|---------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request (validation error) |
| 404 | Not Found |
| 500 | Internal Server Error |

---

## Rate Limiting

Not implemented in local development, but production should include:
- 100 requests per minute per IP
- Return 429 Too Many Requests if exceeded

---

## Timeout

All endpoints should timeout after 30 seconds.

---

**Next**: Read `04-implementation-plan.md` to see how we'll build these APIs
