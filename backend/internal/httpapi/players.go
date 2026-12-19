package httpapi

import (
	"net/http"
	"strconv"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/players"
)

func registerPlayers(mux *http.ServeMux, svc *players.Service) {
	mux.Handle("GET /api/v1/players", handler(func(w http.ResponseWriter, r *http.Request) error {
		p, err := parsePage(r.URL.Query())
		if err != nil {
			return err
		}
		archived := false
		if v := r.URL.Query().Get("include_archived"); v != "" {
			if archived, err = strconv.ParseBool(v); err != nil {
				return fault.Invalid(fault.Field{Field: "include_archived", Code: "not_boolean", Message: "Must be true or false"})
			}
		}
		items, total, err := svc.List(r.Context(), archived, p.Limit, p.Offset)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, newList(items, total, p))
	}))
	mux.Handle("POST /api/v1/players", handler(func(w http.ResponseWriter, r *http.Request) error {
		in, err := decode[players.NewPlayer](w, r)
		if err != nil {
			return err
		}
		out, err := svc.Create(r.Context(), in)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusCreated, out)
	}))
	mux.Handle("GET /api/v1/players/{id}", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		out, err := svc.Get(r.Context(), id)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
	mux.Handle("PATCH /api/v1/players/{id}", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		in, err := decode[players.Changes](w, r)
		if err != nil {
			return err
		}
		out, err := svc.Update(r.Context(), id, in)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
	mux.Handle("POST /api/v1/players/{id}/gamertags", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		in, err := decode[players.NewGamertag](w, r)
		if err != nil {
			return err
		}
		out, err := svc.SetGamertag(r.Context(), id, in)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
}
