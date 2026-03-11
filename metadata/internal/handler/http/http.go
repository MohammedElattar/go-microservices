// Package http
package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	controller "movieexample.com/metadata/internal/controller/metadata"
)

type Handler struct {
	ctrl *controller.Controller
}

func New(ctrl *controller.Controller) *Handler {
	return &Handler{ctrl}
}

func (h *Handler) GetMetadata(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")

	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	m, err := h.ctrl.Get(ctx, id)

	if err != nil && errors.Is(err, controller.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "Repository get error for movie %s: %v\n", id, err)
		return
	}

	if err := json.NewEncoder(w).Encode(m); err != nil {
		fmt.Fprintf(w, "could not encode the response %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}
