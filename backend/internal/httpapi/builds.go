package httpapi

import (
	"net/http"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
)

func registerBuilds(mux *http.ServeMux, svc *builds.Service) {
	mux.Handle("GET /api/v1/editions/{code}/attributes", handler(func(w http.ResponseWriter, r *http.Request) error {
		items, err := svc.Attributes(r.Context(), r.PathValue("code"))
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, newList(items, int64(len(items)), page{Limit: int32(len(items))}))
	}))
	mux.Handle("GET /api/v1/players/{id}/builds", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		p, err := parsePage(r.URL.Query())
		if err != nil {
			return err
		}
		archived, err := includeArchived(r)
		if err != nil {
			return err
		}
		items, total, err := svc.List(r.Context(), id, archived, p.Limit, p.Offset)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, newList(items, total, p))
	}))
	mux.Handle("POST /api/v1/players/{id}/builds", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		in, err := decode[builds.NewBuild](w, r)
		if err != nil {
			return err
		}
		out, err := svc.Create(r.Context(), id, in)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusCreated, out)
	}))
	mux.Handle("GET /api/v1/builds/{id}", handler(func(w http.ResponseWriter, r *http.Request) error {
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
	mux.Handle("PATCH /api/v1/builds/{id}", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		in, err := decode[builds.Changes](w, r)
		if err != nil {
			return err
		}
		out, err := svc.Update(r.Context(), id, in)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
}
