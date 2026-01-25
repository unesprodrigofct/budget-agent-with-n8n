# Configuration and Constants Specification

## Overview

This specification defines how configuration and hardcoded constants should be managed across the Budget Platform API. All magic numbers, prices, and business rules must be externalized to configuration files.

## Problem Statement

**Current Issues:**
- ❌ Base prices hardcoded in `budget/service.go`
- ❌ Scope multipliers hardcoded in `budget/service.go`
- ❌ Urgency percentages hardcoded in `budget/service.go`
- ❌ Integration cost hardcoded ($1,000)
- ❌ Team size inference hardcoded in `forms/transformer.go`
- ❌ Form field mappings hardcoded in `forms/transformer.go`
- ❌ Validation error messages hardcoded everywhere

**Why This Matters:**
- 🔒 Difficult to change business rules without code changes
- 🐛 Easy to introduce bugs when updating hardcoded values
- 📊 No single source of truth for business logic
- 🚀 Harder to support multiple pricing tiers/strategies
- 🔄 Cannot A/B test different configurations

## Solution: Centralized Configuration

### 1. Configuration File Structure

**File: `config/pricing.yaml`**

```yaml
# Pricing configuration for budget estimation

project_types:
  web_app:
    name: "Web Application"
    base_price: 12000
    description: "Standard web applications (internal tools, dashboards)"
  
  mobile_app:
    name: "Mobile Application"
    base_price: 15000
    description: "iOS/Android mobile applications"
  
  data_project:
    name: "Data Project"
    base_price: 10000
    description: "Data pipelines, ETL jobs, analytics"
  
  automation:
    name: "Automation"
    base_price: 8000
    description: "Automation scripts and jobs"
  
  ai_app:
    name: "AI Application"
    base_price: 20000
    description: "Machine learning and AI applications"

scope_multipliers:
  small:
    factor: 0.8
    label: "Small"
    description: "Minimal scope, well-defined requirements"
  
  medium:
    factor: 1.0
    label: "Medium"
    description: "Standard scope with typical complexity"
  
  large:
    factor: 1.5
    label: "Large"
    description: "Large scope, high complexity"

urgency_adjustments:
  low:
    percentage: -0.10
    label: "Low"
    min_days: 91
    description: "More than 3 months available"
  
  normal:
    percentage: 0.0
    label: "Normal"
    min_days: 31
    description: "1-3 months available"
  
  high:
    percentage: 0.30
    label: "High"
    max_days: 14
    description: "ASAP or 1-2 weeks"

integration_cost:
  enabled: true
  base_amount: 1000
  description: "Fixed cost per project with integrations"

team_size_inference:
  small: 2
  medium: 4
  large: 6
  default: 3
```

**File: `config/forms.yaml`**

```yaml
# Form configuration and mappings

form_fields:
  name:
    label: "What is your name"
    type: "text"
    required: true
  
  email:
    label: "What is your email address"
    type: "email"
    required: true
  
  project_type:
    label: "What type of project do you want to build"
    type: "dropdown"
    required: true
    options:
      - "Internal tool"
      - "Automation"
      - "Data pipeline"
      - "AI application"
      - "Dashboard"
  
  complexity:
    label: "How complex is the project"
    type: "dropdown"
    required: true
    options:
      - "Very simple"
      - "Simple"
      - "Medium"
      - "Complex"
      - "Very Complex"
  
  requirements:
    label: "Do you already have clear requirements defined"
    type: "dropdown"
    required: true
    options:
      - "Yes"
      - "Partially"
      - "No, I need help defining them"
  
  timeline:
    label: "Desired timeline for delivery"
    type: "dropdown"
    required: true
    options:
      - "ASAP"
      - "1-2 Weeks"
      - "1 Month"
      - "1-3 Months"
      - "More than 3 Months"
  
  integrations:
    label: "Will this project need integrations with other systems?"
    type: "dropdown"
    required: true
    options:
      - "Yes"
      - "No"
  
  notes:
    label: "Any additional notes or constraints"
    type: "text"
    required: true

# Mappings from form values to API values
mappings:
  project_type:
    "Internal tool": "web_app"
    "Automation": "automation"
    "Data pipeline": "data_project"
    "AI application": "ai_app"
    "Dashboard": "web_app"
  
  complexity:
    "Very simple": "small"
    "Simple": "small"
    "Medium": "medium"
    "Complex": "large"
    "Very Complex": "large"
  
  timeline:
    "ASAP": "high"
    "1-2 Weeks": "high"
    "1 Month": "normal"
    "1-3 Months": "low"
    "More than 3 Months": "low"
  
  integrations:
    "Yes": true
    "No": false
```

