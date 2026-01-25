package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// FormsConfig holds form configuration
type FormsConfig struct {
	FormFields map[string]FormFieldConfig `yaml:"form_fields"`
	Mappings   FormMappings               `yaml:"mappings"`
}

// FormFieldConfig represents configuration for a form field
type FormFieldConfig struct {
	Label    string   `yaml:"label"`
	Type     string   `yaml:"type"`
	Required bool     `yaml:"required"`
	Options  []string `yaml:"options"`
}

// FormMappings holds all form field mappings
type FormMappings struct {
	ProjectType  map[string]string `yaml:"project_type"`
	Complexity   map[string]string `yaml:"complexity"`
	Timeline     map[string]string `yaml:"timeline"`
	Integrations map[string]bool   `yaml:"integrations"`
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

// MapProjectType maps form project type to API project type
func (fc *FormsConfig) MapProjectType(formValue string) (string, error) {
	mapped, exists := fc.Mappings.ProjectType[formValue]
	if !exists {
		return "", fmt.Errorf("unknown project type: %s", formValue)
	}
	return mapped, nil
}

// MapComplexity maps form complexity to API scope
func (fc *FormsConfig) MapComplexity(formValue string) (string, error) {
	mapped, exists := fc.Mappings.Complexity[formValue]
	if !exists {
		return "", fmt.Errorf("unknown complexity: %s", formValue)
	}
	return mapped, nil
}

// MapTimeline maps form timeline to API urgency
func (fc *FormsConfig) MapTimeline(formValue string) (string, error) {
	mapped, exists := fc.Mappings.Timeline[formValue]
	if !exists {
		return "", fmt.Errorf("unknown timeline: %s", formValue)
	}
	return mapped, nil
}

// MapIntegrations maps form integrations to boolean
func (fc *FormsConfig) MapIntegrations(formValue string) (bool, error) {
	mapped, exists := fc.Mappings.Integrations[formValue]
	if !exists {
		return false, fmt.Errorf("unknown integration value: %s", formValue)
	}
	return mapped, nil
}

// GetDefaultFormsConfig returns hardcoded defaults if config file not found
func GetDefaultFormsConfig() *FormsConfig {
	return &FormsConfig{
		Mappings: FormMappings{
			ProjectType: map[string]string{
				"Internal tool":   "web_app",
				"Automation":      "automation",
				"Data pipeline":   "data_project",
				"AI application":  "ai_app",
				"Dashboard":       "web_app",
			},
			Complexity: map[string]string{
				"Very simple": "small",
				"Simple":      "small",
				"Medium":      "medium",
				"Complex":     "large",
				"Very Complex": "large",
			},
			Timeline: map[string]string{
				"ASAP":              "high",
				"1-2 Weeks":         "high",
				"1 Month":           "normal",
				"1-3 Months":        "low",
				"More than 3 Months": "low",
			},
			Integrations: map[string]bool{
				"Yes": true,
				"No":  false,
			},
		},
	}
}
