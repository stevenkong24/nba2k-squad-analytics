package analytics

import (
	"slices"
	"strings"
)

// Place is one member of a lineup: who, with which build, playing where.
type Place struct {
	PlayerID string `json:"player_id"`
	BuildID  string `json:"build_id"`
	Position string `json:"position"`
}

// Lineup is a group of teammates and the games it played together.
type Lineup struct {
	ID      string
	Members []Place
	Games   []*Game
}

// LineupEntry is a lineup, or several with something in common, in a list.
type LineupEntry struct {
	Entry
	Members []Place `json:"members"` // fields that the group ignores are empty
	// Notes about the games behind the numbers.
	GuestGames      int `json:"guest_games"`
	EndedEarlyGames int `json:"ended_early_games"`
}

// Combined lists lineups by what they share: "lineup" for the full identity, "players", "build" or "position". A game
// counts once for each group, even when several lineups of the group played in it.
func Combined(lineups []Lineup, by string, squadWinRate float64) []LineupEntry {
	out := []LineupEntry{}
	for _, g := range groupBy(lineups, func(l Lineup) string { return groupKey(l, by) }) {
		var games []*Game
		seen := map[*Game]bool{}
		for _, l := range g.items {
			for _, game := range l.Games {
				if !seen[game] {
					seen[game] = true
					games = append(games, game)
				}
			}
		}
		e := LineupEntry{Entry: Entry{ID: g.key, Summary: TeamSummary(games, squadWinRate)}, Members: shared(g.items[0], by)}
		e.GuestGames, e.EndedEarlyGames = notes(games)
		out = append(out, e)
	}
	return out
}

func notes(games []*Game) (guest, early int) {
	for _, g := range games {
		if g.Guest {
			guest++
		}
		if g.EndedEarly {
			early++
		}
	}
	return guest, early
}

func groupKey(l Lineup, by string) string {
	if by == "lineup" {
		return l.ID
	}
	var parts []string
	for _, m := range shared(l, by) {
		parts = append(parts, m.PlayerID+m.BuildID+m.Position)
	}
	return strings.Join(parts, ",")
}

// shared keeps what members of a group have in common, in an order that does not depend on the lineup.
func shared(l Lineup, by string) []Place {
	out := slices.Clone(l.Members)
	for i := range out {
		switch by {
		case "players":
			out[i] = Place{PlayerID: out[i].PlayerID}
		case "build":
			out[i] = Place{BuildID: out[i].BuildID}
		case "position":
			out[i] = Place{Position: out[i].Position}
		}
	}
	slices.SortFunc(out, func(a, b Place) int {
		order := func(p Place) int { return slices.Index([]string{"PG", "SG", "SF", "PF", "C"}, p.Position) }
		if d := order(a) - order(b); d != 0 {
			return d
		}
		return strings.Compare(a.PlayerID+a.BuildID, b.PlayerID+b.BuildID)
	})
	return out
}

// RankLineups ranks entries like Rank and keeps their members.
func RankLineups(entries []LineupEntry, key string, minGames int) []LineupEntry {
	plain, at := make([]Entry, len(entries)), map[string]LineupEntry{}
	for i, e := range entries {
		plain[i], at[e.ID] = e.Entry, e
	}
	out := make([]LineupEntry, 0, len(entries))
	for _, e := range Rank(plain, key, minGames) {
		l := at[e.ID]
		l.Entry = e
		out = append(out, l)
	}
	return out
}

// LineupMember is what one member did in the games of a lineup.
type LineupMember struct {
	Place
	Summary
}

// MembersOf summarises each member over the games of a lineup.
func MembersOf(l Lineup, squadWinRate float64) []LineupMember {
	out := []LineupMember{}
	for _, p := range shared(l, "lineup") {
		list := Appearances(l.Games, func(m Member) bool { return m.PlayerID == p.PlayerID })
		out = append(out, LineupMember{p, PlayerSummary(list, squadWinRate)})
	}
	return out
}

// Company is who else of the squad played in some games of a lineup. Nobody is an empty list.
type Company struct {
	PlayerIDs []string `json:"player_ids"`
	Record    Record   `json:"record"`
}

// CompanyOf splits the games of a lineup by who else played, so the parts add up to its total.
func CompanyOf(l Lineup, squadWinRate float64) []Company {
	others := func(g *Game) []string {
		ids := []string{}
		for _, m := range g.Members {
			if !slices.ContainsFunc(l.Members, func(p Place) bool { return p.PlayerID == m.PlayerID }) {
				ids = append(ids, m.PlayerID)
			}
		}
		slices.Sort(ids)
		return ids
	}
	out := []Company{}
	for _, g := range groupBy(l.Games, func(g *Game) string { return strings.Join(others(g), ",") }) {
		out = append(out, Company{others(g.items[0]), recordOf(g.items, squadWinRate)})
	}
	return out
}
