package ingestion

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/dbtest"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

type extractorFunc func(context.Context, vision.Request) (vision.Response, error)

func (f extractorFunc) Extract(ctx context.Context, r vision.Request) (vision.Response, error) {
	return f(ctx, r)
}

type env struct {
	t     *testing.T
	pool  *pgxpool.Pool
	store *uploads.Store
	squad pgtype.UUID
}

func newEnv(t *testing.T) env {
	t.Helper()
	pool := dbtest.New(t)
	e := env{t: t, pool: pool, store: uploads.NewStore(pool, t.TempDir())}
	e.scan(&e.squad, "INSERT INTO squads (name) VALUES ('Squad') RETURNING id")
	return e
}

func (e env) scan(dst any, sql string, args ...any) {
	e.t.Helper()
	if err := e.pool.QueryRow(e.t.Context(), sql, args...).Scan(dst); err != nil {
		e.t.Fatal(err)
	}
}

func (e env) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(e.t.Context(), sql, args...); err != nil {
		e.t.Fatal(err)
	}
}

func (e env) worker(x vision.Extractor) *Worker {
	w := NewWorker(e.pool, e.store, x)
	w.retryDelay, w.poll = 0, 10*time.Millisecond
	return w
}

func (e env) fake(scenario string) *Worker {
	e.t.Helper()
	x, err := vision.New("fake:" + scenario)
	if err != nil {
		e.t.Fatal(err)
	}
	return e.worker(x)
}

// queue adds an ingestion with images of the given widths and its first attempt.
func (e env) queue(kind string, widths ...int) (id pgtype.UUID) {
	e.t.Helper()
	ctx, q := e.t.Context(), db.New(e.pool)
	e.scan(&id, "INSERT INTO ingestions (squad_id, edition, kind) VALUES ($1, 'nba2k27', $2) RETURNING id", e.squad, kind)
	for i, w := range widths {
		var b bytes.Buffer
		if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, 1))); err != nil {
			e.t.Fatal(err)
		}
		u, err := e.store.Save(ctx, q, e.squad, "a.png", &b)
		if err != nil {
			e.t.Fatal(err)
		}
		e.exec("INSERT INTO ingestion_uploads VALUES ($1, $2, $3, $4)", id, u.ID, e.squad, i+1)
	}
	if _, err := q.InsertExtraction(ctx, db.InsertExtractionParams{IngestionID: id, Attempt: 1}); err != nil {
		e.t.Fatal(err)
	}
	return id
}

// drain works until the queue is empty and returns the number of jobs.
func (e env) drain(w *Worker) (jobs int) {
	e.t.Helper()
	for {
		busy, err := w.step(e.t.Context())
		if err != nil {
			e.t.Fatal(err)
		}
		if !busy {
			return jobs
		}
		if jobs++; jobs > 10 {
			e.t.Fatal("the queue never empties")
		}
	}
}

// state is the ingestion's status, then each attempt's status.
func (e env) state(id pgtype.UUID) (s string) {
	e.t.Helper()
	e.scan(&s, `SELECT i.status || ':' || string_agg(e.status, ',' ORDER BY e.attempt)
		FROM ingestions i JOIN extractions e ON e.ingestion_id = i.id WHERE i.id = $1 GROUP BY i.id`, id)
	return s
}

func (e env) want(id pgtype.UUID, state string) {
	e.t.Helper()
	if got := e.state(id); got != state {
		e.t.Errorf("want %s, got %s", state, got)
	}
}

func TestOutcomes(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	for scenario, want := range map[string]string{
		"success":   "needs_review:succeeded",
		"partial":   "needs_review:succeeded",
		"refused":   "extraction_failed:failed",
		"timeout":   "extraction_failed:failed,failed,failed",
		"malformed": "extraction_failed:failed,failed,failed",
	} {
		id := e.queue("build", 1)
		e.drain(e.fake(scenario))
		e.want(id, want)
		var unnamed, raw int
		e.scan(&unnamed, `SELECT count(*) FROM extractions WHERE ingestion_id = $1
			AND (provider, model, prompt_version) IS DISTINCT FROM ('fake', $2, '1')`, id, scenario)
		e.scan(&raw, "SELECT count(raw_response) FROM extractions WHERE ingestion_id = $1", id)
		if unnamed != 0 {
			t.Errorf("%s: %d attempts do not say what read them", scenario, unnamed)
		}
		if scenario == "malformed" && raw != 3 {
			t.Errorf("raw output was kept for %d of 3 malformed attempts", raw)
		}
	}
}

func TestRequestAndRawText(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	id := e.queue("game", 3, 2)
	e.drain(e.worker(extractorFunc(func(_ context.Context, r vision.Request) (vision.Response, error) {
		var widths []int
		for _, img := range r.Images {
			cfg, err := png.DecodeConfig(bytes.NewReader(img.Data))
			if err != nil {
				t.Error(err)
			}
			widths = append(widths, cfg.Width)
		}
		if r.Kind != vision.Game || len(widths) != 2 || widths[0] != 3 || widths[1] != 2 || len(r.AttributeKeys) != 21 {
			t.Errorf("got %s, widths %v, %d keys", r.Kind, widths, len(r.AttributeKeys))
		}
		return vision.Response{Raw: []byte("I can't read this")}, errors.New("no table found")
	})))
	var raw, message string
	e.scan(&raw, "SELECT raw_response #>> '{}' FROM extractions WHERE ingestion_id = $1", id)
	e.scan(&message, "SELECT error FROM extractions WHERE ingestion_id = $1", id)
	if raw != "I can't read this" || message != "no table found" {
		t.Errorf("kept %q and %q", raw, message)
	}
}

