// Package queue define the orchestrator engine and
// a caching client
package queue

import "context"

// Queue define the engine responsibilities
type Queue interface {
	Push(ctx context.Context, queue string, payload []byte) error
	BPop(ctx context.Context, queue string) ([]byte, error)
	Close() error
}
