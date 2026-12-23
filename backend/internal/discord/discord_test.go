package discord

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
)

func ptr[T any](v T) *T { return &v }

var names = reports.Names{Players: map[string]string{"a": "Ayo", "b": "Bea```@everyone\nthe Second"}}

func evening() analytics.SessionDetail {
	metric := func(v float64) analytics.Metric { return analytics.Metric{Value: &v} }
	line := func(game, player string, l analytics.Line) analytics.GameLine {
		return analytics.GameLine{PlayerID: player, LogEntry: analytics.LogEntry{Result: analytics.Result{GameID: game}, Line: l}}
	}
	entry := func(place int, player string, value float64) analytics.RecordEntry {
		return analytics.RecordEntry{Place: place, GameID: "g", PlayerID: player, Value: value}
	}
	return analytics.SessionDetail{
		Session: analytics.Session{Start: time.Date(2026, 12, 19, 3, 0, 0, 0, time.UTC), Games: 2, Wins: 1, Losses: 1},
		Results: []analytics.Result{{Won: true, Scored: 72, Conceded: 65}, {Scored: 20, Conceded: 31, EndedEarly: true}},
		Players: []analytics.SessionPlayer{
			{PlayerID: "a", Games: 2, Metrics: analytics.Metrics{"points": metric(24.25), "rebounds": metric(6), "assists": metric(10), "fg_pct": metric(1), "three_pct": metric(0.474),
				"steals": metric(1.5), "blocks": metric(0), "turnovers": metric(10), "efg_pct": metric(1.25), "ts_pct": metric(0.618)}},
			{PlayerID: "b", Games: 1, Metrics: analytics.Metrics{"points": metric(0)}},
		},
		Lines: []analytics.GameLine{
			line("g", "a", analytics.Line{Pts: ptr(38), Reb: ptr(9), Ast: ptr(0), Stl: ptr(2), Blk: ptr(0), Tov: ptr(1), FGM: ptr(15), FGA: ptr(21)}),
			line("g", "b", analytics.Line{Pts: ptr(0), Reb: ptr(1), Ast: ptr(2), Stl: ptr(0), Blk: ptr(0), Tov: ptr(9), FGM: ptr(0), FGA: ptr(7)}),
		},
		Best:  []analytics.RecordEntry{entry(1, "a", 30), entry(1, "a", 30)},
		Worst: []analytics.RecordEntry{entry(1, "b", -9)},
		Awards: []analytics.Award{
			{Key: "player", Winners: []analytics.AwardWinner{{PlayerID: "a", Value: 21.4, Games: 2}, {PlayerID: "b", Value: 21.4, Games: 1}}},
			{Key: "matchup", Winners: []analytics.AwardWinner{{PlayerID: "a", Value: 8.2, Games: 2, Assumed: 1}}},
		},
		Lineups: []analytics.SessionLineup{
			{Members: []analytics.Place{{PlayerID: "b", Position: "C"}}, Games: 1},
			{Members: []analytics.Place{{PlayerID: "a", Position: "PG"}, {PlayerID: "b", Position: "C"}}, Games: 2, Wins: 1},
		},
		Records: []analytics.SessionRecord{
			{Key: "points", Kind: "fame", RecordEntry: entry(1, "a", 38)}, {Key: "points", Kind: "fame", RecordEntry: entry(1, "a", 38)},
			{Key: "rebounds", Kind: "fame", RecordEntry: entry(2, "a", 9)}, {Key: "blocks", Kind: "fame", RecordEntry: entry(1, "b", 0)},
			{Key: "turnovers", Kind: "shame", RecordEntry: entry(1, "b", 9)}, {Key: "fg_pct", Kind: "fame", RecordEntry: entry(1, "a", 0.714)},
		},
	}
}

func TestText(t *testing.T) {
	const want = `🏀 Friday, December 18: 1–1
W 72–65 · L 20–31 (ended early)

Player   G  PTS  REB  AST FG% 3P%
Ayo      2 24.2  6.0 10.0 100  47
Bea'''@… 1  0.0    —    —   —   —

Player    STL  BLK   TO eFG%  TS%
Ayo       1.5  0.0 10.0  125   62
Bea'''@…    —    —    —    —    —

Player         Ayo · 21.4 Game Score
               Bea'''@everyone the Second · 21.4 Game Score
Matchup +/-    Ayo · +8.2 a game (1 of 2 assumed)

Best line      Ayo · 38 pts, 9 reb, 0 ast, 2 stl, 1 TO, 15/21 FG
Toughest line  Bea'''@everyone the Second · 0 pts, 1 reb, 2 ast, 9 TO, 0/7 FG

Main lineup    Ayo PG, Bea'''@everyone the Second C · 1–1
Records        Ayo · 38 points, 1st all-time
               Ayo · 71% FG, 1st all-time`
	zone, err := time.LoadLocation("America/Denver")
	if err != nil {
		t.Fatal(err)
	}
	if got := Text(evening(), names, zone); got != want {
		t.Errorf("got\n%s", got)
	}
}

