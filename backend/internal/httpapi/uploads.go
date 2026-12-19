package httpapi

import (
	"net/http"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
)

func registerUploads(mux *http.ServeMux, store *uploads.Store) {
	mux.Handle("GET /api/v1/squads/{squad_id}/uploads/{id}/image", handler(func(w http.ResponseWriter, r *http.Request) error {
		squadID, err := pathID(r, "squad_id")
		if err != nil {
			return err
		}
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		u, f, err := store.Open(r.Context(), squadID, id)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		h := w.Header()
		h.Set("Content-Type", u.MimeType)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "private, max-age=31536000, immutable") // an original never changes
		http.ServeContent(w, r, "", u.CreatedAt, f)
		return nil
	}))
}
