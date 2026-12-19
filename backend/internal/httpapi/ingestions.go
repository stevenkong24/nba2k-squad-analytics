package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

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
		status := http.StatusAccepted
		if out.Repeated {
			status = http.StatusOK
		}
		return writeJSON(w, r, status, out)
	}))
	mux.Handle("GET /api/v1/squads/{squad_id}/ingestions", handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		query := r.URL.Query()
		p, err := parsePage(query)
		if err != nil {
			return err
		}
		items, total, err := svc.List(r.Context(), squadID, query.Get("status"), query.Get("kind"), p.Limit, p.Offset)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, newList(items, total, p))
	}))
	// one handles a request about a single ingestion.
	one := func(call func(w http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error)) handler {
		return func(w http.ResponseWriter, r *http.Request) error {
			squadID, err := pathID(r, "squad_id")
			if err != nil {
				return err
			}
			id, err := pathID(r, "id")
			if err != nil {
				return err
			}
			out, err := call(w, r, squadID, id)
			if err != nil {
				return err
			}
			return writeJSON(w, r, http.StatusOK, out)
		}
	}
	const path = "/api/v1/squads/{squad_id}/ingestions/{id}"
	mux.Handle("GET "+path, one(func(_ http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		return svc.Get(r.Context(), squadID, id)
	}))
	mux.Handle("PUT "+path+"/draft", one(func(w http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		in, err := decode[ingestion.DraftUpdate](w, r)
		if err != nil {
			return nil, err
		}
		return svc.SaveDraft(r.Context(), squadID, id, in)
	}))
	mux.Handle("POST "+path+"/confirm", one(func(w http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		in, err := decode[ingestion.Confirmation](w, r)
		if err != nil {
			return nil, err
		}
		return svc.Confirm(r.Context(), squadID, id, in)
	}))
	mux.Handle("POST "+path+"/extractions", one(func(w http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		in, err := decode[ingestion.Retry](w, r)
		if err != nil {
			return nil, err
		}
		return svc.Extract(r.Context(), squadID, id, in)
	}))
	mux.Handle("POST "+path+"/discard", one(func(_ http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		return svc.Discard(r.Context(), squadID, id)
	}))
}