func TestTextWithoutMuch(t *testing.T) {
	d := analytics.SessionDetail{Session: analytics.Session{Start: time.Date(2026, 12, 19, 3, 0, 0, 0, time.UTC), Losses: 1},
		Results: []analytics.Result{{Scored: 50, Conceded: 60}}}
	if got := Text(d, names, time.UTC); got != "🏀 Saturday, December 19: 0–1\nL 50–60" {
		t.Errorf("got\n%s", got)
	}
}

func TestLongText(t *testing.T) {
	d := evening()
	for i, key := range []string{"rebounds", "assists", "steals"} {
		d.Records = append(d.Records, analytics.SessionRecord{Key: key, Kind: "fame", RecordEntry: analytics.RecordEntry{Place: 1, PlayerID: "a", Value: float64(i + 1)}})
	}
	if got := Text(d, names, time.UTC); !strings.HasSuffix(got, "and 2 more") {
		t.Errorf("records\n%s", got)
	}
	// Enough games to leave no room for the last parts.
	for range 130 {
		d.Results = append(d.Results, d.Results[0])
	}
	got := Text(d, names, time.UTC)
	if n := utf8.RuneCountInString(got); n > longestText || strings.Contains(got, "Records") || !strings.Contains(got, "Best line") || !strings.Contains(got, "W 72–65") {
		t.Errorf("%d characters\n%s", n, got)
	}
	d.Results = append(d.Results, d.Results...)
	if got := Text(d, names, time.UTC); strings.Contains(got, "W 72–65") || !strings.Contains(got, "Toughest line") {
		t.Errorf("got\n%s", got)
	}
	long := reports.Names{Players: map[string]string{"a": strings.Repeat("é", 3000)}}
	if n := utf8.RuneCountInString(Text(d, long, time.UTC)); n > longestText {
		t.Errorf("%d characters with a long name", n)
	}
}

func TestLink(t *testing.T) {
	for _, link := range []string{"http://discord.com/api/webhooks/1/secret", "https://example.com/api/webhooks/1/secret", "https://discord.com.example.com/api/webhooks/1/secret",
		"https://discord.com@example.com/api/webhooks/1/secret", "https://discord.com/channels/secret", `"https://discord.com/api/webhooks/1/secret"`, "https://discord.com/%zz/secret"} {
		if _, err := NewService(nil, link); err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: %v", link, err)
		}
	}
	s, err := NewService(nil, "https://discord.com/api/webhooks/1/secret?thread_id=5")
	if err != nil || s.link != "https://discord.com/api/webhooks/1/secret?thread_id=5&wait=true" {
		t.Errorf("%v %v", s, err)
	}
}

func TestSend(t *testing.T) {
	status := http.StatusOK
	var body map[string]any
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(status)
	}))
	defer server.Close()
	s, err := NewService(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	s.link = server.URL + "/secret"
	if err := s.send(t.Context(), "Hello"); err != nil {
		t.Fatal(err)
	}
	if body["content"] != "```\nHello\n```" || len(body["allowed_mentions"].(map[string]any)["parse"].([]any)) != 0 {
		t.Errorf("sent %v", body)
	}
	fails := func(what, want string) {
		t.Helper()
		before := calls
		err := s.send(t.Context(), "Hello")
		var f *fault.Error
		if !errors.As(err, &f) || f.Kind != fault.DiscordFailed || !strings.Contains(f.Message, want) || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: %v", what, err)
		}
		if calls-before > 1 {
			t.Errorf("%s: sent %d times", what, calls-before)
		}
	}
	for code, want := range map[int]string{302: "refused", 400: "refused", 404: "webhook link", 429: "too many", 500: "may have arrived"} {
		status = code
		fails(http.StatusText(code), want)
	}
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = io.Copy(io.Discard, r.Body) // only then does the server notice that the client left
		<-r.Context().Done()
	}))
	defer slow.Close()
	s.link, s.client.Timeout = slow.URL+"/secret", 50*time.Millisecond
	fails("timeout", "may have arrived")
	server.Close()
	s.link = server.URL + "/secret"
	fails("no connection", "may have arrived")
}
