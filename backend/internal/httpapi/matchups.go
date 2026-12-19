package httpapi

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/matchups"
)

func registerAssignments(mux *http.ServeMux, svc *matchups.Service) {
	const path = "/api/v1/squads/{squad_id}/games/{id}/assignments"
	mux.Handle("GET "+path, squadItem(func(_ http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		return svc.Get(r.Context(), squadID, id)
	}))
	mux.Handle("PUT "+path, squadItem(func(w http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		in, err := decode[matchups.Update](w, r)
		if err != nil {
			return nil, err
		}
		return svc.Replace(r.Context(), squadID, id, in)
	}))
}
