package forms

import (
	"testing"

	"budget-api/api/config"
	"github.com/stretchr/testify/assert"
)

func TestTransformToBudgetRequest_Automation(t *testing.T) {
	transformer := NewTransformer(config.GetDefaultFormsConfig(), config.GetDefaultPricingConfig())
	req := &CreateFormSubmissionRequest{
		ProjectType:     "Automation",
		Complexity:      "Very simple",
		Timeline:        "ASAP",
		HasIntegrations: false,
	}

	result, err := transformer.TransformToBudgetRequest(req)

	assert.NoError(t, err)
	assert.Equal(t, "automation", result.ProjectType)
	assert.Equal(t, "small", result.ProjectScope)
	assert.Equal(t, "high", result.Urgency)
	assert.Equal(t, 2, result.TeamSize)
	assert.False(t, result.HasIntegrations)
}

func TestTransformToBudgetRequest_DataPipeline(t *testing.T) {
	transformer := NewTransformer(config.GetDefaultFormsConfig(), config.GetDefaultPricingConfig())
	req := &CreateFormSubmissionRequest{
		ProjectType:     "Data pipeline",
		Complexity:      "Complex",
		Timeline:        "1 Month",
		HasIntegrations: true,
	}

	result, err := transformer.TransformToBudgetRequest(req)

	assert.NoError(t, err)
	assert.Equal(t, "data_project", result.ProjectType)
	assert.Equal(t, "large", result.ProjectScope)
	assert.Equal(t, "normal", result.Urgency)
	assert.Equal(t, 6, result.TeamSize)
	assert.True(t, result.HasIntegrations)
}

func TestTransformToBudgetRequest_AIApp(t *testing.T) {
	transformer := NewTransformer(config.GetDefaultFormsConfig(), config.GetDefaultPricingConfig())
	req := &CreateFormSubmissionRequest{
		ProjectType:     "AI application",
		Complexity:      "Medium",
		Timeline:        "1-3 Months",
		HasIntegrations: false,
	}

	result, err := transformer.TransformToBudgetRequest(req)

	assert.NoError(t, err)
	assert.Equal(t, "ai_app", result.ProjectType)
	assert.Equal(t, "medium", result.ProjectScope)
	assert.Equal(t, "low", result.Urgency)
	assert.Equal(t, 4, result.TeamSize)
	assert.False(t, result.HasIntegrations)
}

func TestTransformToBudgetRequest_InternalTool(t *testing.T) {
	transformer := NewTransformer(config.GetDefaultFormsConfig(), config.GetDefaultPricingConfig())
	req := &CreateFormSubmissionRequest{
		ProjectType:     "Internal tool",
		Complexity:      "Simple",
		Timeline:        "1-2 Weeks",
		HasIntegrations: true,
	}

	result, err := transformer.TransformToBudgetRequest(req)

	assert.NoError(t, err)
	assert.Equal(t, "web_app", result.ProjectType)
	assert.Equal(t, "small", result.ProjectScope)
	assert.Equal(t, "high", result.Urgency)
	assert.Equal(t, 2, result.TeamSize)
	assert.True(t, result.HasIntegrations)
}

func TestTransformToBudgetRequest_Dashboard(t *testing.T) {
	transformer := NewTransformer(config.GetDefaultFormsConfig(), config.GetDefaultPricingConfig())
	req := &CreateFormSubmissionRequest{
		ProjectType:     "Dashboard",
		Complexity:      "Complex",
		Timeline:        "More than 3 Months",
		HasIntegrations: false,
	}

	result, err := transformer.TransformToBudgetRequest(req)

	assert.NoError(t, err)
	assert.Equal(t, "web_app", result.ProjectType)
	assert.Equal(t, "large", result.ProjectScope)
	assert.Equal(t, "low", result.Urgency)
	assert.Equal(t, 6, result.TeamSize)
	assert.False(t, result.HasIntegrations)
}

func TestTransformToBudgetRequest_InvalidProjectType(t *testing.T) {
	transformer := NewTransformer(config.GetDefaultFormsConfig(), config.GetDefaultPricingConfig())
	req := &CreateFormSubmissionRequest{
		ProjectType: "Unknown",
		Complexity:  "Medium",
		Timeline:    "1 Month",
	}

	result, err := transformer.TransformToBudgetRequest(req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "unable to map project type")
}

func TestTransformToBudgetRequest_InvalidComplexity(t *testing.T) {
	transformer := NewTransformer(config.GetDefaultFormsConfig(), config.GetDefaultPricingConfig())
	req := &CreateFormSubmissionRequest{
		ProjectType: "Automation",
		Complexity:  "Unknown complexity",
		Timeline:    "1 Month",
	}

	result, err := transformer.TransformToBudgetRequest(req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "unable to map complexity")
}

func TestTransformToBudgetRequest_InvalidTimeline(t *testing.T) {
	transformer := NewTransformer(config.GetDefaultFormsConfig(), config.GetDefaultPricingConfig())
	req := &CreateFormSubmissionRequest{
		ProjectType: "Automation",
		Complexity:  "Medium",
		Timeline:    "Unknown timeline",
	}

	result, err := transformer.TransformToBudgetRequest(req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "unable to map timeline")
}
