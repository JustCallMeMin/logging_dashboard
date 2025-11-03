package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"logging_dashboard/internal/models"
	"logging_dashboard/internal/service"
)

type LogHandler struct {
	logService *service.LogService
	streamer   *service.Streamer
}

func NewLogHandler(logService *service.LogService, streamer *service.Streamer) *LogHandler {
	return &LogHandler{
		logService: logService,
		streamer:   streamer,
	}
}

func (h *LogHandler) SubmitLog(w http.ResponseWriter, r *http.Request) {
	var req models.LogEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid_request", "Invalid JSON body")
		return
	}

	resp, err := h.logService.SubmitLog(r.Context(), &req)
	if err != nil {
		if errors.Is(err, models.ErrValidation) {
			h.writeError(w, http.StatusUnprocessableEntity, "validation_error", err.Error())
			return
		}
		h.writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	h.streamer.Broadcast(resp)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *LogHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	timeframe := r.URL.Query().Get("timeframe")
	if timeframe == "" {
		timeframe = "1h"
	}

	serviceFilter := r.URL.Query().Get("service")
	levelFilter := r.URL.Query().Get("level")

	stats, err := h.logService.GetStats(r.Context(), timeframe, serviceFilter, levelFilter)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (h *LogHandler) writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(models.ErrorResponse{
		Error: models.ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

