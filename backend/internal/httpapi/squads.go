package httpapi

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
)

type squadInput struct {
	Name string `json:"name"`
}

type memberInput struct {
	PlayerID pgtype.UUID `json:"player_id"`
}

func registerSquads(mux *routes, svc *squads.Service) {
	mux.Handle("GET /api/v1/squads", handler(func(w http.ResponseWriter, r *http.Request) error {
		p, err := parsePage(r.URL.Query())
		if err != nil {
			return err
		}
		items, total, err := svc.List(r.Context(), p.Limit, p.Offset)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, newList(items, total, p))
	}))
	mux.Handle("POST /api/v1/squads", handler(func(w http.ResponseWriter, r *http.Request) error {
		in, err := decode[squadInput](w, r)
		if err != nil {
			return err
		}
		out, err := svc.Create(r.Context(), in.Name)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusCreated, out)
	}))
	mux.Handle("GET /api/v1/squads/{squad_id}", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		out, err := svc.Get(r.Context(), id)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
	mux.Handle("PATCH /api/v1/squads/{squad_id}", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		in, err := decode[squadInput](w, r)
		if err != nil {
			return err
		}
		out, err := svc.Rename(r.Context(), id, in.Name)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
	mux.Handle("GET /api/v1/squads/{squad_id}/members", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		p, err := parsePage(r.URL.Query())
		if err != nil {
			return err
		}
		items, total, err := svc.Members(r.Context(), id, p.Limit, p.Offset)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, newList(items, total, p))
	}))
	mux.Handle("POST /api/v1/squads/{squad_id}/members", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		in, err := decode[memberInput](w, r)
		if err != nil {
			return err
		}
		out, err := svc.AddMember(r.Context(), id, in.PlayerID)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusCreated, out)
	}))
	mux.Handle("DELETE /api/v1/squads/{squad_id}/members/{player_id}", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		playerID, err := pathID(r, "player_id")
		if err != nil {
			return err
		}
		if err := svc.EndMembership(r.Context(), id, playerID); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.Handle("POST /api/v1/squads/{squad_id}/goals", handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		in, err := decode[squads.GoalChanges](w, r)
		if err != nil {
			return err
		}
		out, err := svc.AddGoal(r.Context(), squadID, in)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusCreated, out)
	}))
	mux.Handle("PATCH /api/v1/squads/{squad_id}/goals/{id}", handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		in, err := decode[squads.GoalChanges](w, r)
		if err != nil {
			return err
		}
		out, err := svc.UpdateGoal(r.Context(), squadID, id, in)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
}
