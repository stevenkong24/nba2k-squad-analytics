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
    W[Extraction worker] --> V[vision.Extractor]
    W --> DB
    V --> P[External provider]
```

## Backend packages

All under `backend/internal/`. Packages are created when their first issue needs them.

| Package | Owns | May import |
|---|---|---|
| `httpapi` | Routing, decoding, error format | Every domain package |
| `squads`, `players`, `builds` | Roster, gamertags, builds, attributes | `db`, `audit` |
| `uploads` | Storing and serving original images | `db` |
| `vision` | `Extractor` interface and provider adapters | Nothing internal |
| `ingestion` | Ingestion state, worker, validation, matching, drafts, confirmation | `uploads`, `vision`, `players`, `builds`, `games` |
| `games` | Verified games, duplicates, corrections | `db`, `audit`, `lineups` |
| `lineups` | Signatures and lineup membership | `db` |
| `matchups` | Assignments and matchup classification | `db`, `audit` |
| `analytics` | Formulas, aggregation, reliability, lineup scoring | Nothing internal; no I/O |
| `reports` | Loads source rows, calls `analytics`, manages snapshots | `db`, `analytics`, `lineups`, `matchups` |
| `audit` | Append-only change records | `db` |
| `db` | Generated SQLC code | Nothing |
| `fault` | Expected errors that may be shown to a user | Nothing; any package may import it |

Rules:

- `analytics` does no I/O. It takes rows and returns results, so every formula is testable without a database.
- `vision` knows nothing about players or games. It turns images into an untrusted, schema-shaped payload.
- Only `games` writes verified game tables. Ingestion hands it a complete, validated command.
- Handlers decode, call one service method and encode. Business rules do not live in handlers or React components.
- Interfaces are declared only where there are two implementations. `vision.Extractor` is the first: real and fake.

## Request and background work

Writes use one transaction per use case. Extraction is slow, so the API queues an `extractions` row and a goroutine in
the same process claims it with `FOR UPDATE SKIP LOCKED` and a lease. If the process dies, the lease expires and the
attempt is retried. The frontend polls the ingestion until its status changes.

## Frontend

React, TypeScript, Tailwind and Vite, in `frontend/src/`. `api/` holds the typed client, `components/` the shared UI,
`sections.ts` the navigation, and `pages/` one folder per section once it is built. Values arrive already calculated; the frontend formats and never
derives statistics.

Every page address contains the squad, for example `/squads/{id}/players`. Filters belong in the address too, so links and
the back button work. TanStack Query loads and caches data. Failed requests become an `ApiError` with typed field errors,
and are retried only when the person asks. In development, Vite proxies `/api` to the Go server.

## Security and privacy

- The API and PostgreSQL bind to `127.0.0.1`. There is no authentication, so neither may be exposed to a network before
  it exists.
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