func TestRetryWaitsAndManualRetryStartsANewRound(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	id := e.queue("build", 1)
	w := e.fake("timeout")
	w.retryDelay = time.Hour
	if n := e.drain(w); n != 1 {
		t.Errorf("want one attempt before the delay, got %d", n)
	}
	e.want(id, "extracting:failed,queued")
	e.exec("UPDATE extractions SET locked_until = NULL WHERE status = 'queued'")
	w.retryDelay = 0
	e.drain(w)
	e.want(id, "extraction_failed:failed,failed,failed")

	e.exec("UPDATE ingestions SET status = 'extracting' WHERE id = $1", id)
	if _, err := db.New(e.pool).InsertExtraction(t.Context(), db.InsertExtractionParams{IngestionID: id, Attempt: 4}); err != nil {
		t.Fatal(err)
	}
	if n := e.drain(w); n != 3 {
		t.Errorf("a manual retry got %d attempts", n)
	}
}

func TestTwoWorkersNeverShareAJob(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	const jobs = 12
	for range jobs {
		e.queue("build", 1)
	}
	fake, err := vision.New("fake")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	calls := 0
	counting := extractorFunc(func(ctx context.Context, r vision.Request) (vision.Response, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		time.Sleep(5 * time.Millisecond) // long enough for the workers to overlap
		return fake.Extract(ctx, r)
	})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			w := e.worker(counting)
			for busy := true; busy; {
				var err error
				if busy, err = w.step(t.Context()); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	var done int
	e.scan(&done, "SELECT count(*) FROM extractions WHERE status = 'succeeded' AND attempt = 1")
	if calls != jobs || done != jobs {
		t.Errorf("%d jobs were read %d times and %d finished", jobs, calls, done)
	}
}

func TestKilledWorkerIsReplaced(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	id := e.queue("build", 1)
	// A worker claims the job and dies.
	if _, err := db.New(e.pool).ClaimExtraction(t.Context(), 3600); err != nil {
		t.Fatal(err)
	}
	w := e.fake("success")
	if n := e.drain(w); n != 0 {
		t.Errorf("took %d jobs that were still reserved", n)
	}
	e.exec("UPDATE extractions SET locked_until = now() - interval '1 second'")
	e.drain(w)
	e.want(id, "needs_review:failed,succeeded")
}

func TestLateResultIsDiscarded(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	id := e.queue("build", 1)
	fake, err := vision.New("fake")
	if err != nil {
		t.Fatal(err)
	}
	slow := e.worker(extractorFunc(func(ctx context.Context, r vision.Request) (vision.Response, error) {
		e.exec("UPDATE extractions SET locked_until = now() - interval '1 second' WHERE status = 'running'")
		return fake.Extract(ctx, r)
	}))
	if _, err := slow.step(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.want(id, "extracting:running")
	e.drain(e.fake("refused"))
	e.want(id, "extraction_failed:failed,failed")
}

func TestDiscardedIngestionStaysDiscarded(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	for scenario, want := range map[string]string{"success": "discarded:succeeded", "timeout": "discarded:failed"} {
		id := e.queue("build", 1)
		e.exec("UPDATE ingestions SET status = 'discarded' WHERE id = $1", id)
		e.drain(e.fake(scenario))
		e.want(id, want)
	}
}

func TestCrashAndTimeout(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	id := e.queue("build", 1)
	e.drain(e.worker(extractorFunc(func(context.Context, vision.Request) (vision.Response, error) { panic("index out of range") })))
	e.want(id, "extraction_failed:failed")

	id = e.queue("build", 1)
	w := e.worker(extractorFunc(func(ctx context.Context, _ vision.Request) (vision.Response, error) {
		<-ctx.Done()
		return vision.Response{}, ctx.Err()
	}))
	w.timeout = 50 * time.Millisecond
	e.drain(w)
	e.want(id, "extraction_failed:failed,failed,failed")
}

func TestRunStopsCleanly(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	id := e.queue("build", 1)
	ctx, stop := context.WithCancel(t.Context())
	started, stopped := make(chan struct{}), make(chan struct{})
	w := e.worker(extractorFunc(func(ctx context.Context, _ vision.Request) (vision.Response, error) {
		close(started)
		<-ctx.Done()
		return vision.Response{}, ctx.Err()
	}))
	go func() { w.Run(ctx); close(stopped) }()
	<-started
	stop()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("the worker did not stop")
	}
	e.want(id, "extracting:queued")

	// The next start finishes the job by itself.
	ctx, stop = context.WithCancel(t.Context())
	done := make(chan struct{})
	next := e.fake("success")
	go func() { next.Run(ctx); close(done) }()
	for i := 0; i < 200 && !strings.HasPrefix(e.state(id), "needs_review"); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	stop()
	<-done
	e.want(id, "needs_review:succeeded")
}
