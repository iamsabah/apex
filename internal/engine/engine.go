package engine

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/yousifsabah0/apex/internal/database"
	"github.com/yousifsabah0/apex/internal/queue"
)

type Engine struct {
	store  *database.Store
	client *queue.RedisClient
}

func NewEngine(store *database.Store, client *queue.RedisClient) *Engine {
	return &Engine{
		store:  store,
		client: client,
	}
}

type JobAssignment struct {
	StepID     uuid.UUID       `json:"step_id"`
	WorkflowID uuid.UUID       `json:"workflow_id"`
	Payload    json.RawMessage `json:"payload"`
}

func (e *Engine) Start(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Print("stopping poller")
			return
		case <-ticker.C:
			steps, err := e.store.DispatchPendingSteps(ctx)
			if err != nil {
				log.Print(err)
				continue
			}

			if len(steps) > 0 {
				for _, step := range steps {
					assignment := &JobAssignment{
						StepID:     step.ID,
						WorkflowID: step.WorkflowID,
						Payload:    step.Payload,
					}

					stepByte, err := json.Marshal(assignment)
					if err != nil {
						log.Printf("failed to marshal step %s: %v", step.ID, err)
						continue
					}

					e.client.Push(ctx, "worker_queue", stepByte)
				}
			}
		}
	}
}
