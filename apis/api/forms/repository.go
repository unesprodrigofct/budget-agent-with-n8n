package forms

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Repository handles database operations for form submissions
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new forms repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateSubmission saves a form submission to database
func (r *Repository) CreateSubmission(req *CreateFormSubmissionRequest) (*FormSubmission, error) {
	id := uuid.New().String()
	now := time.Now()

	// Convert request to FormAnswers
	answers := req.MapToFormAnswers()

	// Marshal answers to JSON
	answersJSON, err := json.Marshal(answers)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal answers: %w", err)
	}

	// Insert into database
	query := `
		INSERT INTO form_submissions (id, form_id, answers, created_at)
		VALUES (?, ?, ?, ?)
	`

	_, err = r.db.Exec(query, id, "n8n-form", answersJSON, now)
	if err != nil {
		return nil, fmt.Errorf("failed to insert form submission: %w", err)
	}

	return &FormSubmission{
		ID:        id,
		FormID:    "n8n-form",
		Answers:   answersJSON,
		CreatedAt: now,
	}, nil
}

// UpdateEstimatedBudget updates the estimated budget for a submission
func (r *Repository) UpdateEstimatedBudget(id string, budget float64) error {
	query := `UPDATE form_submissions SET estimated_budget = ? WHERE id = ?`
	result, err := r.db.Exec(query, budget, id)
	if err != nil {
		return fmt.Errorf("failed to update estimated budget: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("submission not found: %s", id)
	}

	return nil
}

// GetByID retrieves a form submission by ID
func (r *Repository) GetByID(id string) (*FormSubmission, error) {
	query := `
		SELECT id, form_id, answers, estimated_budget, created_at
		FROM form_submissions
		WHERE id = ?
	`

	row := r.db.QueryRow(query, id)

	var submission FormSubmission
	var estimatedBudget sql.NullFloat64

	err := row.Scan(
		&submission.ID,
		&submission.FormID,
		&submission.Answers,
		&estimatedBudget,
		&submission.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("submission not found: %s", id)
		}
		return nil, fmt.Errorf("failed to query submission: %w", err)
	}

	if estimatedBudget.Valid {
		submission.EstimatedBudget = &estimatedBudget.Float64
	}

	return &submission, nil
}

// ListSubmissions retrieves a paginated list of form submissions
func (r *Repository) ListSubmissions(page, pageSize int) ([]FormSubmission, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	// Get total count
	countQuery := `SELECT COUNT(*) FROM form_submissions`
	var total int
	err := r.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count submissions: %w", err)
	}

	// Get paginated results
	query := `
		SELECT id, form_id, answers, estimated_budget, created_at
		FROM form_submissions
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query submissions: %w", err)
	}
	defer rows.Close()

	var submissions []FormSubmission
	for rows.Next() {
		var submission FormSubmission
		var estimatedBudget sql.NullFloat64

		err := rows.Scan(
			&submission.ID,
			&submission.FormID,
			&submission.Answers,
			&estimatedBudget,
			&submission.CreatedAt,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan submission: %w", err)
		}

		if estimatedBudget.Valid {
			submission.EstimatedBudget = &estimatedBudget.Float64
		}

		submissions = append(submissions, submission)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating submissions: %w", err)
	}

	return submissions, total, nil
}

// DeleteByID deletes a form submission
func (r *Repository) DeleteByID(id string) error {
	query := `DELETE FROM form_submissions WHERE id = ?`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete submission: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("submission not found: %s", id)
	}

	return nil
}
