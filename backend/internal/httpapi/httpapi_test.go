package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		code int
		body string
	}{
		"database up":   {nil, http.StatusOK, `"ok"`},
		"database down": {errors.New("refused"), http.StatusServiceUnavailable, `"database_unavailable"`},
	} {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			New(Services{Ping: func(context.Context) error { return tc.err }}).
				ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
			if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.body) {
				t.Fatalf("got %d %s", rec.Code, rec.Body)
			}
		})
	}
}
