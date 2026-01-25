package budget

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

// Repository handles database operations for budget estimations
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new budget repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// SaveEstimation saves a budget estimation to the database
func (r *Repository) SaveEstimation(projectType, projectScope, urgency string, teamSize int, hasIntegrations bool, estimatedBudget float64) (*EstimationRecord, error) {
	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO budget_estimations (
			id, project_type, project_scope, team_size, urgency, has_integrations, estimated_budget, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.Exec(
		query,
		id,
		projectType,
		projectScope,
		teamSize,
		urgency,
		hasIntegrations,
		estimatedBudget,
		now,
	)

	if err != nil {
		log.Printf("Error saving budget estimation: %v", err)
		return nil, fmt.Errorf("failed to save budget estimation: %w", err)
	}

	return &EstimationRecord{
		ID:                 id,
		ProjectType:        projectType,
		ProjectScope:       projectScope,
		TeamSize:           teamSize,
		Urgency:            urgency,
		HasIntegrations:    hasIntegrations,
		EstimatedBudget:    estimatedBudget,
		CreatedAt:          now,
	}, nil
}

// EstimationRecord represents a saved budget estimation
type EstimationRecord struct {
	ID              string    `json:"id"`
	ProjectType     string    `json:"project_type"`
	ProjectScope    string    `json:"project_scope"`
	TeamSize        int       `json:"team_size"`
	Urgency         string    `json:"urgency"`
	HasIntegrations bool      `json:"has_integrations"`
	EstimatedBudget float64   `json:"estimated_budget"`
	CreatedAt       time.Time `json:"created_at"`
}
