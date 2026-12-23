package httpapi

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
)

func registerAnalytics(mux *routes, svc *reports.Service) {
	const path = "GET /api/v1/squads/{squad_id}/analytics"
	// handle passes the squad, the query and the scope, which every report has.
	handle := func(pattern string, call func(r *http.Request, squadID pgtype.UUID, q url.Values, scope reports.Scope) (reports.Report, error)) {
		mux.Handle(path+pattern, handler(func(w http.ResponseWriter, r *http.Request) error {
			squadID, err := pathID(r, "squad_id")
			if err != nil {
				return err
			}
			q := r.URL.Query()
			scope, err := scopeOf(q)
			if err != nil {
				return err
			}
			out, err := call(r, squadID, q, scope)
			if err != nil {
				return err
			}
			return writeJSON(w, r, http.StatusOK, out)
		}))
	}
	handle("/overview", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Overview(r.Context(), squadID, scope)
	})
	for _, kind := range []string{"player", "build"} {
		handle("/"+kind+"s", func(r *http.Request, squadID pgtype.UUID, q url.Values, scope reports.Scope) (reports.Report, error) {
			o, err := orderOf(q)
			if err != nil {
				return reports.Report{}, err
			}
			return svc.People(r.Context(), squadID, kind, o, scope)
		})
		handle("/"+kind+"s/{id}", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
			return svc.Person(r.Context(), squadID, kind, r.PathValue("id"), scope)
		})
		handle("/"+kind+"s/{id}/games", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
			return svc.Games(r.Context(), squadID, kind, r.PathValue("id"), scope)
		})
		handle("/"+kind+"s/{id}/teammates", func(r *http.Request, squadID pgtype.UUID, q url.Values, scope reports.Scope) (reports.Report, error) {
			return svc.Teammates(r.Context(), squadID, kind, r.PathValue("id"), q.Get("by"), scope)
		})
	}
	handle("/lines", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Lines(r.Context(), squadID, scope)
	})
	handle("/sessions", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Sessions(r.Context(), squadID, scope)
	})
	handle("/wrapped", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Wrapped(r.Context(), squadID, scope)
	})
	handle("/closeness", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Closeness(r.Context(), squadID, scope)
	})
	handle("/session_order", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.SessionOrder(r.Context(), squadID, scope)
	})
	handle("/balance", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Balance(r.Context(), squadID, scope)
	})
	handle("/careers", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Careers(r.Context(), squadID, scope)
	})
	handle("/consistency", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Consistency(r.Context(), squadID, scope)
	})
	handle("/outcomes", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Outcomes(r.Context(), squadID, scope)
	})
	handle("/goals", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Goals(r.Context(), squadID, scope)
	})
	handle("/quarters", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Quarters(r.Context(), squadID, scope)
	})
	handle("/awards", func(r *http.Request, squadID pgtype.UUID, q url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Awards(r.Context(), squadID, q.Get("tz"), scope)
	})
	handle("/sessions/{id}", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Session(r.Context(), squadID, r.PathValue("id"), scope)
	})
	handle("/games/{id}/story", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Story(r.Context(), squadID, r.PathValue("id"), scope)
	})
	handle("/ratings", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Ratings(r.Context(), squadID, scope)
	})
	handle("/compare", func(r *http.Request, squadID pgtype.UUID, q url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Compare(r.Context(), squadID, q.Get("type"), strings.Split(q.Get("ids"), ","), scope)
	})
	handle("/trends", func(r *http.Request, squadID pgtype.UUID, q url.Values, scope reports.Scope) (reports.Report, error) {
		confirmed, err := confirmedOnly(q)
		if err != nil {
			return reports.Report{}, err
		}
		return svc.Trend(r.Context(), squadID, reports.Trend{Subject: q.Get("subject"), ID: q.Get("id"), Metric: q.Get("metric"),
			Bucket: q.Get("bucket"), Zone: q.Get("tz"), ConfirmedOnly: confirmed}, scope)
	})
	lineups := func(group func(url.Values) (string, error)) func(*http.Request, pgtype.UUID, url.Values, reports.Scope) (reports.Report, error) {
		return func(r *http.Request, squadID pgtype.UUID, q url.Values, scope reports.Scope) (reports.Report, error) {
			o, err := orderOf(q)
			if err != nil {
				return reports.Report{}, err
			}
			size := 4
			if v := q.Get("size"); v != "" {
				if size, err = strconv.Atoi(v); err != nil {
					size = 0 // refused with the other wrong sizes
				}
			}
			by, err := group(q)
			if err != nil {
				return reports.Report{}, err
			}
			return svc.Lineups(r.Context(), squadID, reports.LineupSearch{Size: size, Group: by, PlayerID: q.Get("player_id"),
				BuildID: q.Get("build_id"), Position: q.Get("position")}, o, scope)
		}
	}
	handle("/lineups", lineups(func(q url.Values) (string, error) { return oneOf(q, "group", "", "players") }))
	handle("/combinations", lineups(func(q url.Values) (string, error) { return oneOf(q, "by", "build", "position") }))
	handle("/lineups/{id}", func(r *http.Request, squadID pgtype.UUID, _ url.Values, scope reports.Scope) (reports.Report, error) {
		return svc.Lineup(r.Context(), squadID, r.PathValue("id"), scope)
	})
	handle("/matchups", func(r *http.Request, squadID pgtype.UUID, q url.Values, scope reports.Scope) (reports.Report, error) {
		confirmed, err := confirmedOnly(q)
		if err != nil {
			return reports.Report{}, err
		}
		return svc.Matchups(r.Context(), squadID, reports.MatchupSearch{By: q.Get("by"), ConfirmedOnly: confirmed, PlayerID: q.Get("player_id"),
			BuildID: q.Get("build_id"), Position: q.Get("position"), OpponentPosition: q.Get("opponent_position")}, scope)
	})
}

