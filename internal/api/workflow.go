package api

import (
	"encoding/json"
	"net/http"

	"github.com/yousifsabah0/apex/internal/database"
)

func (a *API) HandleCreateWorkflow(w http.ResponseWriter, r *http.Request) {
	var body *database.CreateWorkflowRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, err := a.store.CreateWorkflowWithSteps(r.Context(), body.Name, body.Steps)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := database.CreateWorkflowResponse{
		WorkflowID: id,
	}

	if err := json.NewEncoder(w).Encode(&response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
