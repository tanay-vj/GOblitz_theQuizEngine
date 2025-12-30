package api

import (
	"encoding/json"
	"net/http"
	"time"

	"game-project/internal/game"
	"game-project/internal/model"
)

type GameHandler struct {
	engine *game.GameEngine
}

func NewHandler(engine *game.GameEngine) *GameHandler {
	return &GameHandler{engine: engine}
}

func (h *GameHandler) SubmitAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var ans model.Answer
	// Decode the JSON body directly into the struct
	if err := json.NewDecoder(r.Body).Decode(&ans); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Add server-side timestamp
	ans.SubmittedAt = time.Now()

	// Send to the engine (Non-blocking!)
	h.engine.SubmitAnswer(ans)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"received"}`))
}
