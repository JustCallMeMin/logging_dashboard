package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc *Service
}

func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) ListPosts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	posts, err := h.svc.ListPosts(ctx)
	writeJSON(w, posts, err)
}

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in CreatePost
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, nil, ErrValidation)
		return
	}
	id, err := h.svc.CreatePost(ctx, in)
	writeJSON(w, map[string]any{"id": id}, err)
}

func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	out, err := h.svc.GetPost(ctx, id)
	writeJSON(w, out, err)
}

func (h *Handler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var in UpdatePost
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, nil, ErrValidation)
		return
	}
	err := h.svc.UpdatePost(ctx, id, in)
	writeJSON(w, map[string]any{"updated": err == nil}, err)
}

func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	err := h.svc.DeletePost(ctx, id)
	writeJSON(w, map[string]any{"deleted": err == nil}, err)
}

func writeJSON(w http.ResponseWriter, v any, err error) {
	status := http.StatusOK
	if err != nil {
		switch err {
		case ErrValidation:
			status = http.StatusUnprocessableEntity
		case ErrNotFound:
			status = http.StatusNotFound
		case ErrConflict:
			status = http.StatusConflict
		default:
			status = http.StatusInternalServerError
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]string{
				"code":    http.StatusText(status),
				"message": err.Error(),
			},
		})
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
