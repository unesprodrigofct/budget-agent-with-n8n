package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// PricingConfig holds all pricing-related configuration
type PricingConfig struct {
	ProjectTypes       map[string]ProjectTypeConfig `yaml:"project_types"`
	ScopeMultipliers   map[string]ScopeConfig       `yaml:"scope_multipliers"`
	UrgencyAdjustments map[string]UrgencyConfig     `yaml:"urgency_adjustments"`
	IntegrationCost    IntegrationCostConfig        `yaml:"integration_cost"`
	TeamSizeInference  map[string]int               `yaml:"team_size_inference"`
}

// ProjectTypeConfig represents configuration for a project type
type ProjectTypeConfig struct {
	Name        string  `yaml:"name"`
	BasePrice   float64 `yaml:"base_price"`
	Description string  `yaml:"description"`
}

// ScopeConfig represents configuration for a scope level
type ScopeConfig struct {
	Factor      float64 `yaml:"factor"`
	Label       string  `yaml:"label"`
	Description string  `yaml:"description"`
}

// UrgencyConfig represents configuration for urgency level
type UrgencyConfig struct {
	Percentage  float64 `yaml:"percentage"`
	Label       string  `yaml:"label"`
	MinDays     int     `yaml:"min_days"`
	Description string  `yaml:"description"`
}

// IntegrationCostConfig represents integration cost configuration
type IntegrationCostConfig struct {
	Enabled    bool    `yaml:"enabled"`
	BaseAmount float64 `yaml:"base_amount"`
	Description string  `yaml:"description"`
}

// LoadPricingConfig loads pricing configuration from YAML file
func LoadPricingConfig(configDir string) (*PricingConfig, error) {
	configPath := filepath.Join(configDir, "pricing.yaml")

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read pricing config: %w", err)
	}

	var config PricingConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse pricing config: %w", err)
	}

	return &config, nil
}

// GetBasePrice returns the base price for a project type
func (pc *PricingConfig) GetBasePrice(projectType string) (float64, error) {
	typeConfig, exists := pc.ProjectTypes[projectType]
	if !exists {
		return 0, fmt.Errorf("unknown project type: %s", projectType)
	}
	return typeConfig.BasePrice, nil
}

// GetScopeMultiplier returns the scope multiplier
func (pc *PricingConfig) GetScopeMultiplier(scope string) (float64, error) {
	scopeConfig, exists := pc.ScopeMultipliers[scope]
	if !exists {
		return 0, fmt.Errorf("unknown scope: %s", scope)
	}
	return scopeConfig.Factor, nil
}

// GetUrgencyPercentage returns the urgency adjustment percentage
func (pc *PricingConfig) GetUrgencyPercentage(urgency string) (float64, error) {
	urgencyConfig, exists := pc.UrgencyAdjustments[urgency]
	if !exists {
		return 0, fmt.Errorf("unknown urgency: %s", urgency)
	}
	return urgencyConfig.Percentage, nil
}

// GetIntegrationCost returns the integration cost
func (pc *PricingConfig) GetIntegrationCost() float64 {
	if !pc.IntegrationCost.Enabled {
		return 0
	}
	return pc.IntegrationCost.BaseAmount
}

// GetTeamSizeInference returns the inferred team size for a scope
func (pc *PricingConfig) GetTeamSizeInference(scope string) int {
	if size, exists := pc.TeamSizeInference[scope]; exists {
		return size
	}
	return pc.TeamSizeInference["default"]
}

// ValidProjectTypes returns list of valid project types
func (pc *PricingConfig) ValidProjectTypes() []string {
	var types []string
	for k := range pc.ProjectTypes {
		types = append(types, k)
	}
	return types
}

// ValidScopes returns list of valid scopes
func (pc *PricingConfig) ValidScopes() []string {
	var scopes []string
	for k := range pc.ScopeMultipliers {
		scopes = append(scopes, k)
	}
	return scopes
}

// ValidUrgencies returns list of valid urgencies
func (pc *PricingConfig) ValidUrgencies() []string {
	var urgencies []string
	for k := range pc.UrgencyAdjustments {
		urgencies = append(urgencies, k)
	}
	return urgencies
}

// GetDefaultPricingConfig returns hardcoded defaults if config file not found
func GetDefaultPricingConfig() *PricingConfig {
	return &PricingConfig{
		ProjectTypes: map[string]ProjectTypeConfig{
			"web_app":      {Name: "Web Application", BasePrice: 12000},
			"mobile_app":   {Name: "Mobile Application", BasePrice: 15000},
			"data_project": {Name: "Data Project", BasePrice: 10000},
			"automation":   {Name: "Automation", BasePrice: 8000},
			"ai_app":       {Name: "AI Application", BasePrice: 20000},
		},
		ScopeMultipliers: map[string]ScopeConfig{
			"small":  {Factor: 0.8, Label: "Small"},
			"medium": {Factor: 1.0, Label: "Medium"},
			"large":  {Factor: 1.5, Label: "Large"},
		},
		UrgencyAdjustments: map[string]UrgencyConfig{
			"low":    {Percentage: -0.10, Label: "Low"},
			"normal": {Percentage: 0.0, Label: "Normal"},
			"high":   {Percentage: 0.30, Label: "High"},
		},
		IntegrationCost: IntegrationCostConfig{
			Enabled:    true,
			BaseAmount: 1000,
		},
		TeamSizeInference: map[string]int{
			"small":   2,
			"medium":  4,
			"large":   6,
			"default": 3,
		},
	}
}
