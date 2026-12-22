package analytics

import "testing"

func TestCareers(t *testing.T) {
	game := func(points int, rebounds *int) *Game {
		return scored(1, 0, member("a", "", "PG", Line{Pts: n(points), Reb: rebounds}))
	}
	got := CareersOf([]*Game{game(200, n(9)), game(50, nil)})
	if len(got) != 1 || got[0].Games != 2 || len(got[0].Totals) != len(careerStats) {
		t.Fatalf("careers %+v", got)
	}
	points, rebounds, assists := got[0].Totals[0], got[0].Totals[1], got[0].Totals[2]
	if *points.Total != 250 || points.Next != 500 || points.Remaining != 250 || points.Missing != 0 { // exactly on a milestone
		t.Errorf("points %+v", points)
	}
	if *rebounds.Total != 9 || rebounds.Next != 100 || rebounds.Remaining != 91 || rebounds.Missing != 1 {
		t.Errorf("rebounds %+v", rebounds)
	}
	if assists.Total != nil || assists.Missing != 2 {
		t.Errorf("assists %+v", assists)
	}
	if got := CareersOf(nil); got == nil || len(got) != 0 {
		t.Errorf("no games %+v", got)
	}
}