**File: `config/errors.yaml`**

```yaml
# Error messages and validation rules

validation:
  project_type:
    message: "project_type must be one of: {valid_types}"
    code: "INVALID_PROJECT_TYPE"
  
  project_scope:
    message: "project_scope must be one of: {valid_scopes}"
    code: "INVALID_PROJECT_SCOPE"
  
  urgency:
    message: "urgency must be one of: {valid_urgencies}"
    code: "INVALID_URGENCY"
  
  team_size:
    message: "team_size must be between {min} and {max}"
    code: "INVALID_TEAM_SIZE"
    min: 1
    max: 100

transform_errors:
  project_type_mapping:
    message: "Unable to map project type: {value}"
    code: "PROJECT_TYPE_MAPPING_FAILED"
  
  complexity_mapping:
    message: "Unable to map complexity: {value}"
    code: "COMPLEXITY_MAPPING_FAILED"
  
  timeline_mapping:
    message: "Unable to map timeline: {value}"
    code: "TIMELINE_MAPPING_FAILED"
```

### 2. Configuration Management in Code

**File: `api/config/pricing.go`** (NEW)

```go
package config

import (
    "fmt"
    "os"
    "path/filepath"
    "gopkg.in/yaml.v3"
)

// PricingConfig holds all pricing-related configuration
type PricingConfig struct {
    ProjectTypes map[string]ProjectTypeConfig `yaml:"project_types"`
    ScopeMultipliers map[string]ScopeConfig `yaml:"scope_multipliers"`
    UrgencyAdjustments map[string]UrgencyConfig `yaml:"urgency_adjustments"`
    IntegrationCost IntegrationCostConfig `yaml:"integration_cost"`
    TeamSizeInference map[string]int `yaml:"team_size_inference"`
}

type ProjectTypeConfig struct {
    Name string `yaml:"name"`
    BasePrice float64 `yaml:"base_price"`
    Description string `yaml:"description"`
}

type ScopeConfig struct {
    Factor float64 `yaml:"factor"`
    Label string `yaml:"label"`
    Description string `yaml:"description"`
}

type UrgencyConfig struct {
    Percentage float64 `yaml:"percentage"`
    Label string `yaml:"label"`
    MinDays int `yaml:"min_days"`
    Description string `yaml:"description"`
}

type IntegrationCostConfig struct {
    Enabled bool `yaml:"enabled"`
    BaseAmount float64 `yaml:"base_amount"`
    Description string `yaml:"description"`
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
```

**File: `api/config/forms.go`** (NEW)

```go
package config

// FormsConfig holds form configuration
type FormsConfig struct {
    FormFields map[string]FormFieldConfig `yaml:"form_fields"`
    Mappings FormMappings `yaml:"mappings"`
}

type FormFieldConfig struct {
    Label string `yaml:"label"`
    Type string `yaml:"type"`
    Required bool `yaml:"required"`
    Options []string `yaml:"options"`
}

type FormMappings struct {
    ProjectType map[string]string `yaml:"project_type"`
    Complexity map[string]string `yaml:"complexity"`
    Timeline map[string]string `yaml:"timeline"`
    Integrations map[string]bool `yaml:"integrations"`
}

// LoadFormsConfig loads forms configuration from YAML file
func LoadFormsConfig(configDir string) (*FormsConfig, error) {
    configPath := filepath.Join(configDir, "forms.yaml")
    
    data, err := os.ReadFile(configPath)
    if err != nil {
        return nil, fmt.Errorf("failed to read forms config: %w", err)
    }
    
    var config FormsConfig
    if err := yaml.Unmarshal(data, &config); err != nil {
        return nil, fmt.Errorf("failed to parse forms config: %w", err)
    }
    
    return &config, nil
}
```

