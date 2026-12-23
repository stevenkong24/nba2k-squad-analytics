package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

// captureLog redirects the default logger, so tests using it must not run in parallel.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

func call(t *testing.T, h http.Handler, r *http.Request) (*httptest.ResponseRecorder, problem) {
	t.Helper()
	rec := httptest.NewRecorder()
	observe(h).ServeHTTP(rec, r)
	var p problem
	if rec.Code >= 400 {
		if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
			t.Errorf("content type %q", got)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
			t.Fatalf("%v: %s", err, rec.Body)
		}
		if p.Status != rec.Code || p.RequestID == "" || p.RequestID != rec.Header().Get("X-Request-ID") {
			t.Errorf("inconsistent problem %+v for status %d", p, rec.Code)
		}
	}
	return rec, p
}

func TestDocumentedErrorTypes(t *testing.T) {
	for kind, status := range map[fault.Kind]int{
		"malformed_request": 400, "cross_origin": 403, "not_found": 404, "revision_conflict": 409, "gamertag_taken": 409,
		"duplicate_game": 409, "invalid_state": 409, "too_large": 413, "unsupported_image": 415,
		"validation_failed": 422, "unacknowledged_warnings": 422, "discord_failed": 502,
	} {
		h := handler(func(http.ResponseWriter, *http.Request) error { return fault.New(kind, "Explained") })
		if rec, p := call(t, h, httptest.NewRequest("GET", "/", nil)); rec.Code != status || p.Type != kind || p.Title != "Explained" {
			t.Errorf("%s: got %d %+v", kind, rec.Code, p)
		}
	}
}

func TestInternalDetailsAreLoggedNotReturned(t *testing.T) {
	for name, h := range map[string]handler{
		"error": func(http.ResponseWriter, *http.Request) error { return errors.New("secret detail") },
		"panic": func(http.ResponseWriter, *http.Request) error { panic("secret detail") },
	} {
		t.Run(name, func(t *testing.T) {
			log := captureLog(t)
			rec, p := call(t, h, httptest.NewRequest("GET", "/", nil))
			if rec.Code != 500 || p.Type != "internal" || strings.Contains(rec.Body.String(), "secret") {
				t.Errorf("got %d %s", rec.Code, rec.Body)
			}
			if !strings.Contains(log.String(), "secret detail") || strings.Count(log.String(), p.RequestID) != 2 {
				t.Errorf("log lacks the detail or the request ID: %s", log)
			}
		})
	}
}

func TestSuccessCarriesTheLoggedRequestID(t *testing.T) {
	log := captureLog(t)
	rec, _ := call(t, handler(func(w http.ResponseWriter, r *http.Request) error { return writeJSON(w, r, 201, 1) }),
		httptest.NewRequest("POST", "/things", nil))
	id := rec.Header().Get("X-Request-ID")
	if id == "" || !strings.Contains(log.String(), id) || !strings.Contains(log.String(), `"status":201`) {
		t.Errorf("id %q, log %s", id, log)
	}
}

func TestDecode(t *testing.T) {
	type body struct {
		Name string `json:"name"`
	}
	for name, tc := range map[string]struct {
		in    string
		kind  fault.Kind
		field string
	}{
		"valid":          {`{"name":"a"}`, "", ""},
		"unknown field":  {`{"name":"a","extra":1}`, fault.Malformed, "extra"},
		"wrong type":     {`{"name":1}`, fault.Malformed, "name"},
		"not JSON":       {`{`, fault.Malformed, ""},
		"empty":          {``, fault.Malformed, ""},
		"trailing value": {`{"name":"a"} {}`, fault.Malformed, ""},
		"trailing junk":  {`{"name":"a"} x`, fault.Malformed, ""},
		"too large":      {`{"name":"` + strings.Repeat("a", maxJSONBytes) + `"}`, fault.TooLarge, ""},
	} {
		t.Run(name, func(t *testing.T) {
			rec, p := call(t, handler(func(w http.ResponseWriter, r *http.Request) error {
				v, err := decode[body](w, r)
				if err != nil {
					return err
				}
				return writeJSON(w, r, 200, v)
			}), httptest.NewRequest("POST", "/", strings.NewReader(tc.in)))
			if p.Type != tc.kind || (tc.kind == "" && rec.Code != 200) {
				t.Fatalf("got %d %s", rec.Code, rec.Body)
			}
			if tc.field != "" && (len(p.Errors) != 1 || p.Errors[0].Field != tc.field) {
				t.Errorf("got field errors %+v", p.Errors)
			}
		})
	}
}

func TestParsePage(t *testing.T) {
	for query, want := range map[string]page{
		"":                          {Limit: 25},
		"limit=100&offset=50":       {Limit: 100, Offset: 50},
		"sort=-played_at":           {Limit: 25, Sort: "played_at", Descending: true},
		"sort=our_score&other=kept": {Limit: 25, Sort: "our_score"},
	} {
		q, _ := url.ParseQuery(query)
		if got, err := parsePage(q, "played_at", "our_score"); err != nil || got != want {
			t.Errorf("%q: got %+v, %v", query, got, err)
		}
	}
	for _, query := range []string{"limit=101", "limit=0", "limit=x", "limit=", "offset=-1", "sort=password", "sort="} {
		q, _ := url.ParseQuery(query)
		var f *fault.Error
		if _, err := parsePage(q, "played_at"); !errors.As(err, &f) || f.Kind != fault.Validation || len(f.Fields) != 1 {
			t.Errorf("%q: got %v", query, err)
		}
	}
}

func TestEmptyListIsNotNull(t *testing.T) {
	b, _ := json.Marshal(newList[int](nil, 0, page{Limit: 25}))
	if string(b) != `{"items":[],"total":0,"limit":25,"offset":0}` {
		t.Error(string(b))
	}
}

func TestRouterErrors(t *testing.T) {
	api := New(Services{})
	if rec, p := call(t, api, httptest.NewRequest("GET", "/api/v1/nope", nil)); rec.Code != 404 || p.Type != "not_found" {
		t.Errorf("unknown path: %d", rec.Code)
	}
	r := httptest.NewRequest("POST", "/api/v1/nope", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	if rec, p := call(t, api, r); rec.Code != 403 || p.Type != "cross_origin" {
		t.Errorf("cross-site write: %d", rec.Code)
	}
}
