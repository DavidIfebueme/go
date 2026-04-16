package classify

import (
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if r.URL.Path != "/api/classify" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	values, exists := r.URL.Query()["name"]
	if !exists || len(values) == 0 {
		writeError(w, http.StatusBadRequest, "Missing or empty name parameter")
		return
	}

	if len(values) != 1 {
		writeError(w, http.StatusUnprocessableEntity, "name is not a string")
		return
	}

	name := strings.TrimSpace(values[0])
	if name == "" {
		writeError(w, http.StatusBadRequest, "Missing or empty name parameter")
		return
	}

	data, err := h.service.Classify(r.Context(), name)
	if err != nil {
		writeError(w, err.Code, err.Message)
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(successResponse{Status: "success", Data: data})
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(errorResponse{Status: "error", Message: msg})
}
