# Go Implementation Specification

## 🔵 Go-Specific Implementation: [Feature Name]

### 1. Architecture

#### Project Structure
```
[feature]/
├── models.go          # Domain models
├── service.go         # Business logic
├── repository.go      # Data access
├── handler.go         # HTTP handlers
├── errors.go          # Error types
├── middleware.go      # HTTP middleware (optional)
└── [feature]_test.go  # Tests

api/
├── routes.go          # Route registration
└── middleware/
    ├── logger.go
    ├── recovery.go
    └── auth.go

tests/
├── integration_test.go
├── testdata/          # Test fixtures
└── helpers.go

main.go               # Application entry point
go.mod                # Dependency management
go.sum                # Dependency lock
```

#### Design Pattern (DDD)
```
Request
  ↓
Middleware (Logging, Auth, Recovery)
  ↓
Handler (HTTP layer, validation)
  ↓
Service (Business logic, orchestration)
  ↓
Repository (Data access)
  ↓
Database/External Service
```

---

## 2. Domain Models

```go
package [feature]

import "time"

// Status represents the status of a [feature]
type Status string

const (
    StatusActive   Status = "ACTIVE"
    StatusInactive Status = "INACTIVE"
)

// [Feature] represents the [feature] domain model
type [Feature] struct {
    ID          string    `db:"id,primarykey"`
    Name        string    `db:"name"`
    Description string    `db:"description"`
    Status      Status    `db:"status"`
    CreatedAt   time.Time `db:"created_at"`
    UpdatedAt   time.Time `db:"updated_at"`
}

// Validate performs domain validation
func (f *[Feature]) Validate() error {
    if f.Name == "" {
        return ErrInvalidName
    }
    if len(f.Name) > 100 {
        return ErrNameTooLong
    }
    return nil
}

// CreateRequest is the request to create a [feature]
type CreateRequest struct {
    Name        string `json:"name" binding:"required,max=100"`
    Description string `json:"description" binding:"max=500"`
}

// UpdateRequest is the request to update a [feature]
type UpdateRequest struct {
    Name        *string `json:"name" binding:"max=100"`
    Description *string `json:"description" binding:"max=500"`
    Status      *Status `json:"status"`
}

// Response is the API response
type Response struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    Status      Status    `json:"status"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// FromDomain converts domain model to response
func (r *Response) FromDomain(f *[Feature]) {
    r.ID = f.ID
    r.Name = f.Name
    r.Description = f.Description
    r.Status = f.Status
    r.CreatedAt = f.CreatedAt
    r.UpdatedAt = f.UpdatedAt
}
```

---

## 3. Errors

```go
package [feature]

import "fmt"

// Error codes
const (
    ErrCodeInvalidInput  = "INVALID_INPUT"
    ErrCodeNotFound      = "NOT_FOUND"
    ErrCodeDuplicate     = "DUPLICATE"
    ErrCodeInternal      = "INTERNAL_ERROR"
)

// Custom errors
var (
    ErrInvalidName   = NewError(ErrCodeInvalidInput, "name is required")
    ErrNameTooLong   = NewError(ErrCodeInvalidInput, "name must be <= 100 chars")
    ErrNotFound      = NewError(ErrCodeNotFound, "[feature] not found")
    ErrDuplicate     = NewError(ErrCodeDuplicate, "[feature] already exists")
)

// Error represents an application error
type Error struct {
    Code    string
    Message string
    Err     error
}

// NewError creates a new error
func NewError(code, message string) *Error {
    return &Error{
        Code:    code,
        Message: message,
    }
}

// Wrap wraps an error with context
func (e *Error) Wrap(err error) *Error {
    return &Error{
        Code:    e.Code,
        Message: e.Message,
        Err:     err,
    }
}

