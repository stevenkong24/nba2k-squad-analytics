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

	if status, again := send("build", img.Bytes()); status != 200 || again["id"] != created["id"] || again["repeated"] != true {
		t.Errorf("the same image again: %d %v", status, again)
	}
	if l := c.do("GET", path+"?status=extracting&kind=build", "", 200); l["total"] != 1.0 {
		t.Errorf("listed %v", l)
	}
	if l := c.do("GET", path+"?status=open", "", 200); l["total"] != 1.0 || len(l["items"].([]any)) != 1 {
		t.Errorf("open: %v", l)
	}
	one := path + "/" + created["id"].(string)
	c.count(`WITH x AS (UPDATE extractions SET status = 'failed', error = 'x', finished_at = now() RETURNING id),
		i AS (UPDATE ingestions SET status = 'extraction_failed' RETURNING id) SELECT count(*) FROM x, i`)
	player := c.do("POST", "/players", `{"display_name":"One","gamertag":"One"}`, 201)["id"].(string)
	saved := c.do("PUT", one+"/draft", `{"revision":0,"draft":{"player_id":"`+player+`","nickname":"Sniper","position":"SG"}}`, 200)
	if d := saved["draft"].(map[string]any); saved["revision"] != 1.0 || d["nickname"] != "Sniper" || d["height_in"] != nil {
		t.Errorf("saved %v", saved)
	}
	c.do("PUT", one+"/draft", `{"revision":0,"draft":{}}`, 409)
	c.do("PUT", one+"/draft", `{"revision":1,"draft":{"nick":"x"}}`, 400)
	if p := c.do("POST", one+"/confirm", `{"revision":1}`, 422); p["type"] != "unacknowledged_warnings" {
		t.Errorf("got %v", p)
	}
	var accepted []string
	for _, f := range saved["findings"].([]any) {
		f := f.(map[string]any)
		accepted = append(accepted, f["field"].(string)+":"+f["code"].(string))
	}
	list, _ := json.Marshal(accepted)
	b := c.do("POST", one+"/confirm", `{"revision":1,"acknowledged_warnings":`+string(list)+`}`, 200)
	if b["nickname"] != "Sniper" || b["ingestion_id"] != created["id"] || b["player_id"] != player {
		t.Errorf("confirmed %v", b)
	}
	c.do("POST", one+"/discard", "", 409)
	if l := c.do("GET", path+"?status=open", "", 200); l["total"] != 0.0 || len(l["items"].([]any)) != 0 {
		t.Errorf("a confirmed ingestion is open: %v", l)
	}

	if status, p := send("build"); status != 422 || fields(p) != "images" {
		t.Errorf("no image: %d %v", status, p)
	}
	if status, p := send("build", img.Bytes()[:20], []byte("text")); status != 415 || fields(p) != "images[0]" {
		t.Errorf("not an image: %d %v", status, p)
	}
	if status, p := send("build", make([]byte, ingestion.MaxImages*uploads.MaxBytes+2*maxJSONBytes)); status != 413 {
		t.Errorf("too large: %d %v", status, p)
	}
	c.do("POST", path, `{"kind":"build"}`, 400)
	c.do("GET", path+"/nope", "", 404)
}
