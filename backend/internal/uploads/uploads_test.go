package uploads

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/dbtest"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestWriteKeepsTheExactBytes(t *testing.T) {
	t.Parallel()
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewGray(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	for mime, in := range map[string][]byte{"image/png": pngOf(t, maxSide, 1), "image/jpeg": jpg.Bytes(), "image/webp": webp} {
		s := NewStore(nil, filepath.Join(t.TempDir(), "new", "uploads"))
		got, err := s.write(bytes.NewReader(in))
		if err != nil {
			t.Errorf("%s: %v", mime, err)
			continue
		}
		sum := sha256.Sum256(in)
		if want := (file{hex.EncodeToString(sum[:]), mime, int64(len(in))}); got != want {
			t.Errorf("want %v, got %v", want, got)
		}
		if names := files(t, s.dir); len(names) != 1 || names[0] != got.sha256 {
			t.Errorf("%s: stored as %v", mime, names)
		}
		if stored, err := os.ReadFile(filepath.Join(s.dir, got.sha256)); err != nil || !bytes.Equal(stored, in) {
			t.Errorf("%s: the stored bytes differ: %v", mime, err)
		}
	}
}

// endless counts what is read from an upload that never ends.
type endless struct{ read int64 }

func (e *endless) Read(p []byte) (int, error) {
	e.read += int64(len(p))
	return len(p), nil
}

type broken struct{}

func (broken) Read([]byte) (int, error) { return 0, errors.New("connection lost") }

func TestWriteRefusesAndCleansUp(t *testing.T) {
	t.Parallel()
	good, huge := pngOf(t, 64, 64), &endless{}
	for name, c := range map[string]struct {
		in   io.Reader
		want fault.Kind
	}{
		"not an image":    {strings.NewReader("<html>screenshot.png</html>"), fault.UnsupportedImage},
		"empty":           {strings.NewReader(""), fault.UnsupportedImage},
		"cut off":         {bytes.NewReader(good[:len(good)-20]), fault.UnsupportedImage},
		"too many bytes":  {huge, fault.TooLarge},
		"too wide":        {bytes.NewReader(pngOf(t, maxSide+1, 1)), fault.TooLarge},
		"too high":        {bytes.NewReader(pngOf(t, 1, maxSide+1)), fault.TooLarge},
		"connection lost": {io.MultiReader(bytes.NewReader(good[:50]), broken{}), ""},
	} {
		s := NewStore(nil, t.TempDir())
		_, err := s.write(c.in)
		var f *fault.Error
		if c.want == "" && (err == nil || errors.As(err, &f)) || c.want != "" && (!errors.As(err, &f) || f.Kind != c.want) {
			t.Errorf("%s: want %q, got %v", name, c.want, err)
		}
		if left := files(t, s.dir); len(left) != 0 {
			t.Errorf("%s left %v", name, left)
		}
	}
	if huge.read > MaxBytes+1<<20 {
		t.Errorf("read %d bytes of an endless upload", huge.read)
	}
}

func TestCleanName(t *testing.T) {
	t.Parallel()
	if cleanName(" \x00 ") != nil {
		t.Error("an empty name was kept")
	}
	if got := *cleanName("a\x00\xff.png"); got != "a.png" {
		t.Errorf("got %q", got)
	}
	if got := *cleanName(strings.Repeat("é", 300)); got != strings.Repeat("é", maxNameLength) {
		t.Errorf("got %d bytes", len(got))
	}
}

func TestSave(t *testing.T) {
	t.Parallel()
	pool := dbtest.New(t)
	ctx, q := t.Context(), db.New(pool)
	s := NewStore(pool, t.TempDir())
	squad := func(name string) (id pgtype.UUID) {
		if err := pool.QueryRow(ctx, "INSERT INTO squads (name) VALUES ($1) RETURNING id", name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	one, two := squad("One"), squad("Two")
	img := pngOf(t, 4, 4)
	save := func(squad pgtype.UUID, name string) db.Upload {
		t.Helper()
		u, err := s.Save(ctx, q, squad, name, bytes.NewReader(img))
		if err != nil {
			t.Fatal(err)
		}
		return u
	}

	first := save(one, "../../etc/passwd")
	if again := save(one, "other.png"); again.ID != first.ID || *again.OriginalFilename != "../../etc/passwd" {
		t.Errorf("the repeat became %+v", again)
	}
	if other := save(two, "x.png"); other.ID == first.ID {
		t.Error("two squads share one record")
	}
	if names := files(t, s.dir); len(names) != 1 || names[0] != first.Sha256 {
		t.Errorf("stored as %v", names)
	}

	_, f, err := s.Open(ctx, one, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if got, err := io.ReadAll(f); err != nil || !bytes.Equal(got, img) {
		t.Errorf("read other bytes: %v", err)
	}
	var missing *fault.Error
	if _, _, err := s.Open(ctx, two, first.ID); !errors.As(err, &missing) || missing.Kind != fault.NotFound {
		t.Errorf("another squad's image: %v", err)
	}

	// No such squad: the database refuses the record, and the same image can still be saved later.
	img = pngOf(t, 5, 5)
	if _, err := s.Save(ctx, q, pgtype.UUID{Valid: true}, "x.png", bytes.NewReader(img)); err == nil {
		t.Error("saved for a squad that does not exist")
	}
	var records int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM uploads").Scan(&records); err != nil || records != 2 {
		t.Errorf("a failed save left %d records, %v", records, err)
	}
	save(one, "x.png")
}
