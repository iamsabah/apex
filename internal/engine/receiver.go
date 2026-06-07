package engine

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	"github.com/google/uuid"
)

type JobResult struct {
	StepID uuid.UUID       `json:"step_id"`
	Status string          `json:"status"` // "completed" or "failed"
	Result json.RawMessage `json:"result"`
}

func (e *Engine) StartReceiver(ctx context.Context) {
	for {
		payload, err := e.client.BPop(ctx, "job_results_queue")
		if err != nil {
			if errors.Is(err, context.Canceled) {
				log.Print("Stopping receiver cleanly...")
				return
			}
			log.Printf("Redis pull error: %v", err)
			continue
		}

		var result JobResult
		if err := json.Unmarshal(payload, &result); err != nil {
			log.Printf("Garbage JSON from worker: %v", err)
			continue
		}

		if err := e.store.UpdateStepResult(ctx, result.StepID, result.Status, result.Result); err != nil {
			log.Printf("Failed to save result for step %s: %v", result.StepID, err)
			continue
		}
	}
}
