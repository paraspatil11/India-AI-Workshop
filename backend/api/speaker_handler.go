package api

import (
	"encoding/json"
	"net/http"

	"appdirect-ai-workshop/models"
	"appdirect-ai-workshop/services"
)

func GetSpeakers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	speakers, err := services.GetAllSpeakers(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.SuccessResponse{
		Message: "Speakers retrieved successfully",
		Data:    speakers,
	})
}

func CreateSpeaker(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var speaker models.Speaker
	if err := json.NewDecoder(r.Body).Decode(&speaker); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if speaker.Name == "" {
		respondError(w, http.StatusBadRequest, "Name is required")
		return
	}

	// Initialize empty arrays if nil
	if speaker.SessionIDs == nil {
		speaker.SessionIDs = []string{}
	}

	result, err := services.CreateSpeaker(r.Context(), speaker)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.SuccessResponse{
		Message: "Speaker created successfully",
		Data:    result,
	})
}

func UpdateSpeaker(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "ID parameter is required")
		return
	}

	var speaker models.Speaker
	if err := json.NewDecoder(r.Body).Decode(&speaker); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	result, err := services.UpdateSpeaker(r.Context(), id, speaker)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.SuccessResponse{
		Message: "Speaker updated successfully",
		Data:    result,
	})
}

func DeleteSpeaker(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "ID parameter is required")
		return
	}

	if err := services.DeleteSpeaker(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.SuccessResponse{
		Message: "Speaker deleted successfully",
	})
}

