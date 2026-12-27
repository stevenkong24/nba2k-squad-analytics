package combine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
)

const (
	dataFile = "data"
	saltFile = "salt"
	shots    = "screenshots/"
)

// Options says what to sync with what.
type Options struct {
	Pool     *pgxpool.Pool
	Repo     string // address of the private repository
	Dir      string // its local copy
	Password string
	Uploads  string                       // folder of the original screenshots
	Ask      func(Question) (Side, error) // an error stops the sync
	Out      io.Writer
	rounds   int // fewer in tests
}

// Run gives this computer and the repository the same data. time.Local must be UTC, or equal times look different.
//
// The merge is saved first and uploaded second. When the upload fails, the database already contains the version that it
// recorded, so the next run only has to upload.
func Run(ctx context.Context, o Options) error {
	if o.Repo == "" || o.Password == "" {
		return errors.New("SYNC_REPO and SYNC_PASSWORD must be set in .env")
	}
	if o.rounds == 0 {
		o.rounds = iterations
	}
	r, err := openRepo(ctx, o.Dir, o.Repo)
	if err != nil {
		return err
	}
	s := &syncer{Options: o, repo: r, store: uploads.NewStore(o.Pool, o.Uploads), answers: Answers{}}
	for range 5 {
		err := s.once(ctx)
		if !errors.Is(err, errBehind) {
			return err
		}
		s.say("The other computer uploaded something at the same moment. Merging that too.")
	}
	return errors.New("the other computer keeps uploading. Everything received was saved. Run the sync again later")
}

type syncer struct {
	Options
	repo    *repo
	store   *uploads.Store
	answers Answers
	head    string // the newest version in the repository, or nothing
	names   map[string]bool
	salt    []byte
	vault   vault
}

func (s *syncer) say(format string, args ...any) { _, _ = fmt.Fprintf(s.Out, format+"\n", args...) }

func (s *syncer) once(ctx context.Context) error {
	theirs, err := s.download(ctx)
	if err != nil {
		return err
	}
	var stored State
	for {
		plan, err := s.merge(ctx, theirs, &stored)
		if err != nil {
			return err
		}
		if len(plan.Questions) == 0 {
			break
		}
		for _, q := range plan.Questions {
			side, err := s.Ask(q)
			if err != nil {
				return fmt.Errorf("nothing was changed: %w", err)
			}
			s.answers[q.Key] = side
		}
	}
	return s.upload(ctx, theirs, stored)
}

// download gets the newest version. It is nil when nobody has uploaded yet.
func (s *syncer) download(ctx context.Context) (*State, error) {
	var err error
	if s.head, err = s.repo.fetch(ctx); err != nil {
		return nil, err
	}
	s.names = map[string]bool{}
	if s.head == "" {
		if s.salt == nil {
			s.salt = newSalt()
			s.vault, err = newVault(s.Password, s.salt, s.rounds)
		}
		return nil, err
	}
	if s.names, err = s.repo.names(ctx, s.head); err != nil {
		return nil, err
	}
	if !s.names[dataFile] || !s.names[saltFile] {
		return nil, errForeign
	}
	salt, err := s.repo.file(ctx, s.head, saltFile)
	if err != nil {
		return nil, err
	}
	if string(salt) != string(s.salt) {
		if s.vault, err = newVault(s.Password, salt, s.rounds); err != nil {
			return nil, err
		}
		s.salt = salt
	}
	return s.version(ctx, s.head)
}

func (s *syncer) version(ctx context.Context, commit string) (*State, error) {
	file, err := s.repo.file(ctx, commit, dataFile)
	if err != nil {
		return nil, err
	}
	plain, err := s.vault.open(dataFile, file)
	if err != nil {
		return nil, err
	}
	out, err := unpack(plain)
	return &out, err
}

// merge saves the combined data in one transaction and sets stored, or saves nothing and returns questions.
func (s *syncer) merge(ctx context.Context, theirs *State, stored *State) (plan Plan, err error) {
	var before State
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.LockForSync(ctx); err != nil {
			return fmt.Errorf("lock the data: %w", err)
		}
		ours, err := read(ctx, tx)
		if err != nil {
			return err
		}
		before, *stored = ours, ours
		if theirs == nil {
			return nil
		}
		base, err := s.base(ctx, q)
		if err != nil {
			return err
		}
		if plan, err = Merge(base, ours, *theirs, s.answers, time.Now()); err != nil || len(plan.Questions) > 0 {
			return err
		}
		// The files come first, so a record always has its file.
		if err := s.receive(ctx, ours, plan.Result); err != nil {
			return err
		}
		if *stored, err = apply(ctx, tx, ours, plan); err != nil {
			return err
		}
		return q.SetSyncedCommit(ctx, s.head)
	})
	if err != nil || theirs == nil || len(plan.Questions) > 0 {
		return plan, err
	}
	s.say("Received %s.", received(before, *stored))
	for _, n := range plan.Notes {
		s.say("Changed the %s %s: %s", n.Type, n.Entity, n.Reason)
	}
	for _, w := range plan.Warnings {
		s.say("Please check: %s", w)
	}
	return plan, nil
}

