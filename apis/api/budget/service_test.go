package budget

import (
	"testing"

	"budget-api/api/config"
	"github.com/stretchr/testify/assert"
)

func TestCalculate_SmallWebApp(t *testing.T) {
	cfg := config.GetDefaultPricingConfig()
	svc := NewService(cfg)

	req := &EstimateRequest{
		ProjectType:     "web_app",
		ProjectScope:    "small",
		TeamSize:        2,
		Urgency:         "normal",
		HasIntegrations: false,
	}

	result, err := svc.Calculate(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "USD", result.Currency)
	// Base 12000 * 0.8 (small) = 9600
	assert.Equal(t, 9600.0, result.EstimatedBudget)
	assert.Equal(t, 12000.0, result.Breakdown.Base)
	assert.Equal(t, -2400.0, result.Breakdown.ScopeAdjustment)
}

func TestCalculate_LargeWithIntegrations(t *testing.T) {
	cfg := config.GetDefaultPricingConfig()
	svc := NewService(cfg)

	req := &EstimateRequest{
		ProjectType:     "web_app",
		ProjectScope:    "large",
		TeamSize:        5,
		Urgency:         "high",
		HasIntegrations: true,
	}

	result, err := svc.Calculate(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	// Base 12000 * 1.5 (large) + 1000 (integration) = 19000
	// + 30% urgency = 19000 * 0.30 = 5700
	// Total = 24700
	assert.Equal(t, 24700.0, result.EstimatedBudget)
	assert.Equal(t, 1000.0, result.Breakdown.IntegrationAdjustment)
	assert.Equal(t, 5700.0, result.Breakdown.UrgencyAdjustment)
}

func TestCalculate_InvalidProjectType(t *testing.T) {
	cfg := config.GetDefaultPricingConfig()
	svc := NewService(cfg)

	req := &EstimateRequest{
		ProjectType:     "invalid_type",
		ProjectScope:    "medium",
		TeamSize:        3,
		Urgency:         "normal",
		HasIntegrations: false,
	}

	result, err := svc.Calculate(req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "project_type must be one of")
}

func TestCalculate_InvalidUrgency(t *testing.T) {
	cfg := config.GetDefaultPricingConfig()
	svc := NewService(cfg)

	req := &EstimateRequest{
		ProjectType:     "web_app",
		ProjectScope:    "medium",
		TeamSize:        3,
		Urgency:         "very_high",
		HasIntegrations: false,
	}

	result, err := svc.Calculate(req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestCalculate_MobileApp(t *testing.T) {
	cfg := config.GetDefaultPricingConfig()
	svc := NewService(cfg)

	req := &EstimateRequest{
		ProjectType:     "mobile_app",
		ProjectScope:    "medium",
		TeamSize:        3,
		Urgency:         "low",
		HasIntegrations: true,
	}

	result, err := svc.Calculate(req)

	assert.NoError(t, err)
	// Base 15000 * 1.0 (medium) + 1000 (integration) = 16000
	// - 10% urgency = 16000 * -0.10 = -1600
	// Total = 14400
	assert.Equal(t, 14400.0, result.EstimatedBudget)
	assert.Equal(t, 15000.0, result.Breakdown.Base)
}

func TestCalculate_Automation(t *testing.T) {
	cfg := config.GetDefaultPricingConfig()
	svc := NewService(cfg)

	req := &EstimateRequest{
		ProjectType:     "automation",
		ProjectScope:    "small",
		TeamSize:        2,
		Urgency:         "normal",
		HasIntegrations: false,
	}

	result, err := svc.Calculate(req)

	assert.NoError(t, err)
	// Base 8000 * 0.8 (small) = 6400
	assert.Equal(t, 6400.0, result.EstimatedBudget)
	assert.Equal(t, 8000.0, result.Breakdown.Base)
	assert.Equal(t, -1600.0, result.Breakdown.ScopeAdjustment)
}

func TestCalculate_AIApp(t *testing.T) {
	cfg := config.GetDefaultPricingConfig()
	svc := NewService(cfg)

	req := &EstimateRequest{
		ProjectType:     "ai_app",
		ProjectScope:    "medium",
		TeamSize:        4,
		Urgency:         "high",
		HasIntegrations: true,
	}

	result, err := svc.Calculate(req)

	assert.NoError(t, err)
	// Base 20000 * 1.0 (medium) + 1000 (integration) = 21000
	// + 30% urgency = 21000 * 0.30 = 6300
	// Total = 27300
	assert.Equal(t, 27300.0, result.EstimatedBudget)
	assert.Equal(t, 20000.0, result.Breakdown.Base)
	assert.Equal(t, 1000.0, result.Breakdown.IntegrationAdjustment)
	assert.Equal(t, 6300.0, result.Breakdown.UrgencyAdjustment)
}