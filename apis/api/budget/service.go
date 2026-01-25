package budget

import (
	"fmt"

	"budget-api/api/config"
)

// ValidationError represents a validation error
type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}

// NewValidationError creates a new validation error
func NewValidationError(msg string) error {
	return ValidationError{Message: msg}
}

// Service provides budget calculation operations
type Service struct {
	pricingConfig *config.PricingConfig
}

// NewService creates a new budget service
func NewService(pricingConfig *config.PricingConfig) *Service {
	if pricingConfig == nil {
		pricingConfig = config.GetDefaultPricingConfig()
	}
	return &Service{pricingConfig: pricingConfig}
}

// Calculate performs budget estimation with business logic
func (s *Service) Calculate(req *EstimateRequest) (*EstimateResponse, error) {
	if err := req.Validate(s.pricingConfig); err != nil {
		return nil, err
	}

	// Get base price from config
	basePrice, err := s.pricingConfig.GetBasePrice(req.ProjectType)
	if err != nil {
		return nil, fmt.Errorf("failed to get base price: %w", err)
	}

	// Get scope multiplier from config
	scopeMultiplier, err := s.pricingConfig.GetScopeMultiplier(req.ProjectScope)
	if err != nil {
		return nil, fmt.Errorf("failed to get scope multiplier: %w", err)
	}

	// Get urgency percentage from config
	urgencyPercentage, err := s.pricingConfig.GetUrgencyPercentage(req.Urgency)
	if err != nil {
		return nil, fmt.Errorf("failed to get urgency percentage: %w", err)
	}

	// Get integration cost from config
	integrationCost := 0.0
	if req.HasIntegrations {
		integrationCost = s.pricingConfig.GetIntegrationCost()
	}

	// Calculate breakdown
	scopeAdjustment := (basePrice * scopeMultiplier) - basePrice
	budgetBeforeUrgency := basePrice*scopeMultiplier + integrationCost
	urgencyAdjustment := budgetBeforeUrgency * urgencyPercentage

	totalBudget := budgetBeforeUrgency + urgencyAdjustment

	breakdown := EstimateBreakdown{
		Base:                  basePrice,
		ScopeAdjustment:       scopeAdjustment,
		UrgencyAdjustment:     urgencyAdjustment,
		IntegrationAdjustment: integrationCost,
	}

	response := &EstimateResponse{
		EstimatedBudget: totalBudget,
		Currency:        "USD",
		Breakdown:       breakdown,
	}

	return response, nil
}
