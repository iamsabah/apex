package api

import (
	"net/http"

	"github.com/yousifsabah0/apex/internal/database"
	"github.com/yousifsabah0/apex/internal/queue"
)

type API struct {
	store *database.Store
	cache *queue.RedisClient
}

func NewAPI(store *database.Store, cache *queue.RedisClient) *API {
	return &API{
		store: store,
		cache: cache,
	}
}

func (a *API) Listen(address string) error {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/workflows", a.HandleCreateWorkflow)

	if err := http.ListenAndServe(address, mux); err != nil {
		return err
	}

	return nil
}
