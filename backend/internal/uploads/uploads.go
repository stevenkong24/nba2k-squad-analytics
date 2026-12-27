// Package uploads keeps original screenshots, each in a file named after the hash of its bytes.
package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // registers the decoder
	_ "image/png"  // registers the decoder
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "golang.org/x/image/webp" // registers the decoder

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

const (
	// MaxBytes is the largest accepted file.
	MaxBytes = 10 << 20
	// maxSide fits a 4K screenshot and keeps a decoded image at about 130 MB at most.
	maxSide       = 4096
	maxNameLength = 255
)

// Store writes files to one directory and records them in the database.
type Store struct {
	pool *pgxpool.Pool
	dir  string
}

// NewStore returns a store that keeps its files in dir.
func NewStore(pool *pgxpool.Pool, dir string) *Store { return &Store{pool, dir} }

type file struct {
	sha256, mimeType string
	size             int64
}

// Save stores an image and records it through q. A squad that sends the same bytes again gets its existing record.
// The file comes first, so a record always has its file; a file left without a record is reused by the next attempt.
func (s *Store) Save(ctx context.Context, q *db.Queries, squadID pgtype.UUID, filename string, r io.Reader) (db.Upload, error) {
	f, err := s.write(r)
	if err != nil {
		return db.Upload{}, err
	}
	if err := q.InsertUpload(ctx, db.InsertUploadParams{SquadID: squadID, Sha256: f.sha256, MimeType: f.mimeType,
		ByteSize: f.size, OriginalFilename: cleanName(filename)}); err != nil {
		return db.Upload{}, fmt.Errorf("insert upload: %w", err)
	}
	u, err := q.GetUploadByHash(ctx, db.GetUploadByHashParams{SquadID: squadID, Sha256: f.sha256})
	if err != nil {
		return db.Upload{}, fmt.Errorf("read upload: %w", err)
	}
	return u, nil
}

// Open returns a squad's upload and its file, which the caller closes.
func (s *Store) Open(ctx context.Context, squadID, id pgtype.UUID) (db.Upload, *os.File, error) {
	u, err := db.New(s.pool).GetUpload(ctx, db.GetUploadParams{SquadID: squadID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return u, nil, fault.New(fault.NotFound, "No such image")
	} else if err != nil {
		return u, nil, fmt.Errorf("read upload: %w", err)
	}
	f, err := os.Open(filepath.Join(s.dir, u.Sha256))
	if err != nil {
		return u, nil, fmt.Errorf("open upload: %w", err)
	}
	return u, f, nil
}

// Has reports whether the original with this hash is stored.
func (s *Store) Has(hash string) bool {
	_, err := os.Stat(filepath.Join(s.dir, hash))
	return err == nil
}

// Read returns an original after checking that it is unchanged.
func (s *Store) Read(hash string) ([]byte, error) {
	if err := s.verify(hash); err != nil {
		return nil, fmt.Errorf("screenshot %s: %w", hash, err)
	}
	return os.ReadFile(filepath.Join(s.dir, hash))
}

// Add stores an original that another computer recorded under this hash. The caller records it in the database.
func (s *Store) Add(hash string, data []byte) error {
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != hash {
		return fmt.Errorf("screenshot %s: the file was changed", hash)
	}
	_, err := s.write(bytes.NewReader(data))
	return err
}

// write copies r to a temporary file, checks that it is an image and only then gives it its final name.
func (s *Store) write(r io.Reader) (file, error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return file{}, fmt.Errorf("create upload directory: %w", err)
	}
	tmp, err := os.CreateTemp(s.dir, "incoming-*")
	if err != nil {
		return file{}, fmt.Errorf("create upload file: %w", err)
	}
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name()) // already gone after a successful rename
	}()

	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmp, hash), io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return file{}, fmt.Errorf("write upload: %w", err)
	}
	if size > MaxBytes {
		return file{}, fault.New(fault.TooLarge, fmt.Sprintf("An image can be at most %d MB", MaxBytes>>20))
	}
	format, err := check(tmp)
	if err != nil {
		return file{}, err
	}
	if err := tmp.Sync(); err != nil {
		return file{}, fmt.Errorf("write upload: %w", err)
	}
	out := file{hex.EncodeToString(hash.Sum(nil)), "image/" + format, size}
	if err := os.Rename(tmp.Name(), filepath.Join(s.dir, out.sha256)); err != nil {
		return file{}, fmt.Errorf("name upload: %w", err)
	}
	return out, nil
}

// check decodes the whole image and returns its format. The size comes first, because decoding needs memory for it.
func check(f io.ReadSeeker) (string, error) {
	unsupported := fault.New(fault.UnsupportedImage, "The file must be a complete PNG, JPEG or WebP image")
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("read upload: %w", err)
	}
	cfg, format, err := image.DecodeConfig(f)
	if err != nil {
		return "", unsupported
	}
	if cfg.Width > maxSide || cfg.Height > maxSide {
		return "", fault.New(fault.TooLarge, fmt.Sprintf("An image can be at most %d pixels wide and high", maxSide))
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("read upload: %w", err)
	}
	if _, _, err := image.Decode(f); err != nil {
		return "", unsupported
	}
	return format, nil
}

// cleanName keeps the sender's file name for display only. PostgreSQL cannot store zero bytes or broken UTF-8.
func cleanName(name string) *string {
	name = strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(name, ""), "\x00", ""))
	if name == "" {
		return nil
	}
	if r := []rune(name); len(r) > maxNameLength {
		name = string(r[:maxNameLength])
	}
	return &name
}

// Check reads every original again and describes each one that is missing or changed. Nothing can repair those.
func (s *Store) Check(ctx context.Context) (problems []string, checked int, err error) {
	rows, err := db.New(s.pool).ListUploadHashes(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list uploads: %w", err)
	}
	for _, u := range rows {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		if err := s.verify(u); err != nil {
			problems = append(problems, fmt.Sprintf("screenshot %s: %v", u, err))
		}
	}
	return problems, len(rows), nil
}

func (s *Store) verify(name string) error {
	f, err := os.Open(filepath.Join(s.dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("the file is missing")
	} else if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != name {
		return errors.New("the file was changed")
	}
	return nil
}
