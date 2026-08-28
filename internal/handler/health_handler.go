package handler

import (
	"encoding/json"
	"net/http"
)

// Health returns the current health status of the API.
//
// @Summary Health check
// @Description Returns the current health status of the API
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
