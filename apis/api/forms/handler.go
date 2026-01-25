package forms

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"budget-api/api/shared"
)

// Handler handles HTTP requests for form submissions
type Handler struct {
	service *Service
}

// NewHandler creates a new forms handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// CreateSubmission handles POST /forms/submissions
func (h *Handler) CreateSubmission(c *gin.Context) {
	var req CreateFormSubmissionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		shared.Logger.Warn("invalid request body", "error", err)
		c.JSON(http.StatusBadRequest, shared.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body: " + err.Error(),
		})
		return
	}

	// Submit form and calculate budget
	resp, err := h.service.SubmitForm(&req)
	if err != nil {
		shared.Logger.Error("failed to submit form", "error", err)
		c.JSON(http.StatusInternalServerError, shared.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
		})
		return
	}

	shared.Logger.Info("form submitted successfully", "id", resp.ID, "budget", resp.EstimatedBudget)
	c.JSON(http.StatusCreated, resp)
}

// GetSubmission handles GET /forms/submissions/:id
func (h *Handler) GetSubmission(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, shared.ErrorResponse{
			Error:   "invalid_request",
			Message: "Submission ID is required",
		})
		return
	}

	resp, err := h.service.GetSubmission(id)
	if err != nil {
		shared.Logger.Warn("submission not found", "id", id, "error", err)
		c.JSON(http.StatusNotFound, shared.ErrorResponse{
			Error:   "not_found",
			Message: "Submission not found",
		})
		return
	}

	shared.Logger.Info("submission retrieved", "id", id)
	c.JSON(http.StatusOK, resp)
}

// ListSubmissions handles GET /forms/submissions
func (h *Handler) ListSubmissions(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	resp, err := h.service.ListSubmissions(page, pageSize)
	if err != nil {
		shared.Logger.Error("failed to list submissions", "error", err)
		c.JSON(http.StatusInternalServerError, shared.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
		})
		return
	}

	shared.Logger.Info("submissions listed", "page", page, "page_size", pageSize, "total", resp.Total)
	c.JSON(http.StatusOK, resp)
}

// UpdateBudget handles PUT /forms/submissions/:id/budget
func (h *Handler) UpdateBudget(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, shared.ErrorResponse{
			Error:   "invalid_request",
			Message: "Submission ID is required",
		})
		return
	}

	var req struct {
		EstimatedBudget float64 `json:"estimated_budget" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		shared.Logger.Warn("invalid request body", "error", err)
		c.JSON(http.StatusBadRequest, shared.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body: " + err.Error(),
		})
		return
	}

	if err := h.service.UpdateBudget(id, req.EstimatedBudget); err != nil {
		shared.Logger.Error("failed to update budget", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, shared.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
		})
		return
	}

	shared.Logger.Info("budget updated", "id", id, "budget", req.EstimatedBudget)
	c.JSON(http.StatusOK, gin.H{
		"id":                 id,
		"estimated_budget":   req.EstimatedBudget,
		"message":            "Budget updated successfully",
	})
}
