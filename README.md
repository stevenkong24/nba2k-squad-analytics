# NBA 2K Squad Analytics

Local-first analytics for an NBA 2K27 Rec squad: which players, builds, positions and lineups work, based on verified
game data.

**New here?** Follow "Run it" once, then read the [user guide](docs/user-guide.md).

It reads Xbox screenshots of 1920 × 1080 pixels. From any other image you type the values in by hand. Work is tracked in GitHub issues; see
the [roadmap](docs/development-roadmap.md).

## Requirements

Go 1.26, Node 22.22 or newer, Make, and Docker with Compose.

To read names from screenshots, also install Tesseract: `sudo apt install tesseract-ocr`. Without it the app still reads
the numbers, and you type gamertags, height, weight, wingspan, position and build name. Screenshots never leave your computer.

## Run it

```bash
make setup     # install dependencies and create .env
make db-up     # start PostgreSQL on localhost
make migrate   # create the schema
make api       # leave it running
make web       # in another terminal; open the address it prints
```

Change `POSTGRES_PASSWORD` in `.env`, and in both database URLs, before the first `make db-up`. Stop PostgreSQL with
`make db-down`; the data stays in a Docker volume.

PostgreSQL listens on port 5433, so it can run beside another PostgreSQL on the usual 5432. To change it, edit both
`POSTGRES_PORT` and both database URLs.

## Test it

`make check` runs formatting checks, linters, unit tests and the production build. It needs no database.

`make test-integration` runs the database tests and needs `make db-up`. Each test creates and drops its own database, so
your data is never touched.

`make e2e` runs the browser tests against a separate database and separate ports, so it can run beside `make api` and
`make web`. The first run downloads a test build of Chromium. If it reports missing
libraries, run `npx playwright install-deps chromium` in `frontend/` once; it needs sudo. After a failure, open the trace it names with
`npx playwright show-trace`.

GitHub Actions runs all three, and checks that generated code is current, on every push to `main` and every pull request.

## Look after your data

`make verify-data` computes lineups and stored statistics again from your games, and checks that every screenshot is still the
file that was uploaded. It lists differences and changes nothing. `make verify-data REPAIR=1` also rebuilds wrong lineups and
statistics. It never changes a game, and it cannot bring back a lost screenshot.

`make backup` saves the database and every screenshot to one dated file in `data/backups/`. That file is on the same disk as
the app, so copy it to another device or a cloud drive as well. It is not encrypted and holds your gamertags and screenshots.

To restore, for example on a new computer:

```bash
make setup && make db-up
make restore FILE=data/backups/nba2k-20261219-120000.tar
make migrate        # in case the backup is older than the app
make verify-data
```

Restoring works only into an empty database and an empty `data/uploads/`, so it never overwrites anything. Do it before
`make migrate`.

## Start from the published copy

Without a backup, a second computer can start from the copy on GitHub Pages. Put the site's password in `.env` as `SITE_PASSWORD=`, then

```bash
make setup && make db-up && make migrate
make import-published
make verify-data
```

It works only while the database has no data, and saves nothing unless every record matches the copy. Players, builds, games, confirmed matchups and goals
keep their IDs. Screenshots, unfinished imports, former members and the history of corrections are not in the copy; they stay on the first computer.

**Then don't run `make publish` on either computer until `make sync` has combined their data:** it replaces the site with the data of one computer.

## Use two computers

`make sync` gives two computers the same games, builds, players, goals, screenshots and history. The data travels through a private GitHub
repository, and every file in it is encrypted.

Set it up once. Make the repository, then put the same two lines in `.env` on both computers:

```bash
gh repo create nba2k-sync --private     # empty, without a README
```

```
SYNC_REPO=https://github.com/<you>/nba2k-sync.git
SYNC_PASSWORD=<a long password, not the one of the site>
```

Run `make sync` before and after adding games. The first time, run it on one computer, then on the other, then on the first again. It
needs `make db-up`, and starts with a backup.

- Whatever only one computer added or changed is taken over. Nothing is deleted.
- If both changed the same record, it shows both versions and asks which to keep. Until every question is answered, nothing is saved.
- A game that both added counts once: the newer record is voided. An identical build becomes one, and keeps the games of both.
- Two different builds of one player with the same name stop the sync until you rename one.
- An import that is not confirmed yet stays on its own computer.

If the upload fails, what was received is already saved, so just run it again. A lost password cannot be recovered: empty the
repository, choose a new password on both computers and sync again.

## Share the statistics

`make publish` puts a read-only copy on GitHub Pages. Run it again whenever the copy should include newer games. It needs `make db-up`
but not `make api`. The copy has no import, editing or screenshots, and its optimiser offers only the presets.

Set it up once: fill in `SITE_PASSWORD` in `.env`, then

```bash
make publish        # pushes the built site and the encrypted data to the branch gh-pages
gh api repos/{owner}/{repo}/pages -f 'source[branch]=gh-pages' -f 'source[path]=/'
```

Anyone can download the encrypted file and try passwords on it without limit, so only a long password really protects it. To change
it, edit `.env` and publish again; somebody who saved the old file can still open that one with the old password.
`SITE_DIR=some/folder make publish` saves the site there instead of publishing it.

## Documentation

Start with [CLAUDE.md](CLAUDE.md) for the working rules and [docs/architecture.md](docs/architecture.md) for the design.
