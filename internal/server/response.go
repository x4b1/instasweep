package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/x4b1/instasweep/internal/follows"
	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
)

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("writing response", "error", err)
	}
}

func fail(w http.ResponseWriter, err error) {
	code := http.StatusBadGateway
	switch {
	case errors.Is(err, instagram.ErrAuth):
		code = http.StatusUnauthorized
	case errors.Is(err, job.ErrInvalid), errors.Is(err, follows.ErrAction):
		code = http.StatusBadRequest
	case errors.Is(err, job.ErrRunning):
		code = http.StatusConflict
	}
	slog.Error("request failed", "status", code, "error", err)
	http.Error(w, err.Error(), code)
}
