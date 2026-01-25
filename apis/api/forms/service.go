package forms

import (
	"encoding/json"
	"fmt"

	"budget-api/api/budget"
	"budget-api/api/config"
	"budget-api/api/shared"
)

// Service handles business logic for form submissions
type Service struct {
	repository  *Repository
	budgetSvc   *budget.Service
	transformer *Transformer
}

// NewService creates a new forms service
func NewService(repository *Repository, budgetSvc *budget.Service, formsConfig *config.FormsConfig, pricingConfig *config.PricingConfig) *Service {
	transformer := NewTransformer(formsConfig, pricingConfig)
	return &Service{
		repository:  repository,
		budgetSvc:   budgetSvc,
		transformer: transformer,
	}
}

// SubmitForm processes a form submission and calculates budget
func (s *Service) SubmitForm(req *CreateFormSubmissionRequest) (*CreateFormSubmissionResponse, error) {
	// Transform form data to budget request
	budgetReq, err := s.transformer.TransformToBudgetRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to transform form to budget request: %w", err)
	}

	// Calculate budget
	budgetResp, err := s.budgetSvc.Calculate(budgetReq)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate budget: %w", err)
	}

	// Save form submission to database
	submission, err := s.repository.CreateSubmission(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create form submission: %w", err)
	}

	// Update with estimated budget
	err = s.repository.UpdateEstimatedBudget(submission.ID, budgetResp.EstimatedBudget)
	if err != nil {
		return nil, fmt.Errorf("failed to update estimated budget: %w", err)
	}

	response := &CreateFormSubmissionResponse{
		ID:              submission.ID,
		ProjectType:     budgetReq.ProjectType,
		EstimatedBudget: budgetResp.EstimatedBudget,
		Currency:        budgetResp.Currency,
		Message:         "Form submitted successfully and budget estimated",
		SubmittedAt:     submission.CreatedAt,
	}

	return response, nil
}

// GetSubmission retrieves a form submission by ID
func (s *Service) GetSubmission(id string) (*GetFormSubmissionResponse, error) {
	submission, err := s.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Parse answers
	var answers FormAnswers
	err = json.Unmarshal(submission.Answers, &answers)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal answers: %w", err)
	}

	response := &GetFormSubmissionResponse{
		ID:              submission.ID,
		Name:            answers.Name,
		Email:           answers.Email,
		ProjectType:     answers.ProjectType,
		Description:     answers.Description,
		Complexity:      answers.Complexity,
		EstimatedBudget: submission.EstimatedBudget,
		CreatedAt:       submission.CreatedAt,
	}

	return response, nil
}

// ListSubmissions retrieves paginated form submissions
func (s *Service) ListSubmissions(page, pageSize int) (*ListFormSubmissionsResponse, error) {
	submissions, total, err := s.repository.ListSubmissions(page, pageSize)
	if err != nil {
		return nil, err
	}

	data := make([]GetFormSubmissionResponse, 0, len(submissions))
	for _, submission := range submissions {
		var answers FormAnswers
		err := json.Unmarshal(submission.Answers, &answers)
		if err != nil {
			// Log but continue
			shared.Logger.Warn("failed to unmarshal answers", "id", submission.ID, "error", err)
			continue
		}

		data = append(data, GetFormSubmissionResponse{
			ID:              submission.ID,
			Name:            answers.Name,
			Email:           answers.Email,
			ProjectType:     answers.ProjectType,
			Description:     answers.Description,
			Complexity:      answers.Complexity,
			EstimatedBudget: submission.EstimatedBudget,
			CreatedAt:       submission.CreatedAt,
		})
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	totalPages := (total + pageSize - 1) / pageSize

	response := &ListFormSubmissionsResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}

	return response, nil
}

// UpdateBudget updates the estimated budget for a form submission
func (s *Service) UpdateBudget(id string, budget float64) error {
	return s.repository.UpdateEstimatedBudget(id, budget)
}
