# NBA 2K Squad Analytics

Read this file before changing anything. Details live in `docs/`; do not duplicate them here.

## Project

Local-first analytics for a four-player NBA 2K27 Rec squad. It turns verified screenshots into trustworthy player, build,
lineup and matchup statistics. Correct data matters more than speed or features.

**Stack:** Go, PostgreSQL 18, SQLC, goose, REST, React, TypeScript, Tailwind, Vite, Vitest, Playwright,
Docker Compose.

## Commands

| Command | Use |
|---|---|
| `make setup` | Install dependencies, create `.env` |
| `make db-up`, `make migrate` | Start PostgreSQL, apply migrations |
| `make api`, `make web` | Run backend, frontend |
| `make generate` | After changing migrations or queries |
| `make test-integration` | Database tests; needs `make db-up` |
| `make e2e` | Browser tests; needs `make db-up` |
| `make verify-data` | Compare snapshots, lineups and screenshots with their sources; `REPAIR=1` rebuilds derived data |
| `make backup`, `make restore FILE=…`, `make test-backup` | Save, restore into an empty database, test both |
| `make publish` | Update the read-only, encrypted copy on GitHub Pages |
| `make import-published` | Load the published copy into an empty database on another computer |
| `make sync` | Combine the data of two computers through a private, encrypted repository |
| `make benchmark` | Time the reads with 5,000 invented games in a throwaway database; about two minutes |
| `make vuln` | Check Go and its dependencies for known vulnerabilities; needs a network, also runs weekly in CI |
| `make fmt`, `make check` | Format; lint, test and build before every commit |

## Where to look

| Topic | File |
|---|---|
| Packages and dependencies | `docs/architecture.md` |
| Terms and business rules | `docs/domain-model.md` |
| Tables and constraints | `docs/database-schema.md` |
| Endpoints and error format | `docs/api-contracts.md` |
| Formulas, reliability, recalculation | `docs/analytics.md` |
| Extraction, matching, confirmation | `docs/screenshot-ingestion.md` |
| Colours, type, states and charts | `docs/design-system.md` |
| Issue order and coverage | `docs/development-roadmap.md` |
| How the squad uses it | `docs/user-guide.md` |
| Why it is this way | `docs/decisions/README.md` |

## Module boundaries

- `analytics` is pure: no database, network, clock or logging.
- `vision` knows nothing about players or games.
- Only `games` writes verified game tables.
- Handlers decode, call one service method and encode.
- Create a package when its first issue needs it. Add an interface only for two real implementations.

## Rules that must not break

- Only an exact gamertag match identifies a player. Never use position or statistics.
- Build position and position played are different. Position alone never proves which build was used.
- Extracted data is untrusted. Only an explicit confirm creates a game or build.
- Never alter an original screenshot or a finished extraction.
- Missing is `NULL`, never zero, in the database, API, formulas and interface.
- Confirming twice or uploading twice never creates a second game.
- Games are corrected or voided with a reason and an audit entry, never deleted.
- Lineup identity is player + build + position played for every member, independent of order.
- Matchups are confirmed, assumed or unavailable. Never store or present an assumption as confirmed.
- Never describe plus/minus as an individual defensive measure.
- A page shows how many games its numbers rest on once, and a number that rests on fewer says so. Fewer than 5 games is never ranked or recommended.

## Database

- Never edit a merged migration; add a new one. Provide a working `Down`.
- Enforce a rule with a constraint when PostgreSQL can express it, and test that bad data is rejected.
- One transaction per use case. The audit entry belongs in the same transaction.
- Do not edit `backend/internal/db`; it is generated.
- Squad-owned queries always filter by `squad_id`.

## Analytics

- Put formulas in `analytics` with a test for normal, missing and zero-denominator input.
- Ratios are sums over sums, using only games where every input exists.
- Raise `formula_version` whenever a result could change, and update `docs/analytics.md`.
- Label estimates as estimates.

## Code

- Prefer the standard library, then an existing dependency. Justify a new one in the issue.
- Go: wrap errors with context, pass `context.Context`, log with `slog`, keep `gofmt` and the linter clean.
- TypeScript: strict mode, no `any`, no statistics calculated in components.
- Comment only what the code cannot show.

## Frontend

- Dark, dense sports-analytics style. No decorative charts, gradient filler or walls of cards.
- Use only the tokens in `frontend/src/index.css`. Tailwind's own colours and text sizes are switched off.
- Every view has loading, empty, error and success states and works by keyboard.
- Use the UI UX Pro Max skill for design decisions, and Frontend Design if it is installed.

## Testing

- Pure logic gets unit tests. Constraints, transactions and queries get integration tests on real PostgreSQL.
- Use anonymised fixtures. Never commit real gamertags or screenshots.
- Run the narrow test first, then `make check`, and `make test-integration` for database work. Never report a check that was not run.

## Workflow

1. Pick an open issue whose prerequisites are closed.
2. Read its acceptance criteria and only the relevant code and docs.
3. Branch as `<issue>-short-name`. Implement only that scope.
4. Add tests, update the docs the change affects, and run `make check`.
5. Reference the issue in the commit. Close it only when every criterion is verified.
6. Open a new issue for anything extra instead of widening the current one.

Report: issue, what changed, tests run with results, docs updated, what is left.

## Security

- Never commit `.env`, keys or anything under `data/`.
- There is no authentication, so the API and PostgreSQL bind to `127.0.0.1` only.

## Later, not now

Authentication, billing, cloud hosting and other NBA 2K editions are out of scope. Keep `squad_id`, `edition` and
`actor_user_id` in place so they remain possible.