// Error implements error interface
func (e *Error) Error() string {
    if e.Err != nil {
        return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
    }
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// HTTPStatus returns HTTP status code for error
func (e *Error) HTTPStatus() int {
    switch e.Code {
    case ErrCodeInvalidInput:
        return 400
    case ErrCodeNotFound:
        return 404
    case ErrCodeDuplicate:
        return 409
    default:
        return 500
    }
}

// ErrorResponse is the JSON error response
type ErrorResponse struct {
    Error   string `json:"error"`
    Message string `json:"message"`
    Code    string `json:"code"`
}
```

---

## 4. Repository Layer

```go
package [feature]

import (
    "context"
    "database/sql"
    "fmt"
    "github.com/jmoiron/sqlx"
)

// Repository defines data access operations
type Repository interface {
    Create(ctx context.Context, f *[Feature]) error
    Get(ctx context.Context, id string) (*[Feature], error)
    GetByName(ctx context.Context, name string) (*[Feature], error)
    List(ctx context.Context, skip, limit int) ([]*[Feature], error)
    Update(ctx context.Context, id string, updates *UpdateRequest) (*[Feature], error)
    Delete(ctx context.Context, id string) error
}

// SQLRepository implements Repository using SQL database
type SQLRepository struct {
    db *sqlx.DB
}

// NewSQLRepository creates new SQL repository
func NewSQLRepository(db *sqlx.DB) Repository {
    return &SQLRepository{db: db}
}

// Create inserts a new [feature]
func (r *SQLRepository) Create(ctx context.Context, f *[Feature]) error {
    query := `
        INSERT INTO [features] (id, name, description, status, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6)
    `
    _, err := r.db.ExecContext(ctx, query, f.ID, f.Name, f.Description, f.Status, f.CreatedAt, f.UpdatedAt)
    if err != nil {
        return NewError(ErrCodeInternal, "failed to create [feature]").Wrap(err)
    }
    return nil
}

// Get retrieves a [feature] by ID
func (r *SQLRepository) Get(ctx context.Context, id string) (*[Feature], error) {
    var f [Feature]
    query := `SELECT id, name, description, status, created_at, updated_at FROM [features] WHERE id = $1`
    
    err := r.db.GetContext(ctx, &f, query, id)
    if err == sql.ErrNoRows {
        return nil, ErrNotFound
    }
    if err != nil {
        return nil, NewError(ErrCodeInternal, "failed to get [feature]").Wrap(err)
    }
    return &f, nil
}

// GetByName retrieves a [feature] by name
func (r *SQLRepository) GetByName(ctx context.Context, name string) (*[Feature], error) {
    var f [Feature]
    query := `SELECT id, name, description, status, created_at, updated_at FROM [features] WHERE name = $1`
    
    err := r.db.GetContext(ctx, &f, query, name)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, NewError(ErrCodeInternal, "failed to check duplicate").Wrap(err)
    }
    return &f, nil
}

// List retrieves [features] with pagination
func (r *SQLRepository) List(ctx context.Context, skip, limit int) ([]*[Feature], error) {
    var features []*[Feature]
    query := `
        SELECT id, name, description, status, created_at, updated_at 
        FROM [features] 
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `
    
    err := r.db.SelectContext(ctx, &features, query, limit, skip)
    if err != nil {
        return nil, NewError(ErrCodeInternal, "failed to list [features]").Wrap(err)
    }
    return features, nil
}

// Update updates a [feature]
func (r *SQLRepository) Update(ctx context.Context, id string, updates *UpdateRequest) (*[Feature], error) {
    f, err := r.Get(ctx, id)
    if err != nil {
        return nil, err
    }
    
    // Apply updates
    if updates.Name != nil {
        f.Name = *updates.Name
    }
    if updates.Description != nil {
        f.Description = *updates.Description
    }
    if updates.Status != nil {
        f.Status = *updates.Status
    }
    f.UpdatedAt = time.Now()
    
    // Persist
    query := `UPDATE [features] SET name=$1, description=$2, status=$3, updated_at=$4 WHERE id=$5`
    _, err = r.db.ExecContext(ctx, query, f.Name, f.Description, f.Status, f.UpdatedAt, id)
    if err != nil {
        return nil, NewError(ErrCodeInternal, "failed to update [feature]").Wrap(err)
    }
    
    return f, nil
}

// Delete removes a [feature]
func (r *SQLRepository) Delete(ctx context.Context, id string) error {
    query := `DELETE FROM [features] WHERE id = $1`
    result, err := r.db.ExecContext(ctx, query, id)
    if err != nil {
        return NewError(ErrCodeInternal, "failed to delete [feature]").Wrap(err)
    }
    
    rows, err := result.RowsAffected()
    if err != nil {
        return NewError(ErrCodeInternal, "failed to get rows affected").Wrap(err)
    }
    
    if rows == 0 {
        return ErrNotFound
    }
    
    return nil
}
```

---

## 5. Service Layer

```go
package [feature]

import (
    "context"
    "github.com/google/uuid"
    "time"
)

// Service defines business logic operations
type Service interface {
    Create(ctx context.Context, req *CreateRequest) (*Response, error)
    Get(ctx context.Context, id string) (*Response, error)
    List(ctx context.Context, skip, limit int) ([]*Response, error)
    Update(ctx context.Context, id string, req *UpdateRequest) (*Response, error)
    Delete(ctx context.Context, id string) error
}

