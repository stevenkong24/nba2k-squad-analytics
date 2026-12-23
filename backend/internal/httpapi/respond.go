package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

// statusOf is the only place that maps domain errors to HTTP.
var statusOf = map[fault.Kind]int{
	fault.Malformed:        http.StatusBadRequest,
	fault.CrossOrigin:      http.StatusForbidden,
	fault.NotFound:         http.StatusNotFound,
	fault.RevisionConflict: http.StatusConflict,
	fault.GamertagTaken:    http.StatusConflict,
	fault.NicknameTaken:    http.StatusConflict,
	fault.DuplicateGame:    http.StatusConflict,
	fault.InvalidState:     http.StatusConflict,
	fault.TooLarge:         http.StatusRequestEntityTooLarge,
	fault.UnsupportedImage: http.StatusUnsupportedMediaType,
	fault.Validation:       http.StatusUnprocessableEntity,
	fault.Unacknowledged:   http.StatusUnprocessableEntity,
	fault.DiscordFailed:    http.StatusBadGateway,
}

type problem struct {
	Type      fault.Kind    `json:"type"`
	Title     string        `json:"title"`
	Status    int           `json:"status"`
	RequestID string        `json:"request_id"`
	Errors    []fault.Field `json:"errors"`
}

// handler is an endpoint. A returned error becomes a problem response, so it must not have written anything yet.
type handler func(http.ResponseWriter, *http.Request) error

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h(w, r); err != nil {
		writeError(w, r, err)
	}
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	p := problem{Type: "internal", Title: "Something went wrong", Status: http.StatusInternalServerError}
	var expected *fault.Error
	if errors.As(err, &expected) && statusOf[expected.Kind] != 0 {
		p.Type, p.Title, p.Status, p.Errors = expected.Kind, expected.Message, statusOf[expected.Kind], expected.Fields
	} else {
		slog.ErrorContext(r.Context(), "request failed", "request_id", requestID(r.Context()), "error", err)
	}
	if p.Errors == nil {
		p.Errors = []fault.Field{}
	}
	p.RequestID = requestID(r.Context())
	write(r.Context(), w, p.Status, "application/problem+json", p)
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) error {
	write(r.Context(), w, status, "application/json", body)
	return nil
}

func write(ctx context.Context, w http.ResponseWriter, status int, contentType string, body any) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.WarnContext(ctx, "response not delivered", "request_id", requestID(ctx), "error", err)
	}
}