func registerOptimiser(mux *routes, svc *reports.Service) {
	mux.Handle("GET /api/v1/optimiser/setup", handler(func(w http.ResponseWriter, r *http.Request) error {
		return writeJSON(w, r, http.StatusOK, reports.OptimiserSetup())
	}))
	ask(mux, "evaluate", svc.Evaluate)
	ask(mux, "recommend", svc.Recommend)
}

// ask handles a question that is too long for an address. It changes nothing.
func ask[T any](mux *routes, name string, answer func(context.Context, pgtype.UUID, T) (reports.Report, error)) {
	mux.Handle("POST /api/v1/squads/{squad_id}/optimiser/"+name, handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		in, err := decode[T](w, r)
		if err != nil {
			return err
		}
		out, err := answer(r.Context(), squadID, in)
		if err != nil {
			return err
		}
		return writeJSON(w, r, http.StatusOK, out)
	}))
}

// orderOf reads how a ranked list is sorted and paged.
func orderOf(q url.Values) (reports.Order, error) {
	p, err := parsePage(q)
	if err != nil {
		return reports.Order{}, err
	}
	o := reports.Order{Metric: q.Get("metric"), Limit: p.Limit, Offset: p.Offset}
	if v := q.Get("min_games"); v != "" {
		if o.MinGames, err = strconv.Atoi(v); err != nil || o.MinGames < 0 {
			return o, fault.Invalid(fault.Field{Field: "min_games", Code: "out_of_range", Message: "Must be a whole number from 0"})
		}
	}
	return o, nil
}

func oneOf(q url.Values, name string, allowed ...string) (string, error) {
	if v := q.Get(name); slices.Contains(allowed, v) {
		return v, nil
	}
	return "", fault.Invalid(fault.Field{Field: name, Code: "unknown_group", Message: "Must be one of: " + strings.Trim(strings.Join(allowed, ", "), ", ")})
}

func confirmedOnly(q url.Values) (bool, error) {
	switch q.Get("classification") {
	case "":
		return false, nil
	case "confirmed":
		return true, nil
	}
	return false, fault.Invalid(fault.Field{Field: "classification", Code: "unknown_classification", Message: "Can only be confirmed"})
}

// scopeOf reads edition, and from and to as RFC 3339 times. A range starts at from and ends before to.
func scopeOf(q url.Values) (reports.Scope, error) {
	var s reports.Scope
	if v := q.Get("edition"); v != "" {
		s.Edition = &v
	}
	for name, at := range map[string]**time.Time{"from": &s.From, "to": &s.To} {
		if v := q.Get(name); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				return s, fault.Invalid(fault.Field{Field: name, Code: "invalid_time", Message: "Must be a time such as 2026-12-01T00:00:00-05:00"})
			}
			*at = &t
		}
	}
	if s.From != nil && s.To != nil && !s.From.Before(*s.To) {
		return s, fault.Invalid(fault.Field{Field: "to", Code: "before_from", Message: "Must be after from"})
	}
	return s, nil
}
