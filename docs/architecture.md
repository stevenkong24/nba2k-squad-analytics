# Architecture

A local-first modular monolith: one Go process, one PostgreSQL database, one React application and a folder of original
screenshots.

```mermaid
flowchart LR
    UI[React app] -->|REST /api/v1| HTTP[httpapi]
    HTTP --> D[Domain packages]
    D --> DB[(PostgreSQL)]
    D --> AN[analytics: pure functions]
    D --> FS[Screenshots on disk]
    D -->|recap, when asked| DC[Discord webhook]
    W[Extraction worker] --> V[vision.Extractor]
    W --> DB
    V --> P[Local reader with Tesseract]
```

## Backend packages

All under `backend/internal/`. Programs are in `backend/cmd/`: `server` is the API and the worker, `maintain` verifies and
rebuilds derived data, loads the published copy and syncs two computers, `benchmark` measures reads, and `e2edb` empties the browser tests' database.

| Package | Owns | May import |
|---|---|---|
| `httpapi` | Routing, decoding, error format | Every domain package |
| `squads`, `players`, `builds` | Roster, goals, gamertags, builds, attributes | `db`, `audit`; `squads` also `analytics`, for the metrics a goal may use |
| `uploads` | Storing and serving original images | `db` |
| `vision` | `Extractor` interface, the local reader and the fake one | Nothing internal |
| `ingestion` | Ingestion state, worker, validation, matching, drafts, confirmation | `uploads`, `vision`, `players`, `builds`, `games` |
| `games` | Verified games, duplicates, corrections | `db`, `audit`, `lineups` |
| `lineups` | Signatures and lineup membership | `db` |
| `matchups` | Assignments and matchup classification | `db`, `audit` |
| `analytics` | Formulas, aggregation, reliability, lineup scoring | Nothing internal; no I/O |
| `reports` | Loads source rows, calls `analytics`, manages snapshots | `db`, `analytics`, `games`, `lineups`, `matchups` |
| `published` | Opening the published copy and loading it into an empty database | `db`, `squads`, `players`, `builds`, `games`, `matchups` |
| `combine` | Merging the source records of two computers and moving them through a private Git repository | `db`, `audit`, `squads`, `builds`, `games`, `uploads` |
| `discord` | The text of a session's recap, and posting it to a webhook | `reports`, `analytics` |
| `audit` | Append-only change records | `db` |
| `db` | Generated SQLC code | Nothing |
| `dbtest`, `scratchdb` | Throwaway databases for tests and the benchmark | Nothing internal |
| `fault` | Expected errors that may be shown to a user | Nothing; any package may import it |

Rules:

- `analytics` does no I/O. It takes rows and returns results, so every formula is testable without a database.
- `vision` knows nothing about players or games. It turns images into an untrusted, schema-shaped payload.
- Only `games` writes verified game tables. Ingestion hands it a complete, validated command.
- Handlers decode, call one service method and encode. Business rules do not live in handlers or React components.
- Interfaces are declared only where there are two implementations. `vision.Extractor` is the only one: local and fake.

## Request and background work

Writes use one transaction per use case. Extraction is slow, so the API queues an `extractions` row and a goroutine in
the same process claims it with `FOR UPDATE SKIP LOCKED` and a lease. If the process dies, the lease expires and the
attempt is retried. The frontend polls the ingestion until its status changes.

## Frontend

React, TypeScript, Tailwind and Vite, in `frontend/src/`. `api/` holds the typed client, `components/` the shared UI,
`sections.ts` the navigation, and `pages/` one folder per section. Values arrive already calculated; the frontend formats and never
derives statistics.

Every page address contains the squad, for example `/squads/{id}/players`. Filters belong in the address too, so links and
the back button work. TanStack Query loads and caches data. Failed requests become an `ApiError` with typed field errors,
and are retried only when the person asks. In development, Vite proxies `/api` to the Go server.

### Published copy

`make publish` builds the frontend in the mode `published` and asks a running API everything its pages can ask
(`frontend/publish/export.ts`), up to 8 questions at once. The answers are encrypted into one file, `data.bin`. In that mode `api()` takes answers from the
decrypted file (`frontend/src/published/`) instead of the network, and everything that changes data is hidden. No statistic is
calculated there: filters only leave rows out, and a filter that would change a number is refused. A page that sends a new
request also needs it in `export.ts`.

### Sync

`make sync` runs `maintain sync`, which is the package `combine`:

1. Download the newest version from `SYNC_REPO`: the file `data` with every source record, and one file per screenshot.
2. In one transaction, lock and read the source tables, compare both sides with the last synced version, and write the difference. The
   domain packages write their own tables. Everything is read again and must equal the plan, or the transaction is cancelled.
3. Upload the result as a new version. If the other computer uploaded meanwhile, start again. A version is never replaced.

`sync_state` names the newest version whose data this database contains. It is set together with the merge, so a failed upload loses nothing.
The first sync has no such version and uses the audit entry `imported` to see what changed since the published copy was loaded.

Records are matched by ID, and gamertags, memberships and screenshots by content. Derived data, unfinished and discarded imports are never
synced. A computer refuses data from a newer schema and accepts older data, in which new fields are empty. **A migration that adds or changes a source
column must also change `State`** or the record types it uses, and must say what the old data means.

## Security and privacy

- The API and PostgreSQL bind to `127.0.0.1`. There is no authentication, so neither may be exposed to a network before
  it exists.
- The published copy is public but encrypted with AES-256-GCM, with a key made from `SITE_PASSWORD` by PBKDF2. Its strength is
  that of the password. Screenshots are never published; gamertags are, encrypted.
- `make sync` uploads screenshots and all data, encrypted with AES-256-GCM and a key made from `SYNC_PASSWORD` by PBKDF2. Hashes of screenshots, file sizes and
  times of uploads are visible to whoever can read the private repository.
- Otherwise only posting a recap to Discord sends data to another service, and only when a person presses the button. It holds player names and statistics, never
  gamertags or screenshots. The webhook's link is a secret in `.env` and stays out of answers, logs and errors.
- Uploads are checked by decoding the image, not by extension, and are size-limited.
- Extracted text is untrusted: it is validated, never executed, and rendered as text.
- Real screenshots contain other people's gamertags. They stay out of Git and are read on this computer, never sent to
  an outside service.

## Growth without redesign

| Future need | What already allows it |
|---|---|
| Several squads | `squad_id` on owned rows and squad-scoped routes. `TestSquadIsolation` asks every squad route for another squad's data, and fails for a route without a case |
| Accounts | `users`, `players.user_id`, `audit_log.actor_user_id` |
| New NBA 2K release | `game_editions` and `attribute_definitions` rows. `TestEditionsDoNotMix` checks the edition filter of every report |
| Another vision provider | A new `vision.Extractor` adapter |

Decisions and their trade-offs are in [decisions/](decisions/).