// base returns the last version that this database contains, or nil when there is none or the repository was made anew.
func (s *syncer) base(ctx context.Context, q *db.Queries) (*State, error) {
	commit, err := q.GetSyncedCommit(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // unknown is not an error
	} else if err != nil {
		return nil, fmt.Errorf("read the last sync: %w", err)
	}
	if !s.repo.contains(ctx, commit, s.head) {
		return nil, nil //nolint:nilnil // unknown is not an error
	}
	return s.version(ctx, commit)
}

// receive stores the screenshots that are only in the repository.
func (s *syncer) receive(ctx context.Context, ours, want State) error {
	mine := index(ours.Screenshots, screenshotKey)
	for _, shot := range want.Screenshots {
		if s.store.Has(shot.SHA256) {
			continue
		}
		name := shots + shot.SHA256
		if !s.names[name] {
			if _, ok := mine[screenshotKey(shot)]; ok {
				continue // already lost here, which make verify-data reports
			}
			return fmt.Errorf("nothing was changed: the screenshot %s is missing in the sync repository. Sync the other computer first", shot.SHA256)
		}
		file, err := s.repo.file(ctx, s.head, name)
		if err != nil {
			return err
		}
		data, err := s.vault.open(name, file)
		if err != nil {
			return err
		}
		if err := s.store.Add(shot.SHA256, data); err != nil {
			return err
		}
	}
	return nil
}

// upload adds a version with what the repository lacks and records it as the last sync.
func (s *syncer) upload(ctx context.Context, theirs *State, stored State) error {
	missing := map[string]bool{}
	for _, shot := range stored.Screenshots {
		if !s.names[shots+shot.SHA256] {
			missing[shot.SHA256] = true
		}
	}
	for hash := range missing {
		if !s.store.Has(hash) {
			s.say("Please check: the file of screenshot %s is missing on this computer", hash)
			delete(missing, hash)
		}
	}
	if theirs != nil && len(missing) == 0 && same(*theirs, stored) {
		s.say("Nothing to upload. Both hold the same data.")
		return nil
	}
	commit, err := s.repo.push(ctx, s.head, func(add func(string, []byte) error) error {
		if s.head == "" {
			if err := add(saltFile, s.salt); err != nil {
				return err
			}
		}
		for hash := range missing {
			data, err := s.store.Read(hash)
			if err != nil {
				return err
			}
			if err := add(shots+hash, s.vault.seal(shots+hash, data)); err != nil {
				return err
			}
		}
		data, err := pack(stored)
		if err != nil {
			return err
		}
		return add(dataFile, s.vault.seal(dataFile, data))
	})
	if err != nil {
		if errors.Is(err, errBehind) {
			return err
		}
		return fmt.Errorf("what was received is saved, but this computer's data was not uploaded. Run the sync again: %w", err)
	}
	if err := db.New(s.Pool).SetSyncedCommit(ctx, commit); err != nil {
		return fmt.Errorf("record the sync: %w", err)
	}
	s.say("Uploaded this computer's data, with %d new screenshots.", len(missing))
	return nil
}

// received describes what the merge changed on this computer.
func received(ours, stored State) string {
	var out []string
	add := func(n int, one, many string) {
		if n == 1 {
			out = append(out, "1 "+one)
		} else if n > 1 {
			out = append(out, fmt.Sprintf("%d %s", n, many))
		}
	}
	add(len(changed(ours.Games, stored.Games, gameKey)), "game", "games")
	add(len(changed(ours.Builds, stored.Builds, buildKey)), "build", "builds")
	add(len(changed(ours.Players, stored.Players, playerKey)), "player", "players")
	add(len(changed(ours.Goals, stored.Goals, goalKey)), "goal", "goals")
	add(len(changed(ours.Screenshots, stored.Screenshots, screenshotKey)), "screenshot", "screenshots")
	if out == nil {
		return "nothing new"
	}
	return "new or changed: " + strings.Join(out, ", ")
}
