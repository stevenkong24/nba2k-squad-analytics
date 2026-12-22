package analytics

import "fmt"

// Story says in words how one game went. It only repeats recorded numbers and never says why.
type Story struct {
	Sentences []string `json:"sentences"`
	// Best has the player with the highest Game Score, or several when they share it.
	Best []BestLine `json:"best"`
}

// BestLine is one player's box score in a story.
type BestLine struct {
	PlayerID  string  `json:"player_id"`
	GameScore float64 `json:"game_score"`
	Line      Line    `json:"line"`
}

var ordinals = [quarters]string{"first", "second", "third", "fourth"}

// NewStory tells a game. A sentence is left out when a number for it is missing.
func NewStory(g *Game) Story {
	out := Story{Sentences: []string{}, Best: []BestLine{}}
	for _, m := range g.Members {
		score := GameScore([]Line{m.Line}).Value
		if score == nil || len(out.Best) > 0 && *score < out.Best[0].GameScore {
			continue
		}
		if len(out.Best) > 0 && *score > out.Best[0].GameScore {
			out.Best = out.Best[:0]
		}
		out.Best = append(out.Best, BestLine{m.PlayerID, *score, m.Line})
	}
	say := func(format string, args ...any) { out.Sentences = append(out.Sentences, fmt.Sprintf(format, args...)) }
	if g.EndedEarly {
		say("The game ended early.")
		return out
	}
	if g.periodsConflict() {
		return out
	}
	if ours, theirs, ok := g.scoreAfter(2); ok {
		switch {
		case ours > theirs:
			say("Led %d–%d at half-time.", ours, theirs)
		case ours < theirs:
			say("Trailed %d–%d at half-time.", ours, theirs)
		default:
			say("Level at %d–%d at half-time.", ours, theirs)
		}
	}
	if q, ok := g.swing(); ok {
		ours, theirs, _ := g.period(q)
		result := "won"
		if ours < theirs {
			result = "lost"
		}
		say("The %s quarter was the most one-sided: %s %d–%d.", ordinals[q], result, ours, theirs)
	}
	if ours, theirs, ok := g.scoreAfter(3); ok {
		switch {
		case ours < theirs && g.Won:
			say("Came back from %d down after three quarters.", theirs-ours)
		case ours > theirs && !g.Won:
			say("Lost a lead of %d after three quarters.", ours-theirs)
		}
	}
	if extra := len(g.Periods) - quarters; extra == 1 {
		say("It went to overtime.")
	} else if extra > 1 {
		say("It took %d overtimes.", extra)
	}
	return out
}

// swing finds the quarter with the largest margin. There is none when a quarter is missing, or when two share it.
func (g *Game) swing() (quarter int, ok bool) {
	largest := 0
	for q := range quarters {
		ours, theirs, known := g.period(q)
		if !known {
			return 0, false
		}
		switch margin := max(ours-theirs, theirs-ours); {
		case margin > largest:
			largest, quarter, ok = margin, q, true
		case margin == largest:
			ok = false
		}
	}
	return quarter, ok
}
