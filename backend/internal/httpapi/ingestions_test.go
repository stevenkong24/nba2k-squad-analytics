package httpapi

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/ingestion"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
)

func TestIngestions(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	squad := c.do("POST", "/squads", `{"name":"One"}`, 201)["id"].(string)
	path := "/squads/" + squad + "/ingestions"
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	send := func(kind string, images ...[]byte) (int, map[string]any) {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		_ = form.WriteField("kind", kind)
		_ = form.WriteField("edition", "nba2k27")
		for _, b := range images {
			w, err := form.CreateFormFile("images", "a.png")
			if err != nil {
				t.Fatal(err)
			}
			_, _ = w.Write(b)
		}
		_ = form.Close()
		r := httptest.NewRequest("POST", "/api/v1"+path, &body)
		r.Header.Set("Content-Type", form.FormDataContentType())
		rec := httptest.NewRecorder()
		c.handler.ServeHTTP(rec, r)
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%v: %s", err, rec.Body)
		}
		return rec.Code, out
	}

	status, created := send("build", img.Bytes())
	if status != 202 || created["status"] != "extracting" || len(created["upload_ids"].([]any)) != 1 {
		t.Fatalf("got %d %v", status, created)
	}
	got := c.do("GET", path+"/"+created["id"].(string), "", 200)
	if v, sent := got["findings"]; !sent || v != nil {
		t.Errorf("nothing was read yet, but findings are %v", v)
	}
	if x := got["extraction"].(map[string]any); x["status"] != "queued" || x["payload"] != nil {
		t.Errorf("extraction %v", x)
	}

	if status, p := send("build"); status != 422 || fields(p) != "images" {
		t.Errorf("no image: %d %v", status, p)
	}
	if status, p := send("build", []byte("text")); status != 415 {
		t.Errorf("not an image: %d %v", status, p)
	}
	if status, p := send("build", make([]byte, ingestion.MaxImages*uploads.MaxBytes+2*maxJSONBytes)); status != 413 {
		t.Errorf("too large: %d %v", status, p)
	}
	c.do("POST", path, `{"kind":"build"}`, 400)
	c.do("GET", path+"/nope", "", 404)
}
