package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"resilient-scatter-gather/internal/domain"
	"resilient-scatter-gather/internal/transport/http/dto"
)

type Aggregator interface {
	GetChatSummary(ctx context.Context) (domain.Summary, error)
}

type SummaryHandler struct {
	agg Aggregator
}

func NewSummaryHandler(agg Aggregator) *SummaryHandler {
	return &SummaryHandler{agg: agg}
}

func (h *SummaryHandler) GetChatSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.agg.GetChatSummary(r.Context())
	if err != nil {
		log.Printf("error: %v", err)
		writeJSON(w, http.StatusInternalServerError, dto.ErrorResponse{Error: "internal error"})
		return
	}

	resp := toDTO(summary)
	writeJSON(w, http.StatusOK, resp)
}

func toDTO(s domain.Summary) dto.SummaryResponse {
	resp := dto.SummaryResponse{
		User:        dto.UserDTO{ID: s.User.ID, Name: s.User.Name},
		Permissions: dto.PermDTO{CanView: s.Permissions.CanView},
		Degraded:    s.Degraded,
	}
	if s.Context != nil {
		resp.Context = &dto.VectorDTO{Snippets: s.Context.Snippets}
	}
	return resp
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}
