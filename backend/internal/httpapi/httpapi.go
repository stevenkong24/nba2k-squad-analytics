// Package httpapi is the REST transport layer. It holds no business rules.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/discord"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/ingestion"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/matchups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/players"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
)

// Services are the domain services that the API exposes. Ping reports whether the database is reachable.
type Services struct {
	Ping       func(context.Context) error
	Players    *players.Service
	Squads     *squads.Service
	Builds     *builds.Service
	Uploads    *uploads.Store
	Ingestions *ingestion.Service
	Games      *games.Service
	Matchups   *matchups.Service
	Reports    *reports.Service
	Discord    *discord.Service
}

// routes remembers its patterns, so a test can notice an endpoint that nobody checked.
type routes struct {
	http.ServeMux
	patterns []string
}

// Handle registers a handler.
func (r *routes) Handle(pattern string, h http.Handler) {
	r.patterns = append(r.patterns, pattern)
	r.ServeMux.Handle(pattern, h)
}

// New returns the API handler.
func New(s Services) http.Handler { return observe(sameOrigin(newRoutes(s))) }

func newRoutes(s Services) *routes {
	mux := &routes{}
	mux.Handle("GET /api/v1/health", handler(func(w http.ResponseWriter, r *http.Request) error {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		status, code := "ok", http.StatusOK
		if err := s.Ping(ctx); err != nil {
			slog.ErrorContext(ctx, "database ping failed", "request_id", requestID(ctx), "error", err)
			status, code = "database_unavailable", http.StatusServiceUnavailable
		}
		return writeJSON(w, r, code, map[string]string{"status": status})
	}))
	registerPlayers(mux, s.Players)
	registerSquads(mux, s.Squads)
	registerBuilds(mux, s.Builds)
	registerUploads(mux, s.Uploads)
	registerIngestions(mux, s.Ingestions)
	registerGames(mux, s.Games)
	registerAssignments(mux, s.Matchups)
	registerAnalytics(mux, s.Reports)
	registerOptimiser(mux, s.Reports)
	registerRecaps(mux, s.Discord)
	mux.Handle("/", handler(func(http.ResponseWriter, *http.Request) error {
		return fault.New(fault.NotFound, "No such endpoint")
	}))
	return mux
}
