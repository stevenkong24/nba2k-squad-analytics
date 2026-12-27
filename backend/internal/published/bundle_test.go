package published

import (
	"os"
	"strings"
	"testing"
)

// testdata/sealed.bin was made by seal in frontend/src/published/bundle.ts.
func TestOpen(t *testing.T) {
	t.Parallel()
	file, err := os.ReadFile("testdata/sealed.bin")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(file, "correct horse # battery")
	if err != nil {
		t.Fatal(err)
	}
	if b.PublishedAt != "2026-12-26T00:00:00.000Z" || !strings.Contains(string(b.Answers["/squads"]), "Ünïcode") || b.Reports["/r"].Data == nil {
		t.Errorf("got %+v", b)
	}
	if _, err := Open(file, "wrong"); err == nil || !strings.Contains(err.Error(), "password") {
		t.Errorf("wrong password: %v", err)
	}
	file[len(file)-1] ^= 1
	if _, err := Open(file, "correct horse # battery"); err == nil {
		t.Error("a damaged file was opened")
	}
	if _, err := Open([]byte("<html>"), "x"); err == nil {
		t.Error("another file was opened")
	}
}
