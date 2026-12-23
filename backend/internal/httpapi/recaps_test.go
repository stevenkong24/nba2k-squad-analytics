package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/discord"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
)

func TestRecap(t *testing.T) {
	t.Parallel()
	c := newCourt(t)
	id := c.record(c.input(60, 50))
	c.exec("UPDATE games SET played_at = '2026-12-02T01:00:00Z' WHERE id = $1", id)
	path := "/squads/" + c.squad + "/analytics/sessions/" + id + "/recap?tz=America/Denver"
	got := c.do("GET", path, "", 200)
	if text := got["text"].(string); got["ready"] != false || !strings.HasPrefix(text, "🏀 Tuesday, December 1: 1–0\nW 60–50\n") {
		t.Errorf("recap %v", got)
	}
	if p := c.do("POST", path, `{"text":"x"}`, 409); p["type"] != "invalid_state" {
		t.Errorf("without a webhook %v", p)
	}
	if got := fields(c.do("GET", strings.Replace(path, "Denver", "Nowhere", 1), "", 422)); got != "tz" {
		t.Errorf("a wrong zone: %s", got)
	}

	// A text that is no longer true is refused before anything is sent.
	recaps, err := discord.NewService(reports.NewService(c.pool), "https://discord.com/api/webhooks/1/secret")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	New(Services{Discord: recaps}).ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1"+path, strings.NewReader(`{"text":"old"}`)))
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "revision_conflict") || strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("a changed recap: %d %s", rec.Code, rec.Body)
	}
}
