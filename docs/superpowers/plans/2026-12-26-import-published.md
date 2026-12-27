# Import Published Copy Implementation Plan

**Goal:** Load the encrypted published copy into an empty database.
**Architecture:** Package `published` opens the file and coordinates one transaction. Each domain package gets an `Import` that writes its own tables with given IDs.
**Tech Stack:** Go standard library (`crypto/pbkdf2`, AES-GCM, gzip), SQLC. No new dependency.
**Spec:** `docs/superpowers/specs/2026-12-26-two-computers-design.md`, part 1. Issue #163. Executed inline.

## Global Constraints

- Only `games` writes game tables; ingestions are written by the coordinator through `db`. Missing is NULL. Assumed matchups are never stored.
- One transaction. The database must have no squad, player, build or game. The password never appears in output.

## Review Focus

- A wrong password or a damaged file changes nothing (task 1).
- A second run changes nothing (task 2).
- A voided game with the same fingerprint as another game loads (task 2).
- A value the copy has but the import would lose stops it (task 2).
- A published automatic goal does not become the squad's own goal (task 2).

## Tasks

- [ ] **1. Open the file.** `published.Open(file []byte, password string) (*Bundle, error)`; layout salt 16, iv 12, ciphertext; PBKDF2-SHA-256, 2,000,000
  rounds; gzip JSON. Tested with a small file made by `seal` in `bundle.ts`, so both languages agree.
- [ ] **2. Import.** `published.Import(ctx, pool, *Bundle) (Summary, error)` with `Import` in `squads`, `players`, `builds`, `games` and `matchups`.
  Integration test: make data through the services, bundle the services' answers, import into a second database, compare; then the cases above.
- [ ] **3. Command and history.** `maintain import-published FILE`, `scripts/import-published.sh`, `make import-published`, the event `imported` on the game page; README, architecture, user guide.
- [ ] **4. Prove it on the real copy.** Import, `verify-data`, export again locally and compare every published statistic.
