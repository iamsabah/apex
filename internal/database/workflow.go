// Package database establishes a connection with PostgreSQL
// database and provides other functionalities required for
// storing and retrieving data for the application services
package database

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

// CreateWorkflowRequest the body required to create a new
// workflow
type CreateWorkflowRequest struct {
	Name  string            `json:"name"`
	Steps []StepsDefinition `json:"steps"`
}

// CreateWorkflowResponse the response returned to the clients
type CreateWorkflowResponse struct {
	WorkflowID uuid.UUID `json:"workflow_id"`
}

// StepsDefinition defines the steps payload
type StepsDefinition struct {
	Payload      json.RawMessage `json:"payload"`
	Dependencies string          `json:"dependencies"`
}

// CreateWorkflowWithSteps creates a new workflow and its
// corresponding steps
func (s *Store) CreateWorkflowWithSteps(ctx context.Context, name string, steps []StepsDefinition) (uuid.UUID, error) {
	var workflowID uuid.UUID

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	if err := tx.QueryRow(
		ctx,
		"INSERT INTO workflows (name, status) VALUES ($1, $2) RETURNING id",
		name,
		"pending",
	).Scan(&workflowID); err != nil {
		return uuid.Nil, err
	}

	for _, step := range steps {
		if _, err := tx.Exec(
			ctx,
			"INSERT INTO steps (workflow_id, payload, dependencies) VALUES ($1, $2, $3)",
			workflowID,
			step.Payload,
			step.Dependencies,
		); err != nil {
			return uuid.Nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}

	return workflowID, nil
}

// StepRecord contains data pulled out from database
// for a step
type StepRecord struct {
	ID         uuid.UUID       `json:"id"`
	WorkflowID uuid.UUID       `json:"workflow_id"`
	Payload    json.RawMessage `json:"payload"`
}

// DispatchPendingSteps sets all pending steps to running
func (s *Store) DispatchPendingSteps(ctx context.Context) ([]StepRecord, error) {
	var steps []StepRecord

	query := `
  UPDATE steps SET status = 'running', updated_at = NOW()
  WHERE id IN
  (
  SELECT id from steps
  WHERE status = 'pending'
  ORDER BY created_at ASC
  LIMIT 10
  FOR UPDATE SKIP LOCKED
  )
  RETURNING id, workflow_id, payload
  `

	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var step StepRecord
		if err := rows.Scan(
			&step.ID,
			&step.WorkflowID,
			&step.Payload,
		); err != nil {
			return nil, err
		}

		steps = append(steps, step)
	}

	return steps, nil
}

// UpdateStepResult marks step as done
func (s *Store) UpdateStepResult(ctx context.Context, stepID uuid.UUID, status string, result json.RawMessage) error {
	query := `
	UPDATE steps
	SET status = $1, result = $2, updated_at = NOW()
	WHERE id = $3
	`

	if _, err := s.pool.Exec(ctx, query, status, result, stepID); err != nil {
		return err
	}

	return nil
}
