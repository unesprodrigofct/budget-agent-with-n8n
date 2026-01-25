# Code Review Roadmap - Budget Agent API

## Overview
Code review findings based on Go best practices (Code Review Agent Rules). Issues organized by severity and priority for incremental fixes.

---

## CRITICAL ISSUES (Must Fix)

### 1. Structured Logging Inconsistency
**Location:** `apis/api/budget/repository.go:37`
**Issue:** Using `log.Printf` instead of structured logging
**Current:**
```go
log.Printf("Error saving budget estimation: %v", err)
```
**Fix:**
```go
shared.Logger.Error("failed to save budget estimation", slog.String("error", err.Error()))
```
**Impact:** Breaks logging consistency across codebase
**Status:** Not Fixed

---

### 2. Fragile Error Type Assertion
**Location:** `apis/api/budget/handler.go:38-46` (and similar in SaveEstimation)
**Issue:** Type assertion with `.(ValidationError)` is fragile
**Current:**
```go
if _, ok := err.(ValidationError); ok {
```
**Fix:** Use `errors.As()` for proper error checking
```go
var ve ValidationError
if errors.As(err, &ve) {
```
**Impact:** Better error handling practices, easier to maintain
**Status:** Not Fixed

---

### 3. Missing Context Propagation
**Location:** All handler and service methods
**Issue:** No context.Context propagation for cancellation/timeout
**Example - handler.go SaveEstimation:**
```go
func (h *Handler) SaveEstimation(c *gin.Context) {
    // No context passed to repository
    record, err := h.repository.SaveEstimation(...)
}
```
**Fix:** Pass context through call chain
```go
func (h *Handler) SaveEstimation(c *gin.Context) {
    ctx := c.Request.Context()
    record, err := h.repository.SaveEstimation(ctx, ...)
}
```
**Impact:** Enables proper timeout handling and graceful shutdown
**Status:** Not Fixed

---

### 4. Database Connection Health Check
**Location:** `apis/main.go:30-32`
**Issue:** No validation that database connection is actually working
**Current:** Only checks InitializeDatabase() error
**Fix:** Add ping/health check after connection
```go
if err := db.Ping(); err != nil {
    slog.Error("database health check failed", "error", err)
    os.Exit(1)
}
```
**Impact:** Prevents silent failures at startup
**Status:** Not Fixed

---

## MAJOR ISSUES (Should Fix)

### 5. Code Duplication in Handler
**Location:** `apis/api/budget/handler.go` - Estimate and SaveEstimation methods
**Issue:** Identical validation and error handling logic (Lines 22-52 vs 57-88)
**Fix:** Extract common logic to separate method
```go
func (h *Handler) validateAndCalculate(c *gin.Context, req *EstimateRequest) (*CalculateResult, error) {
    // Common validation and calculation logic
}
```
**Impact:** Reduces maintenance burden, improves readability
**Status:** Not Fixed

---

### 6. Repository Method Parameter Explosion
**Location:** `apis/api/budget/repository.go:23`
**Current:**
```go
func (r *Repository) SaveEstimation(projectType, projectScope, urgency string, teamSize int, hasIntegrations bool, estimatedBudget float64)
```
**Issue:** 6 separate parameters are hard to maintain
**Fix:** Create struct for parameters
```go
type BudgetEstimation struct {
    ProjectType     string
    ProjectScope    string
    TeamSize        int
    Urgency         string
    HasIntegrations bool
    EstimatedBudget float64
}

func (r *Repository) SaveEstimation(ctx context.Context, est *BudgetEstimation) (*EstimationRecord, error)
```
**Impact:** Better API design, easier to extend
**Status:** Not Fixed

---

### 7. Inconsistent Error Wrapping
**Location:** Multiple files
**Issue:** Inconsistent error wrapping patterns
- forms/service.go: Wraps with context (good)
- repository.go: Raw errors and log.Printf (bad)
- handler.go: Inconsistent approaches
**Fix:** Standardize on `fmt.Errorf("context: %w", err)`
**Impact:** Easier debugging and error tracking
**Status:** Partially Fixed

---

### 8. JSON Unmarshaling Without Validation
**Location:** `apis/api/forms/service.go:73`
**Issue:** Unmarshaling answers without validating data structure
```go
var answers FormAnswers
err = json.Unmarshal(submission.Answers, &answers)
```
**Fix:** Add data validation before unmarshaling
```go
if submission.Answers == nil || len(submission.Answers) == 0 {
    return nil, fmt.Errorf("invalid submission: answers not found")
}
var answers FormAnswers
if err := json.Unmarshal(submission.Answers, &answers); err != nil {
    return nil, fmt.Errorf("failed to parse answers: %w", err)
}
```
**Impact:** Better error messages and data integrity
**Status:** Not Fixed

---

## MINOR ISSUES (Consider Fixing)

### 9. Abbreviated Variable Names
**Location:** Multiple files (handler.go, service.go)
**Issue:** Using abbreviations like `svc`, `repo`
**Fix:** Use full names: `service`, `repository`
**Impact:** Code readability improvement
**Status:** Not Fixed

---

### 10. Missing Input Validation Helper
**Location:** `apis/api/budget/service.go`
**Issue:** Validation logic scattered in Calculate method
**Fix:** Extract to `validateEstimateRequest()` helper
**Impact:** Better separation of concerns
**Status:** Not Fixed

---

### 11. HTTP Status Code Consistency
**Location:** Handler methods
**Issue:** CreateSubmission returns 201 Created, others return 200 OK
**Fix:** Document or standardize status codes
**Impact:** API consistency
**Status:** Not Fixed

---

### 12. Missing Thread-Safety Documentation
**Location:** `apis/api/budget/repository.go`
**Issue:** No documentation on concurrent access safety
**Fix:** Add comment about thread-safety assumptions
```go
// Repository is safe for concurrent use (sql.DB handles pooling)
type Repository struct {
    db *sql.DB
}
```
**Impact:** Clarity for future maintainers
**Status:** Not Fixed

---

## Priority Implementation Order

### Phase 1 (This Week)
- Fix #2: Error type assertion (errors.As)
- Fix #1: Replace log.Printf with structured logging
- Fix #4: Add database health check
- Fix #7: Standardize error wrapping

### Phase 2 (Next Week)
- Fix #3: Context propagation
- Fix #5: Extract common validation logic
- Fix #6: Refactor repository parameters

### Phase 3 (Future)
- Fix #8: JSON validation
- Fix #9-12: Improvements and documentation

---

## Testing Strategy

After each fix phase:
1. Run unit tests (if they exist)
2. Manual integration test with n8n workflow
3. Check error messages in logs
4. Verify no new issues introduced

---

## Files to Review/Fix (Priority Order)

1. `apis/api/budget/handler.go` - Multiple issues
2. `apis/api/budget/repository.go` - Logging and design issues
3. `apis/api/forms/service.go` - JSON validation
4. `apis/api/budget/service.go` - Extract validation
5. `apis/main.go` - Add health check

---

## Definition of Done for Each Issue

- Code compiles without warnings
- Follows Go conventions
- Proper error handling with context
- No performance degradation
- Tested (manual or unit)
- Git commit with description
