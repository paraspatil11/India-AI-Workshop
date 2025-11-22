package api

import (
	"encoding/json"
	"net/http"

	"appdirect-ai-workshop/config"
	"appdirect-ai-workshop/models"
)

func AdminAuthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.AdminAuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Password == config.AppConfig.AdminPassword {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(models.SuccessResponse{
			Message: "Authentication successful",
			Data:    map[string]string{"token": config.AppConfig.AdminPassword},
		})
	} else {
		respondError(w, http.StatusUnauthorized, "Invalid password")
	}
}

