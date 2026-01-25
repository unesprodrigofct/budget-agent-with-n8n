package forms

import (
	"fmt"

	"budget-api/api/budget"
	"budget-api/api/config"
)

// Transformer handles transformation of form data to budget requests
type Transformer struct {
	formsConfig   *config.FormsConfig
	pricingConfig *config.PricingConfig
}

// NewTransformer creates a new transformer
func NewTransformer(formsConfig *config.FormsConfig, pricingConfig *config.PricingConfig) *Transformer {
	if formsConfig == nil {
		formsConfig = config.GetDefaultFormsConfig()
	}
	if pricingConfig == nil {
		pricingConfig = config.GetDefaultPricingConfig()
	}
	return &Transformer{
		formsConfig:   formsConfig,
		pricingConfig: pricingConfig,
	}
}

// TransformToBudgetRequest converts form data to budget API request
func (t *Transformer) TransformToBudgetRequest(req *CreateFormSubmissionRequest) (*budget.EstimateRequest, error) {
	projectType, err := t.formsConfig.MapProjectType(req.ProjectType)
	if err != nil {
		return nil, fmt.Errorf("unable to map project type: %w", err)
	}

	scope, err := t.formsConfig.MapComplexity(req.Complexity)
	if err != nil {
		return nil, fmt.Errorf("unable to map complexity: %w", err)
	}

	urgency, err := t.formsConfig.MapTimeline(req.Timeline)
	if err != nil {
		return nil, fmt.Errorf("unable to map timeline: %w", err)
	}

	teamSize := t.pricingConfig.GetTeamSizeInference(scope)

	return &budget.EstimateRequest{
		ProjectType:     projectType,
		ProjectScope:    scope,
		TeamSize:        teamSize,
		Urgency:         urgency,
		HasIntegrations: bool(req.HasIntegrations),
	}, nil
}