### 3. Usage in Services

**Budget Service (Updated)**

```go
// Before: Hardcoded
basePrices := map[string]float64{
    "web_app":      12000,
    "mobile_app":   15000,
    "data_project": 10000,
    "automation":   8000,
    "ai_app":       20000,
}
basePrice := basePrices[req.ProjectType]

// After: Configuration-driven
type Service struct {
    pricingConfig *config.PricingConfig
}

func (s *Service) Calculate(req *EstimateRequest) (*EstimateResponse, error) {
    basePrice, err := s.pricingConfig.GetBasePrice(req.ProjectType)
    if err != nil {
        return nil, err
    }
    
    scopeMultiplier, err := s.pricingConfig.GetScopeMultiplier(req.ProjectScope)
    if err != nil {
        return nil, err
    }
    
    // ... rest of calculation
}
```

**Forms Transformer (Updated)**

```go
// Before: Hardcoded
func mapProjectType(formValue string) string {
    switch formValue {
    case "Internal tool":
        return "web_app"
    // ...
    }
}

// After: Configuration-driven
func (t *Transformer) MapProjectType(formValue string) (string, error) {
    mapped, exists := t.formsConfig.Mappings.ProjectType[formValue]
    if !exists {
        return "", fmt.Errorf("unknown project type: %s", formValue)
    }
    return mapped, nil
}
```

## Implementation Plan

### Phase 1: Create Configuration Files
- [ ] Create `config/pricing.yaml` with all pricing data
- [ ] Create `config/forms.yaml` with all form mappings
- [ ] Create `config/errors.yaml` with error messages

### Phase 2: Implement Configuration Loading
- [ ] Create `api/config/pricing.go` with PricingConfig struct
- [ ] Create `api/config/forms.go` with FormsConfig struct
- [ ] Create `api/config/loader.go` to load all configs on startup

### Phase 3: Refactor Budget Service
- [ ] Inject PricingConfig into Service
- [ ] Replace hardcoded maps with config calls
- [ ] Update validation to use config data
- [ ] Update error messages to use config

### Phase 4: Refactor Forms Service
- [ ] Inject FormsConfig into Transformer
- [ ] Replace hardcoded mappings with config calls
- [ ] Update validation to use config data

### Phase 5: Update Tests
- [ ] Update budget service tests
- [ ] Update forms transformer tests
- [ ] Add configuration loading tests

## Benefits

✅ **Single Source of Truth**: All business logic in one place
✅ **Easy Updates**: Change prices without code changes
✅ **Better Testing**: Can use different configs for tests
✅ **Operational Flexibility**: Can apply different strategies per deployment
✅ **Documentation**: Config files are self-documenting
✅ **Maintainability**: Easier to understand and modify
✅ **Auditability**: Track changes to pricing over time

## File Structure

```
apis/
├── config/
│   ├── pricing.yaml         # NEW: Pricing configuration
│   ├── forms.yaml           # NEW: Forms configuration
│   ├── errors.yaml          # NEW: Error messages
│   ├── config.go            # EXISTING: Main config
│   ├── pricing.go           # NEW: Pricing config loader
│   ├── forms.go             # NEW: Forms config loader
│   └── loader.go            # NEW: Central loader
├── api/
│   ├── budget/
│   │   ├── models.go        # UPDATED: Use config in validation
│   │   ├── service.go       # UPDATED: Inject config, use it
│   │   └── service_test.go  # UPDATED: Use test config
│   └── forms/
│       ├── transformer.go   # UPDATED: Use config mappings
│       └── transformer_test.go
```

## Backwards Compatibility

This change is backwards compatible:
- Environment variables override config files
- Sensible defaults in code if config not found
- Gradual migration path (update one service at a time)

## Success Criteria

✅ All hardcoded constants removed from code
✅ Configuration files are YAML (human-readable)
✅ Services are instantiated with config dependency
✅ All tests pass with test configuration
✅ Error messages come from config, not hardcoded
✅ Can change pricing without touching code
