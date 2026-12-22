package analytics

import (
	"slices"
	"testing"
)

func TestSpread(t *testing.T) {
	quartiles := func(s Spread) []float64 {
		return []float64{*s.Low, *s.LowerQuartile, *s.Median, *s.UpperQuartile, *s.High}
	}
	odd := spreadOf([]float64{30, 10, 20, 15, 25}) // in any order
	if got := quartiles(odd); !slices.Equal(got, []float64{10, 15, 20, 25, 30}) || *odd.Big != 2 || *odd.Poor != 2 || odd.Reliability != Low {
		t.Errorf("odd %v, %d big, %d poor", got, *odd.Big, *odd.Poor) // exactly 5 away counts
	}
	even := spreadOf([]float64{1, 2, 3, 4, 5, 6})
	if got := quartiles(even); !slices.Equal(got, []float64{1, 2.25, 3.5, 4.75, 6}) || *even.Big != 0 || *even.Poor != 0 {
		t.Errorf("even %v", got)
	}
	if same := spreadOf([]float64{7, 7, 7, 7, 7}); *same.LowerQuartile != 7 || *same.UpperQuartile != 7 || *same.Big != 0 {
		t.Errorf("equal values %+v", same)
	}
	few := spreadOf([]float64{1, 2, 3, 40})
	if *few.Median != 2.5 || *few.High != 40 || few.LowerQuartile != nil || few.Big != nil || few.Poor != nil || few.Reliability != Insufficient {
		t.Errorf("four games %+v", few)
	}
	if none := spreadOf(nil); none.SampleSize != 0 || none.Median != nil || none.Low != nil {
		t.Errorf("no games %+v", none)
	}
}

func TestConsistencyLeavesOutWhatIsMissing(t *testing.T) {
	got := ConsistencyOf(season())
	if len(got) != 3 {
		t.Fatalf("players %+v", got)
	}
	for _, c := range got {
		want := map[string]int{"a": 3, "b": 2, "c": 0}[c.PlayerID] // c has a game without points
		if c.Points.SampleSize != want || c.GameScore.SampleSize != 0 {
			t.Errorf("%s: %+v", c.PlayerID, c)
		}
	}
	if got := ConsistencyOf(nil); got == nil || len(got) != 0 {
		t.Errorf("no games %v", got)
	}
}
