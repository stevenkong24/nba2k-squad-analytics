package analytics

import (
	"fmt"
	"testing"
	"time"
)

// full is a complete line, so it has a Game Score.
func full(pts, reb, ast, tov int) Line {
	return Line{Pts: n(pts), FGM: n(5), FGA: n(10), TPM: n(0), TPA: n(2), FTM: n(0), FTA: n(0), Reb: n(reb), Ast: n(ast), Stl: n(0), Blk: n(0), Tov: n(tov), PF: n(0)}
}

// year is six games of a and b on three evenings: 2–0, 1–1 and 1–1.
func year() []*Game {
	var games []*Game
	add := func(id string, day, hour, ours, theirs int, a, b Line) *Game {
		g := at(&Game{ID: id, Won: ours > theirs, Scored: ours, Conceded: theirs}, day, hour, 0)
		g.Members = []Member{member("a", "a1", "PG", a), member("b", "b1", "C", b)}
		games = append(games, g)
		return g
	}
	add("1", 1, 20, 60, 50, full(20, 2, 8, 4), full(10, 10, 1, 1))
	add("2", 1, 21, 70, 50, full(30, 2, 8, 4), full(10, 10, 1, 1))
	add("3", 3, 20, 55, 50, full(20, 2, 8, 4), full(10, 10, 1, 1))
	add("4", 3, 21, 40, 60, full(4, 2, 8, 4), full(10, 10, 1, 1))
	add("5", 5, 20, 70, 50, full(20, 2, 8, 4), full(10, 10, 1, 1))
	add("6", 5, 21, 45, 50, full(20, 2, 8, 4), Line{Reb: n(10)})
	return games
}

func TestWrappedSquad(t *testing.T) {
	games := year()
	games[2].Periods = []Period{{n(5), n(15)}, {n(10), n(12)}, {n(20), n(13)}, {n(20), n(10)}} // 10, 12 and 5 behind
	games[4].Periods = []Period{{n(1), n(40)}, {n(10), n(5)}, {n(20), n(5)}, {n(20), n(5)}}    // does not add up
	pair := Lineup{ID: "ab", Members: make([]Place, 2), Games: games}
	late := at(finished("late", 1, 0), 15, 16, 0)
	before := at(finished("before", 0, 1), 15, 15, 59)
	got := WrappedOf(append(games, before, late, &Game{ID: "undated", Won: true, Scored: 99}), []Lineup{pair}, SeasonEnd)
	s := got.Squad
	if got.Undated != 1 || s.Games != 7 || s.Wins != 4 || s.Losses != 3 || s.Sessions != 4 {
		t.Fatalf("squad %+v", s)
	}
	if len(s.BiggestWin) != 2 || s.BiggestWin[0].GameID != "2" || s.BiggestWin[1].GameID != "5" || len(s.HeaviestLoss) != 1 || s.HeaviestLoss[0].GameID != "4" {
		t.Errorf("win %+v loss %+v", s.BiggestWin, s.HeaviestLoss)
	}
	if len(s.Comebacks) != 1 || s.Comebacks[0].GameID != "3" || s.Comebacks[0].Deficit != 12 || s.Comebacks[0].After != 2 {
		t.Errorf("comebacks %+v", s.Comebacks)
	}
	if len(s.BestSessions) != 1 || s.BestSessions[0].ID != "1" {
		t.Errorf("sessions %+v", s.BestSessions)
	}
	if *s.TotalPoints != 164 || len(s.Points) != 2 || s.Points[0] != (PointsPart{"a", 114, 0}) || s.Points[1] != (PointsPart{"b", 50, 1}) {
		t.Errorf("points %v %+v", *s.TotalPoints, s.Points)
	}
	if len(s.Lineups) != 1 || s.Lineups[0].Games != 6 || s.Lineups[0].Wins != 4 {
		t.Errorf("lineups %+v", s.Lineups)
	}
	if w := winners(s.Awards); w["scorer"] != "a 19.0/6 " || w["improved"] != "" {
		t.Errorf("awards %v", w)
	}
}

func TestWrappedPlayers(t *testing.T) {
	games := year()
	games[5].Members[0].BuildID = "a2"
	got := WrappedOf(games, nil, SeasonEnd).Players
	if len(got) != 2 {
		t.Fatalf("players %+v", got)
	}
	a, b := got[0], got[1]
	if a.Games != 6 || a.Wins != 4 || a.Losses != 2 || *a.Totals[0].Total != 114 || b.Totals[0].Missing != 1 {
		t.Errorf("a %+v b %+v", a, b)
	}
	if len(a.Best) != 1 || a.Best[0].GameID != "2" || len(a.Worst) != 1 || a.Worst[0].GameID != "4" {
		t.Errorf("best %+v worst %+v", a.Best, a.Worst)
	}
	if len(b.Best) != 5 || len(b.Worst) != 0 { // the same line in every complete game
		t.Errorf("best %d worst %d", len(b.Best), len(b.Worst))
	}
	if len(a.Builds) != 1 || a.Builds[0] != (BuildGames{"a1", 5, 4}) {
		t.Errorf("builds %+v", a.Builds)
	}
	check(t, "points", b.Averages["points"], 10, 5)
	if _, ok := a.Averages["matchup_plus_minus"]; ok { // never recorded
		t.Error("an average without games")
	}
	held := func(p PlayerStory) (out string) {
		for _, r := range p.Records {
			out += fmt.Sprintf("%s %.0f %v;", r.Key, r.Value, r.Shared)
		}
		return out
	}
	if got := held(b); got != "rebounds 10 false;fgm 5 true;fg_pct 0 true;" { // and no record of 0 steals
		t.Errorf("records of b: %s", got)
	}
}

func TestTitles(t *testing.T) {
	titles := func(games []*Game) string {
		out := ""
		for _, x := range titlesOf(games) {
			out += fmt.Sprintf("%s %s %.1f/%.1f;", x.PlayerID, x.Key, x.Value, x.Average)
		}
		return out
	}
	// a stands out most in assists, and b in rebounds.
	if got := titles(year()); got != "a assists 8.0/4.8;b rebounds 10.0/6.0;" {
		t.Error(got)
	}
	if got := titles(year()[:4]); got != "" {
		t.Errorf("four games are too few: %s", got)
	}
	// Two players who do the same have no edge, and only one of them can be the glue.
	var games []*Game
	for i := range 5 {
		games = append(games, &Game{ID: fmt.Sprint(i), Members: []Member{member("a", "", "", full(10, 1, 1, 1)), member("b", "", "", full(10, 1, 1, 1))}})
	}
	if got := titles(games); got != "a glue 5.0/0.0;" {
		t.Error(got)
	}
	if titlesOf(nil) == nil {
		t.Error("no games give no list")
	}
}

func TestWrappedWithoutGames(t *testing.T) {
	got := WrappedOf([]*Game{at(finished("next", 1, 0), 20, 1, 0)}, nil, SeasonEnd)
	s := got.Squad
	if s.Games != 0 || s.TotalPoints != nil || s.BiggestWin == nil || s.HeaviestLoss == nil || s.Comebacks == nil || s.BestSessions == nil || s.Lineups == nil ||
		s.Awards == nil || s.Titles == nil || s.Points == nil || got.Players == nil {
		t.Errorf("%+v", got)
	}
	if want := time.Date(2027, 1, 15, 9, 0, 0, 0, time.FixedZone("MST", -7*3600)); !SeasonEnd.Equal(want) {
		t.Errorf("the season ends %v", SeasonEnd)
	}
}