// service implements Service
type service struct {
    repo Repository
}

// NewService creates new service
func NewService(repo Repository) Service {
    return &service{repo: repo}
}

// Create creates a new [feature]
func (s *service) Create(ctx context.Context, req *CreateRequest) (*Response, error) {
    // Check for duplicate
    existing, err := s.repo.GetByName(ctx, req.Name)
    if err != nil {
        return nil, err
    }
    if existing != nil {
        return nil, ErrDuplicate
    }
    
    // Create domain object
    f := &[Feature]{
        ID:          uuid.New().String(),
        Name:        req.Name,
        Description: req.Description,
        Status:      StatusActive,
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    }
    
    // Validate
    if err := f.Validate(); err != nil {
        return nil, err
    }
    
    // Persist
    if err := s.repo.Create(ctx, f); err != nil {
        return nil, err
    }
    
    // Convert to response
    resp := &Response{}
    resp.FromDomain(f)
    return resp, nil
}

// Get retrieves a [feature]
func (s *service) Get(ctx context.Context, id string) (*Response, error) {
    f, err := s.repo.Get(ctx, id)
    if err != nil {
        return nil, err
    }
    
    resp := &Response{}
    resp.FromDomain(f)
    return resp, nil
}

// List retrieves [features]
func (s *service) List(ctx context.Context, skip, limit int) ([]*Response, error) {
    features, err := s.repo.List(ctx, skip, limit)
    if err != nil {
        return nil, err
    }
    
    responses := make([]*Response, len(features))
    for i, f := range features {
        resp := &Response{}
        resp.FromDomain(f)
        responses[i] = resp
    }
    return responses, nil
}

// Update updates a [feature]
func (s *service) Update(ctx context.Context, id string, req *UpdateRequest) (*Response, error) {
    f, err := s.repo.Update(ctx, id, req)
    if err != nil {
        return nil, err
    }
    
    resp := &Response{}
    resp.FromDomain(f)
    return resp, nil
}

// Delete deletes a [feature]
func (s *service) Delete(ctx context.Context, id string) error {
    return s.repo.Delete(ctx, id)
}
```

---

## 6. HTTP Handlers

```go
package [feature]

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

// Handler handles HTTP requests
type Handler struct {
    svc Service
}

// NewHandler creates new handler
func NewHandler(svc Service) *Handler {
    return &Handler{svc: svc}
}

// Create handles POST /[features]
func (h *Handler) Create(c *gin.Context) {
    var req CreateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "VALIDATION_ERROR",
            Message: err.Error(),
            Code:    "400",
        })
        return
    }
    
    resp, err := h.svc.Create(c.Request.Context(), &req)
    if err != nil {
        if appErr, ok := err.(*Error); ok {
            c.JSON(appErr.HTTPStatus(), ErrorResponse{
                Error:   appErr.Code,
                Message: appErr.Message,
            })
        } else {
            c.JSON(http.StatusInternalServerError, ErrorResponse{
                Error:   "INTERNAL_ERROR",
                Message: "An error occurred",
            })
        }
        return
    }
    
    c.JSON(http.StatusCreated, resp)
}

// Get handles GET /[features]/:id
func (h *Handler) Get(c *gin.Context) {
    id := c.Param("id")
    
    resp, err := h.svc.Get(c.Request.Context(), id)
    if err != nil {
        if appErr, ok := err.(*Error); ok {
            c.JSON(appErr.HTTPStatus(), ErrorResponse{
                Error:   appErr.Code,
                Message: appErr.Message,
            })
        } else {
            c.JSON(http.StatusInternalServerError, ErrorResponse{
                Error: "INTERNAL_ERROR",
            })
        }
        return
    }
    
    c.JSON(http.StatusOK, resp)
}

// List handles GET /[features]
func (h *Handler) List(c *gin.Context) {
    skip := 0
    limit := 10
    
    c.BindQuery(&struct {
        Skip  *int `json:"skip"`
        Limit *int `json:"limit"`
    }{
        Skip:  &skip,
        Limit: &limit,
    })
    
    if limit > 100 {
        limit = 100
    }
    
    resp, err := h.svc.List(c.Request.Context(), skip, limit)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse{
            Error: "INTERNAL_ERROR",
        })
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "data": resp,
        "pagination": gin.H{
            "skip":  skip,
            "limit": limit,
        },
    })
}

