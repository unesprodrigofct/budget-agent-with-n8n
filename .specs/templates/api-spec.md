# API Specification Template

## 🔌 API Contract: [Feature Name]

### Overview

**Base URL**: `http://[hostname]/api/v1`

**Authentication**: [Bearer Token / API Key / JWT / None]

**Content-Type**: `application/json`

---

## Endpoints

### 1. Create Resource

```http
POST /[resource]
Content-Type: application/json
Authorization: Bearer {token}

{
  "field1": "value1",
  "field2": "value2"
}
```

**Response: 201 Created**
```json
{
  "id": "uuid-v4",
  "field1": "value1",
  "field2": "value2",
  "created_at": "2024-01-10T10:00:00Z",
  "updated_at": "2024-01-10T10:00:00Z"
}
```

**Response: 400 Bad Request**
```json
{
  "error": "VALIDATION_ERROR",
  "message": "Invalid request",
  "details": {
    "field1": "This field is required"
  }
}
```

---

### 2. Get Resource

```http
GET /[resource]/{id}
Authorization: Bearer {token}
```

**Response: 200 OK**
```json
{
  "id": "uuid-v4",
  "field1": "value1",
  "field2": "value2",
  "created_at": "2024-01-10T10:00:00Z",
  "updated_at": "2024-01-10T10:00:00Z"
}
```

**Response: 404 Not Found**
```json
{
  "error": "NOT_FOUND",
  "message": "Resource not found"
}
```

---

### 3. List Resources

```http
GET /[resource]?page=1&limit=10&sort=created_at&order=desc
Authorization: Bearer {token}
```

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| page | int | 1 | Page number |
| limit | int | 10 | Items per page |
| sort | string | created_at | Sort field |
| order | string | desc | asc or desc |
| filter | string | - | Filter expression |

**Response: 200 OK**
```json
{
  "data": [
    {
      "id": "uuid-v4",
      "field1": "value1",
      "created_at": "2024-01-10T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 100,
    "pages": 10
  }
}
```

---

### 4. Update Resource

```http
PUT /[resource]/{id}
Content-Type: application/json
Authorization: Bearer {token}

{
  "field1": "new_value1",
  "field2": "new_value2"
}
```

**Response: 200 OK**
```json
{
  "id": "uuid-v4",
  "field1": "new_value1",
  "field2": "new_value2",
  "updated_at": "2024-01-10T11:00:00Z"
}
```

---

### 5. Delete Resource

```http
DELETE /[resource]/{id}
Authorization: Bearer {token}
```

**Response: 204 No Content**

**Response: 404 Not Found**
```json
{
  "error": "NOT_FOUND",
  "message": "Resource not found"
}
```

---

## Data Types

| Type | Format | Example |
|------|--------|---------|
| string | UTF-8 | "hello" |
| integer | 64-bit | 12345 |
| float | IEEE 754 | 12.34 |
| boolean | true/false | true |
| uuid | RFC 4122 | "550e8400-e29b-41d4-a716-446655440000" |
| timestamp | RFC 3339 | "2024-01-10T10:00:00Z" |
| enum | predefined | "ACTIVE" \| "INACTIVE" |

---

## Authentication

### JWT Token
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### Token Validation
- Token must be in `Authorization` header
- Format: `Bearer {token}`
- Token expiration: [X hours]
- Refresh token: [Yes/No]

---

## Error Responses

### Standard Error Format
```json
{
  "error": "ERROR_CODE",
  "message": "Human-readable message",
  "status": 400,
  "timestamp": "2024-01-10T10:00:00Z",
  "trace_id": "uuid-v4",
  "details": {}
}
```

### Common Error Codes

| Code | Status | Meaning |
|------|--------|---------|
| VALIDATION_ERROR | 400 | Invalid input |
| UNAUTHORIZED | 401 | Authentication failed |
| FORBIDDEN | 403 | Authorization failed |
| NOT_FOUND | 404 | Resource not found |
| CONFLICT | 409 | Resource already exists |
| INTERNAL_ERROR | 500 | Server error |

---

## Rate Limiting

**Headers:**
```
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1704882000
```

**Exceeded:**
```
HTTP/1.1 429 Too Many Requests
Retry-After: 60
```

---

## Pagination

All list endpoints support pagination:

```
GET /resource?page=2&limit=20
```

Response includes:
```json
{
  "data": [...],
  "pagination": {
    "page": 2,
    "limit": 20,
    "total": 150,
    "pages": 8,
    "has_next": true,
    "has_prev": true
  }
}
```

---

## Filtering

### Filter Syntax
```
?filter=field:operator:value
```

### Operators
- `eq`: equals
- `neq`: not equals
- `gt`: greater than
- `gte`: greater than or equal
- `lt`: less than
- `lte`: less than or equal
- `in`: in array
- `contains`: substring
- `startswith`: starts with
- `endswith`: ends with

### Examples
```
?filter=status:eq:ACTIVE
?filter=created_at:gte:2024-01-01
?filter=name:contains:john
?filter=tags:in:[tag1,tag2]
```

---

## Sorting

```
?sort=created_at&order=desc
?sort=name&order=asc
```

---

## Versioning

- Current API Version: v1
- Backwards Compatibility: [Yes/No]
- Deprecation Policy: [Details]

---

## Webhooks (Optional)

### Webhook Events
- `resource.created`
- `resource.updated`
- `resource.deleted`

### Webhook Payload
```json
{
  "event": "resource.created",
  "timestamp": "2024-01-10T10:00:00Z",
  "data": {
    "id": "uuid-v4",
    "resource": "..."
  }
}
```

---

## Testing

### Test Cases
- [ ] Valid request
- [ ] Missing required field
- [ ] Invalid field value
- [ ] Unauthorized access
- [ ] Resource not found
- [ ] Duplicate resource
- [ ] Pagination
- [ ] Filtering
- [ ] Sorting
- [ ] Rate limiting

### cURL Examples

**Create:**
```bash
curl -X POST http://localhost:5000/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer token" \
  -d '{"name":"John","email":"john@example.com"}'
```

**Read:**
```bash
curl -X GET http://localhost:5000/api/v1/users/123 \
  -H "Authorization: Bearer token"
```

**List:**
```bash
curl -X GET "http://localhost:5000/api/v1/users?page=1&limit=10" \
  -H "Authorization: Bearer token"
```

**Update:**
```bash
curl -X PUT http://localhost:5000/api/v1/users/123 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer token" \
  -d '{"name":"Jane"}'
```

**Delete:**
```bash
curl -X DELETE http://localhost:5000/api/v1/users/123 \
  -H "Authorization: Bearer token"
```

---

**Version**: 1.0
**Last Updated**: YYYY-MM-DD
