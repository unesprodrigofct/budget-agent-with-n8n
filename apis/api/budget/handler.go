package budget

import (
	"net/http"

	"budget-api/api/shared"
	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for budget operations
type Handler struct {
	svc        *Service
	repository *Repository
}

// NewHandler creates a new budget handler
func NewHandler(svc *Service, repo *Repository) *Handler {
	return &Handler{svc: svc, repository: repo}
}

// Estimate handles POST /estimate requests
func (h *Handler) Estimate(c *gin.Context) {
	var req EstimateRequest

	// Bind and validate JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, shared.ErrorResponse{
			Error:   "VALIDATION_ERROR",
			Message: err.Error(),
			Code:    "INVALID_INPUT",
		})
		return
	}

	// Calculate budget
	result, err := h.svc.Calculate(&req)
	if err != nil {
		if _, ok := err.(ValidationError); ok {
			c.JSON(http.StatusBadRequest, shared.ErrorResponse{
				Error:   "VALIDATION_ERROR",
				Message: err.Error(),
				Code:    "INVALID_INPUT",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, shared.ErrorResponse{
			Error:   "INTERNAL_ERROR",
			Message: "Failed to calculate budget",
			Code:    "CALCULATION_ERROR",
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// SaveEstimation handles POST /save for saving budget estimations to database
func (h *Handler) SaveEstimation(c *gin.Context) {
	var req EstimateRequest

	// Bind and validate JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, shared.ErrorResponse{
			Error:   "VALIDATION_ERROR",
			Message: err.Error(),
			Code:    "INVALID_INPUT",
		})
		return
	}

	// Calculate budget
	result, err := h.svc.Calculate(&req)
	if err != nil {
		if _, ok := err.(ValidationError); ok {
			c.JSON(http.StatusBadRequest, shared.ErrorResponse{
				Error:   "VALIDATION_ERROR",
				Message: err.Error(),
				Code:    "INVALID_INPUT",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, shared.ErrorResponse{
			Error:   "INTERNAL_ERROR",
			Message: "Failed to calculate budget",
			Code:    "CALCULATION_ERROR",
		})
		return
	}

	// Save estimation to database
	record, err := h.repository.SaveEstimation(
		req.ProjectType,
		req.ProjectScope,
		req.Urgency,
		req.TeamSize,
		req.HasIntegrations,
		result.EstimatedBudget,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, shared.ErrorResponse{
			Error:   "DATABASE_ERROR",
			Message: "Failed to save budget estimation",
			Code:    "SAVE_ERROR",
		})
		return
	}

	// Return the saved record with calculation breakdown
	c.JSON(http.StatusCreated, gin.H{
		"id":                record.ID,
		"estimated_budget":  result.EstimatedBudget,
		"currency":          result.Currency,
		"breakdown":         result.Breakdown,
		"project_type":      record.ProjectType,
		"created_at":        record.CreatedAt,
	})
}