// Update handles PUT /[features]/:id
func (h *Handler) Update(c *gin.Context) {
    id := c.Param("id")
    var req UpdateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "VALIDATION_ERROR",
            Message: err.Error(),
        })
        return
    }
    
    resp, err := h.svc.Update(c.Request.Context(), id, &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse{
            Error: "INTERNAL_ERROR",
        })
        return
    }
    
    c.JSON(http.StatusOK, resp)
}

// Delete handles DELETE /[features]/:id
func (h *Handler) Delete(c *gin.Context) {
    id := c.Param("id")
    
    if err := h.svc.Delete(c.Request.Context(), id); err != nil {
        if appErr, ok := err.(*Error); ok {
            c.JSON(appErr.HTTPStatus(), ErrorResponse{
                Error:   appErr.Code,
                Message: appErr.Message,
            })
        } else {
            c.JSON(http.StatusInternalServerError, ErrorResponse{
                Error: "INTERNAL_ERROR",
            })
        }
        return
    }
    
    c.Status(http.StatusNoContent)
}
```

---

## 7. Route Registration

```go
package api

import (
    "[module]/[feature]"
    "github.com/gin-gonic/gin"
    "github.com/jmoiron/sqlx"
)

// RegisterRoutes registers all routes
func RegisterRoutes(engine *gin.Engine, db *sqlx.DB) {
    // [Feature] routes
    repo := [feature].NewSQLRepository(db)
    svc := [feature].NewService(repo)
    handler := [feature].NewHandler(svc)
    
    group := engine.Group("/api/v1")
    {
        group.POST("/[features]", handler.Create)
        group.GET("/[features]/:id", handler.Get)
        group.GET("/[features]", handler.List)
        group.PUT("/[features]/:id", handler.Update)
        group.DELETE("/[features]/:id", handler.Delete)
    }
}
```

---

## 8. Testing

```go
package [feature]

import (
    "context"
    "testing"
    "time"
    "github.com/stretchr/testify/assert"
)

// MockRepository for testing
type MockRepository struct {
    CreateFunc   func(ctx context.Context, f *[Feature]) error
    GetFunc      func(ctx context.Context, id string) (*[Feature], error)
    GetByNameFunc func(ctx context.Context, name string) (*[Feature], error)
    ListFunc     func(ctx context.Context, skip, limit int) ([]*[Feature], error)
    UpdateFunc   func(ctx context.Context, id string, updates *UpdateRequest) (*[Feature], error)
    DeleteFunc   func(ctx context.Context, id string) error
}

// TestCreateSuccess tests successful creation
func TestCreateSuccess(t *testing.T) {
    mock := &MockRepository{
        GetByNameFunc: func(ctx context.Context, name string) (*[Feature], error) {
            return nil, nil
        },
        CreateFunc: func(ctx context.Context, f *[Feature]) error {
            return nil
        },
    }
    
    svc := NewService(mock)
    req := &CreateRequest{Name: "Test"}
    
    resp, err := svc.Create(context.Background(), req)
    
    assert.NoError(t, err)
    assert.NotNil(t, resp)
    assert.Equal(t, "Test", resp.Name)
}

// TestCreateDuplicate tests duplicate creation
func TestCreateDuplicate(t *testing.T) {
    mock := &MockRepository{
        GetByNameFunc: func(ctx context.Context, name string) (*[Feature], error) {
            return &[Feature]{Name: name}, nil
        },
    }
    
    svc := NewService(mock)
    req := &CreateRequest{Name: "Test"}
    
    _, err := svc.Create(context.Background(), req)
    
    assert.Error(t, err)
    assert.Equal(t, ErrDuplicate, err)
}
```

---

## 9. Dependencies (go.mod)

```
module github.com/example/[project]

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/jmoiron/sqlx v1.3.5
    github.com/lib/pq v1.10.9
    github.com/google/uuid v1.5.0
    github.com/stretchr/testify v1.8.4
)
```

---

## 10. Key Go Principles

### Used
- ✅ Explicit error handling (if err != nil)
- ✅ Interface-based design
- ✅ Goroutines for concurrency
- ✅ Context for cancellation/timeout
- ✅ Dependency injection
- ✅ Clean separation of concerns
- ✅ Comprehensive testing
- ✅ Type safety

### Go-Specific Benefits
- Static typing, compiled efficiency
- Fast execution and small binaries
- Native concurrency primitives
- Simple, readable syntax
- Strong standard library

---

**Version**: 1.0
**Framework**: Gin + sqlx
**Go Version**: 1.21+
