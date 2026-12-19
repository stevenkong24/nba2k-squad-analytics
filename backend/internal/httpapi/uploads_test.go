package httpapi

import (
	"bytes"
	"image"
	"image/png"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

func TestUploadImage(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	squad := c.do("POST", "/squads", `{"name":"One"}`, 201)["id"].(string)
	other := c.do("POST", "/squads", `{"name":"Two"}`, 201)["id"].(string)
	var squadID pgtype.UUID
	if err := squadID.Scan(squad); err != nil {
		t.Fatal(err)
	}
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	u, err := c.uploads.Save(t.Context(), db.New(c.pool), squadID, "a.png", bytes.NewReader(img.Bytes()))
	if err != nil {
		t.Fatal(err)
	}

	path := "/uploads/" + u.ID.String() + "/image"
	rec := httptest.NewRecorder()
	c.api(rec, "GET", "/squads/"+squad+path, "")
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), img.Bytes()) {
		t.Errorf("got %d %v, %d bytes", rec.Code, rec.Header(), rec.Body.Len())
	}
	c.do("GET", "/squads/"+other+path, "", 404)
	c.do("GET", "/squads/"+squad+"/uploads/nope/image", "", 404)
}
