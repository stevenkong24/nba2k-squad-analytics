package scratchdb

import "testing"

func TestOnlyThrowawayDatabasesAreDropped(t *testing.T) {
	const server = "postgres://u:p@127.0.0.1:1/"
	for _, c := range [][2]string{{server + "postgres", "nba2k"}, {server + "postgres", "postgres"}, {server + "nba2k", Benchmark}} {
		if _, err := config(c[0], c[1]); err == nil {
			t.Errorf("%v was accepted", c)
		}
	}
	if _, err := config(server+"postgres", Benchmark); err != nil {
		t.Error(err)
	}
}
