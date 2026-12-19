# NBA 2K Squad Analytics

Local-first analytics for an NBA 2K27 Rec squad: which players, builds, positions and lineups work, based on verified
game data.

**Status:** early. Squads, players and builds can be entered by hand; screenshots cannot be uploaded yet. Work is tracked in GitHub issues; see the
[roadmap](docs/development-roadmap.md).

## Requirements

Go 1.26, Node 22.22 or newer, Make, and Docker with Compose.

To read names from screenshots, also install Tesseract: `sudo apt install tesseract-ocr`. Without it the app still reads
the numbers, and you type gamertags, height, weight, wingspan, position and build name. Screenshots never leave your computer.

## Run it

```bash
make setup     # install dependencies and create .env
make db-up     # start PostgreSQL on localhost
make migrate   # create the schema
make api       # http://127.0.0.1:8080/api/v1/health
make web       # in another terminal; prints the address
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

## Documentation

Start with [CLAUDE.md](CLAUDE.md) for the working rules and [docs/architecture.md](docs/architecture.md) for the design.
