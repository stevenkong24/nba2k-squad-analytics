package ingestion

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

func picture(t *testing.T, width int) File {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, width, 1))); err != nil {
		t.Fatal(err)
	}
	return File{"a.png", &b}
}

func TestBuildIngestion(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	svc := NewService(e.pool, e.store)

	// The same image twice in one request is one image.
	ing, err := svc.Create(t.Context(), e.squad, "build", "nba2k27", []File{picture(t, 1), picture(t, 2), picture(t, 1)})
	if err != nil {
		t.Fatal(err)
	}
	if ing.Status != "extracting" || len(ing.UploadIDs) != 2 || ing.Extraction.Status != "queued" || ing.Extraction.Payload != nil || ing.Findings != nil {
		t.Errorf("created %+v", ing)
	}

	e.drain(e.fake("partial"))
	if ing, err = svc.Get(t.Context(), e.squad, ing.ID); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range ing.Findings {
		got = append(got, f.Field.Field)
	}
	if ing.Status != "needs_review" || strings.Join(got, ",") != "player_id,weight_lb,overall,attributes.strength" {
		t.Errorf("status %s, findings on %v", ing.Status, got)
	}
	if p, err := vision.Decode[vision.BuildPayload](ing.Extraction.Payload); err != nil || *p.HeightIn.Value != 75 || p.HeightIn.Confidence != vision.High {
		t.Errorf("payload %+v, %v", p, err)
	}

	var other pgtype.UUID
	e.scan(&other, "INSERT INTO squads (name) VALUES ('Other') RETURNING id")
	var f *fault.Error
	if _, err := svc.Get(t.Context(), other, ing.ID); !errors.As(err, &f) || f.Kind != fault.NotFound {
		t.Errorf("another squad read it: %v", err)
	}

	if ing, err = svc.Create(t.Context(), e.squad, "build", "nba2k27", []File{picture(t, 3)}); err != nil {
		t.Fatal(err)
	}
	e.drain(e.fake("refused"))
	if ing, err = svc.Get(t.Context(), e.squad, ing.ID); err != nil || ing.Status != "extraction_failed" || ing.Extraction.Error == nil || ing.Findings != nil {
		t.Errorf("failed extraction: %+v, %v", ing, err)
	}
}

func TestRefusedIngestionLeavesNothing(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	svc := NewService(e.pool, e.store)
	for name, tc := range map[string]struct {
		squad         pgtype.UUID
		kind, edition string
		files         []File
		want          fault.Kind
	}{
		"no squad":     {pgtype.UUID{Valid: true}, "build", "nba2k27", []File{picture(t, 1)}, fault.NotFound},
		"kind":         {e.squad, "video", "nba2k27", []File{picture(t, 1)}, fault.Validation},
		"edition":      {e.squad, "build", "nba2k1", []File{picture(t, 1)}, fault.Validation},
		"no image":     {e.squad, "build", "nba2k27", nil, fault.Validation},
		"too many":     {e.squad, "build", "nba2k27", make([]File, MaxImages+1), fault.Validation},
		"second image": {e.squad, "build", "nba2k27", []File{picture(t, 1), {"b.png", strings.NewReader("no")}}, fault.UnsupportedImage},
	} {
		var f *fault.Error
		if _, err := svc.Create(t.Context(), tc.squad, tc.kind, tc.edition, tc.files); !errors.As(err, &f) || f.Kind != tc.want {
			t.Errorf("%s: got %v", name, err)
		}
	}
	var rows int
	e.scan(&rows, "SELECT (SELECT count(*) FROM ingestions) + (SELECT count(*) FROM uploads) + (SELECT count(*) FROM extractions)")
	if rows != 0 {
		t.Errorf("%d rows were left", rows)
	}
}

func TestRepeatedImagePointsToItsIngestion(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx, svc := t.Context(), NewService(e.pool, e.store)
	first, err := svc.Create(ctx, e.squad, "game", "nba2k27", []File{picture(t, 1), picture(t, 2)})
	if err != nil || first.Repeated || len(first.UploadIDs) != 2 {
		t.Fatalf("got %+v, %v", first, err)
	}
	var game pgtype.UUID
	e.scan(&game, "INSERT INTO games (squad_id, edition, ingestion_id, our_score, opponent_score, result) VALUES ($1, 'nba2k27', $2, 2, 1, 'win') RETURNING id", e.squad, first.ID)

	again, err := svc.Create(ctx, e.squad, "game", "nba2k27", []File{picture(t, 3), picture(t, 2)})
	if err != nil || !again.Repeated || again.ID != first.ID || again.GameID != game {
		t.Errorf("got %+v, %v", again, err)
	}
	if n := e.number("SELECT (SELECT count(*) FROM ingestions) + (SELECT count(*) FROM uploads)"); n != 3 {
		t.Errorf("a repeat left rows: %d", n)
	}

	// Pressing upload twice makes one ingestion.
	var wg sync.WaitGroup
	for range 3 {
		file := picture(t, 4)
		wg.Go(func() {
			if _, err := svc.Create(ctx, e.squad, "game", "nba2k27", []File{file}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	items, total, err := svc.List(ctx, e.squad, "extracting", "game", 1, 0)
	if err != nil || total != 2 || len(items) != 1 || items[0].ID == first.ID {
		t.Errorf("want the newest of two, got %+v of %d, %v", items, total, err)
	}

	// A discarded upload can be tried again.
	e.exec("UPDATE ingestions SET status = 'discarded' WHERE id = $1", items[0].ID)
	if fresh, err := svc.Create(ctx, e.squad, "game", "nba2k27", []File{picture(t, 4)}); err != nil || fresh.Repeated || fresh.ID == items[0].ID {
		t.Errorf("got %+v, %v", fresh, err)
	}
	if _, _, err := svc.List(ctx, e.squad, "lost", "", 25, 0); err == nil {
		t.Error("an unknown status was accepted")
	}
}
