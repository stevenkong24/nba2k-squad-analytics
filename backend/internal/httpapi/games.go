package httpapi

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
)

func registerGames(mux *http.ServeMux, svc *games.Service) {
	mux.Handle("GET /api/v1/squads/{squad_id}/games", handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		query := r.URL.Query()
		p, err := parsePage(query)
		if err != nil {
			return err
		}
		f, err := gameFilter(query)
		if err != nil {
			return err
		}
		items, total, err := svc.List(r.Context(), squadID, f, p.Limit, p.Offset)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, newList(items, total, p))
	}))
	const path = "/api/v1/squads/{squad_id}/games/{id}"
	mux.Handle("GET "+path, squadItem(func(_ http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		return svc.Get(r.Context(), squadID, id)
	}))
	mux.Handle("PUT "+path, squadItem(func(w http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		in, err := decode[games.Correction](w, r)
		if err != nil {
			return nil, err
		}
		return svc.Correct(r.Context(), squadID, id, in)
	}))
	mux.Handle("POST "+path+"/void", squadItem(func(w http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		in, err := decode[games.Reason](w, r)
		if err != nil {
			return nil, err
		}
		return svc.Void(r.Context(), squadID, id, in)
	}))
	mux.Handle("POST "+path+"/restore", squadItem(func(w http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		in, err := decode[games.Reason](w, r)
		if err != nil {
			return nil, err
		}
		return svc.Restore(r.Context(), squadID, id, in)
	}))
	mux.Handle("GET "+path+"/history", squadItem(func(_ http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error) {
		items, err := svc.History(r.Context(), squadID, id)
		if err != nil {
			return nil, err
		}
		return newList(items, int64(len(items)), page{Limit: int32(len(items))}), nil
	}))
}

func gameFilter(q url.Values) (f games.Filter, err error) {
	var bad []fault.Field
	text := func(name string) *string {
		if v := q.Get(name); v != "" {
			return &v
		}
		return nil
	}
	id := func(name string) (id pgtype.UUID) {
		if v := q.Get(name); v != "" && id.Scan(v) != nil {
			bad = append(bad, fault.Field{Field: name, Code: "not_an_id", Message: "Must be an ID"})
		}
		return id
	}
	f = games.Filter{Edition: text("edition"), Result: text("result"), Position: text("position"), PlayerID: id("player_id"), BuildID: id("build_id")}
	if v := q.Get("include_voided"); v != "" {
		if f.IncludeVoided, err = strconv.ParseBool(v); err != nil {
			bad = append(bad, fault.Field{Field: "include_voided", Code: "not_boolean", Message: "Must be true or false"})
		}
	}
	if bad != nil {
		return f, fault.Invalid(bad...)
	}
	return f, nil
}

// squadItem handles a request about one record of a squad.
func squadItem(call func(w http.ResponseWriter, r *http.Request, squadID, id pgtype.UUID) (any, error)) handler {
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
