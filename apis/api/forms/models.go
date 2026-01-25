package forms

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// FormSubmission represents a form submission from n8n
type FormSubmission struct {
	ID               string            `json:"id"`
	FormID           string            `json:"form_id"`
	Answers          json.RawMessage   `json:"answers"` // Store raw JSON
	EstimatedBudget  *float64          `json:"estimated_budget"`
	CreatedAt        time.Time         `json:"created_at"`
}

// FormAnswers represents the parsed form answers
type FormAnswers struct {
	Name                       string `json:"name"`
	Email                      string `json:"email"`
	ProjectType                string `json:"project_type"`
	Description                string `json:"description"`
	Complexity                 string `json:"complexity"`
	RequirementsStatus         string `json:"requirements_status"`
	Timeline                   string `json:"timeline"`
	Notes                      string `json:"notes"`
	HasIntegrations            bool   `json:"has_integrations"`
	OriginalSubmittedAt        time.Time `json:"original_submitted_at"`
}

// BooleanOrString can be unmarshaled from either a boolean or a string
type BooleanOrString bool

// UnmarshalJSON implements custom unmarshaling for BooleanOrString
func (b *BooleanOrString) UnmarshalJSON(data []byte) error {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	switch value := v.(type) {
	case bool:
		*b = BooleanOrString(value)
	case string:
		*b = BooleanOrString(value == "true" || value == "True" || value == "TRUE" || value == "Yes" || value == "YES")
	case float64:
		*b = BooleanOrString(value != 0)
	default:
		return fmt.Errorf("invalid type for BooleanOrString: %T", v)
	}
	return nil
}

// CreateFormSubmissionRequest represents the request payload from n8n
type CreateFormSubmissionRequest struct {
	Name               string           `json:"What is your name" binding:"required"`
	Email              string           `json:"What is your email address" binding:"required"`
	ProjectType        string           `json:"What type of project do you want to build" binding:"required"`
	Description        string           `json:"Briefly describe your project goal" binding:"required"`
	Complexity         string           `json:"How complex is the project" binding:"required"`
	RequirementsStatus string           `json:"Do you already have clear requirements defined" binding:"required"`
	Timeline           string           `json:"Desired timeline for delivery" binding:"required"`
	Notes              string           `json:"Any additional notes or constraints" binding:"required"`
	HasIntegrations    BooleanOrString  `json:"has_integrations" binding:"required"`
	SubmittedAt        time.Time `json:"submittedAt"`
	FormMode           string `json:"formMode"`
}

// CreateFormSubmissionResponse represents the response after form submission
type CreateFormSubmissionResponse struct {
	ID               string  `json:"id"`
	ProjectType      string  `json:"project_type"`
	EstimatedBudget  float64 `json:"estimated_budget"`
	Currency         string  `json:"currency"`
	Message          string  `json:"message"`
	SubmittedAt      time.Time `json:"submitted_at"`
}

// GetFormSubmissionResponse represents the response when fetching a form
type GetFormSubmissionResponse struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Email           string            `json:"email"`
	ProjectType     string            `json:"project_type"`
	Description     string            `json:"description"`
	Complexity      string            `json:"complexity"`
	EstimatedBudget *float64          `json:"estimated_budget"`
	CreatedAt       time.Time         `json:"created_at"`
}

// ListFormSubmissionsResponse represents paginated list response
type ListFormSubmissionsResponse struct {
	Data       []GetFormSubmissionResponse `json:"data"`
	Total      int                        `json:"total"`
	Page       int                        `json:"page"`
	PageSize   int                        `json:"page_size"`
	TotalPages int                        `json:"total_pages"`
}

// Value implements the driver.Valuer interface
func (fa FormAnswers) Value() (driver.Value, error) {
	return json.Marshal(fa)
}

// Scan implements the sql.Scanner interface
func (fa *FormAnswers) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("type assertion []byte failed")
	}
	return json.Unmarshal(bytes, &fa)
}

// MapToFormAnswers converts form submission request to internal answers format
func (req *CreateFormSubmissionRequest) MapToFormAnswers() FormAnswers {
	return FormAnswers{
		Name:               req.Name,
		Email:              req.Email,
		ProjectType:        req.ProjectType,
		Description:        req.Description,
		Complexity:         req.Complexity,
		RequirementsStatus: req.RequirementsStatus,
		Timeline:           req.Timeline,
		Notes:              req.Notes,
		HasIntegrations:    bool(req.HasIntegrations),
		OriginalSubmittedAt: req.SubmittedAt,
	}
}
