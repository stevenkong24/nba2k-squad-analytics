package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/ingestion"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
)

func registerIngestions(mux *http.ServeMux, svc *ingestion.Service) {
	mux.Handle("POST /api/v1/squads/{squad_id}/ingestions", handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		r.Body = http.MaxBytesReader(w, r.Body, ingestion.MaxImages*uploads.MaxBytes+maxJSONBytes)
		if err := r.ParseMultipartForm(uploads.MaxBytes); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				return fault.New(fault.TooLarge, "The images are too large")
			}
			return fault.New(fault.Malformed, "The request body is not a valid multipart form")
		}
		var files []ingestion.File
		for _, h := range r.MultipartForm.File["images"] {
			f, err := h.Open()
			if err != nil {
				return fmt.Errorf("open sent image: %w", err)
			}
			defer func() { _ = f.Close() }()
			files = append(files, ingestion.File{Name: h.Filename, Data: f})
		}
		out, err := svc.Create(r.Context(), squadID, r.PostFormValue("kind"), r.PostFormValue("edition"), files)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusAccepted, out)
	}))
	mux.Handle("GET /api/v1/squads/{squad_id}/ingestions/{id}", handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		out, err := svc.Get(r.Context(), squadID, id)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
}
