package config

import (
	"os"
	"path/filepath"
	"strconv"
)

type Config struct {
	Port           int
	Env            string
	DatabaseURL    string
	LogLevel       string
	ConfigDir      string
	PricingConfig  *PricingConfig
	FormsConfig    *FormsConfig
}

func Load() *Config {
	port := 8000
	if p := os.Getenv("PORT"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			port = parsed
		}
	}

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "sqlite:budget.db"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	// Determine config directory
	configDir := os.Getenv("CONFIG_DIR")
	if configDir == "" {
		configDir = filepath.Join("config")
	}

	// Load pricing config
	pricingConfig, err := LoadPricingConfig(configDir)
	if err != nil {
		// Log warning but don't fail - use defaults
		pricingConfig = getDefaultPricingConfig()
	}

	// Load forms config
	formsConfig, err := LoadFormsConfig(configDir)
	if err != nil {
		// Log warning but don't fail - use defaults
		formsConfig = getDefaultFormsConfig()
	}

	return &Config{
		Port:          port,
		Env:           env,
		DatabaseURL:   dbURL,
		LogLevel:      logLevel,
		ConfigDir:     configDir,
		PricingConfig: pricingConfig,
		FormsConfig:   formsConfig,
	}
}

// getDefaultPricingConfig returns hardcoded defaults if config file not found
func getDefaultPricingConfig() *PricingConfig {
	return &PricingConfig{
		ProjectTypes: map[string]ProjectTypeConfig{
			"web_app": {Name: "Web Application", BasePrice: 12000},
			"mobile_app": {Name: "Mobile Application", BasePrice: 15000},
			"data_project": {Name: "Data Project", BasePrice: 10000},
			"automation": {Name: "Automation", BasePrice: 8000},
			"ai_app": {Name: "AI Application", BasePrice: 20000},
		},
		ScopeMultipliers: map[string]ScopeConfig{
			"small": {Factor: 0.8, Label: "Small"},
			"medium": {Factor: 1.0, Label: "Medium"},
			"large": {Factor: 1.5, Label: "Large"},
		},
		UrgencyAdjustments: map[string]UrgencyConfig{
			"low": {Percentage: -0.10, Label: "Low"},
			"normal": {Percentage: 0.0, Label: "Normal"},
			"high": {Percentage: 0.30, Label: "High"},
		},
		IntegrationCost: IntegrationCostConfig{
			Enabled: true,
			BaseAmount: 1000,
		},
		TeamSizeInference: map[string]int{
			"small": 2,
			"medium": 4,
			"large": 6,
			"default": 3,
		},
	}
}

// getDefaultFormsConfig returns hardcoded defaults if config file not found
func getDefaultFormsConfig() *FormsConfig {
	return &FormsConfig{
		Mappings: FormMappings{
			ProjectType: map[string]string{
				"Internal tool": "web_app",
				"Automation": "automation",
				"Data pipeline": "data_project",
				"AI application": "ai_app",
				"Dashboard": "web_app",
			},
			Complexity: map[string]string{
				"Very simple": "small",
				"Simple": "small",
				"Medium": "medium",
				"Complex": "large",
				"Very Complex": "large",
			},
			Timeline: map[string]string{
				"ASAP": "high",
				"1-2 Weeks": "high",
				"1 Month": "normal",
				"1-3 Months": "low",
				"More than 3 Months": "low",
			},
			Integrations: map[string]bool{
				"Yes": true,
				"No": false,
			},
		},
	}
}

