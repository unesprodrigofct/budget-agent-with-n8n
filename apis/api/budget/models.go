package budget

import (
	"fmt"
	"strings"

	"budget-api/api/config"
)

// EstimateRequest represents a budget estimation request
type EstimateRequest struct {
	ProjectType     string `json:"project_type" binding:"required"`
	ProjectScope    string `json:"project_scope" binding:"required"`
	TeamSize        int    `json:"team_size" binding:"required,min=1,max=100"`
	Urgency         string `json:"urgency" binding:"required"`
	HasIntegrations bool   `json:"has_integrations" binding:"required"`
}

// EstimateResponse represents a budget estimation response
type EstimateResponse struct {
	EstimatedBudget float64              `json:"estimated_budget"`
	Currency        string               `json:"currency"`
	Breakdown       EstimateBreakdown    `json:"breakdown"`
}

// EstimateBreakdown shows cost itemization
type EstimateBreakdown struct {
	Base                 float64 `json:"base"`
	ScopeAdjustment      float64 `json:"scope_adjustment"`
	UrgencyAdjustment    float64 `json:"urgency_adjustment"`
	IntegrationAdjustment float64 `json:"integration_adjustment"`
}

// Validate validates the request using pricing config
func (r *EstimateRequest) Validate(pricingConfig *config.PricingConfig) error {
	if pricingConfig == nil {
		pricingConfig = config.GetDefaultPricingConfig()
	}

	validProjectTypes := pricingConfig.ValidProjectTypes()
	if !contains(validProjectTypes, r.ProjectType) {
		return NewValidationError(fmt.Sprintf("project_type must be one of: %s", strings.Join(validProjectTypes, ", ")))
	}

	validScopes := pricingConfig.ValidScopes()
	if !contains(validScopes, r.ProjectScope) {
		return NewValidationError(fmt.Sprintf("project_scope must be one of: %s", strings.Join(validScopes, ", ")))
	}

	validUrgencies := pricingConfig.ValidUrgencies()
	if !contains(validUrgencies, r.Urgency) {
		return NewValidationError(fmt.Sprintf("urgency must be one of: %s", strings.Join(validUrgencies, ", ")))
	}

	return nil
}

// contains checks if a string is in a slice
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
