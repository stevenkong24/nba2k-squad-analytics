package httpapi

import (
	"net/http"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/discord"
)

func registerRecaps(mux *routes, svc *discord.Service) {
	const path = " /api/v1/squads/{squad_id}/analytics/sessions/{id}/recap"
	mux.Handle("GET"+path, handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		out, err := svc.Recap(r.Context(), squadID, r.PathValue("id"), r.URL.Query().Get("tz"))
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
	mux.Handle("POST"+path, handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		in, err := decode[struct {
			Text string `json:"text"` // as the person saw it
		}](w, r)
		if err != nil {
			return err
		}
		if err := svc.Post(r.Context(), squadID, r.PathValue("id"), r.URL.Query().Get("tz"), in.Text); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
}
