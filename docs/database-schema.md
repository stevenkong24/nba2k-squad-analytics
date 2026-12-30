# Database schema

PostgreSQL 18. The migrations are authoritative; update this file in the same change.

## Conventions

- Primary keys are `uuid DEFAULT uuidv7()`. Timestamps are `timestamptz`.
- Closed sets are `text` with a `CHECK`, not enum types, because they are easier to change.
- Positions are `PG`, `SG`, `SF`, `PF`, `C`.
- Unknown is `NULL`. No statistic column has a default.
- Squad-owned rows carry `squad_id`, so queries and constraints can stay inside one squad.

## Slice 1: identity

| Table | Columns | Constraints |
|---|---|---|
| `game_editions` | `code` PK, `name` | Seeded with `nba2k27` |
| `users` | `id`, `display_name`, `created_at` | Future-ready; nothing authenticates yet |
| `squads` | `id`, `name`, `data_revision bigint default 0`, timestamps | |
| `players` | `id`, `user_id?`, `display_name`, `bio?`, `archived_at?`, timestamps | `user_id` unique |
| `player_gamertags` | `id`, `player_id`, `gamertag`, `gamertag_key`, `is_current`, `created_at` | `gamertag_key` generated as `lower(gamertag)`; unique `gamertag_key`; one current per player; the label `AI Player` is refused |
| `squad_memberships` | `id`, `squad_id`, `player_id`, `joined_at`, `left_at?` | One active membership per squad and player |

## Slice 2: audit

| Table | Columns | Constraints |
|---|---|---|
| `audit_log` | `id`, `squad_id?`, `actor_user_id?`, `entity_type`, `entity_id`, `action`, `before jsonb?`, `after jsonb?`, `reason?`, `created_at` | Trigger rejects update, delete and truncate; index on `(entity_type, entity_id, created_at)` |

## Slice 3: builds

| Table | Columns | Constraints |
|---|---|---|
| `attribute_definitions` | `edition`, `key`, `label`, `category`, `min_value`, `max_value`, `sort_order` | PK `(edition, key)`. A new attribute is a new row, not new DDL |
| `builds` | `id`, `player_id`, `edition`, `nickname`, `position`, `height_in?`, `weight_lb?`, `wingspan_in?`, `overall?`, `ingestion_id?`, `archived_at?`, timestamps | Unique `(id, player_id)` and `(id, edition)` as foreign-key targets; nickname unique per player and edition while active; `ingestion_id` unique |
| `build_attributes` | `build_id`, `edition`, `key`, `value` | PK `(build_id, key)`; FK `(build_id, edition)`; FK `(edition, key)`. No row means unknown |

`builds.ingestion_id` leads to the original screenshots, so slice 4 adds that foreign key.

## Slice 4: ingestion

| Table | Columns | Constraints |
|---|---|---|
| `uploads` | `id`, `squad_id`, `sha256`, `mime_type`, `byte_size`, `original_filename?`, `created_at` | Unique `(squad_id, sha256)` |
| `ingestions` | `id`, `squad_id`, `edition`, `kind` (`build`, `game`), `status`, `draft jsonb?`, `revision`, timestamps | Status is one of those in [screenshot-ingestion.md](screenshot-ingestion.md) |
| `ingestion_uploads` | `ingestion_id`, `upload_id`, `squad_id`, `ordinal` | Composite FKs keep both in the same squad |
| `extractions` | `id`, `ingestion_id`, `attempt`, `status`, `locked_until?`, `provider?`, `model?`, `prompt_version?`, `raw_response jsonb?`, `payload jsonb?`, `error?`, `created_at`, `finished_at?` | Unique `(ingestion_id, attempt)`; one open attempt per ingestion; trigger freezes finished rows |

`extractions` is also the work queue, so there is no separate jobs table.

## Slice 5: games

| Table | Columns | Constraints |
|---|---|---|
| `games` | `id`, `squad_id`, `edition`, `ingestion_id`, `our_score`, `opponent_score`, `result`, `ended_early`, `opponent_name?`, `metadata jsonb`, `fingerprint?`, `revision`, `played_at?`, `voided_at?`, timestamps | `ingestion_id` unique; `result` agrees with the score unless `ended_early`; unique `(squad_id, fingerprint)` while not voided; index `(squad_id, coalesce(played_at, created_at) desc, id)`. `played_at` is set on insert by `ingestion_time(ingestion_id)`: the earliest of `screenshot_time(original_filename)` over the ingestion's uploads, which reads Xbox's `YYYY_MM_DD-hh_mm_ss` name in UTC and is null for any other name |
| `game_participants` | `id`, `game_id`, `side`, `slot` 1–5, `gamertag?`, `is_ai`, `player_id?`, `build_id?`, `position_played?`, `left_early?` (`graded_out`, `fouled_out`) | Unique `(game_id, side, slot)` and `(game_id, player_id)`; FK `(build_id, player_id)` to `builds`; a registered player on our side needs build and position; an AI player is never registered; `left_early` only for a registered player on our side |
| `player_game_stats` | `participant_id` PK, `pts`, `fgm`, `fga`, `tpm`, `tpa`, `ftm`, `fta`, `reb`, `ast`, `stl`, `blk`, `tov`, `pf` (all nullable), `extra jsonb` | Non-negative; made ≤ attempted; `tpm` ≤ `fgm`; `tpa` ≤ `fga` |
| `game_team_stats` | `game_id`, `side`, the team totals | Only when a totals row was visible |

## Slice 6: defensive assignments

| Table | Columns | Constraints |
|---|---|---|
| `defensive_assignments` | `id`, `game_id`, `defender_participant_id`, `opponent_participant_id?`, `status` (`confirmed`, `unavailable`), `note?`, `created_at` | Composite FKs force the same game, defender on `ours` and opponent on `opponent`; opponent is null exactly when `unavailable` |

There is deliberately no `assumed` status in storage.

## Slice 7: derived data (rebuildable)

| Table | Columns | Constraints |
|---|---|---|
| `lineups` | `id`, `squad_id`, `size` 2–4, `signature` | Unique `(squad_id, signature)` |
| `lineup_members` | `lineup_id`, `player_id`, `build_id`, `position_played` | FK `(build_id, player_id)` |
| `lineup_games` | `lineup_id`, `game_id` | PK on both |
| `analytics_snapshots` | `squad_id`, `subject_type`, `subject_key`, `formula_version`, `data_revision`, `games`, `payload jsonb`, `computed_at` | PK `(squad_id, subject_type, subject_key)` |

Triggers on `games`, `game_participants`, `player_game_stats`, `game_team_stats` and `defensive_assignments` increment
`squads.data_revision` in the same transaction as the change. See [analytics.md](analytics.md#recalculation).

## Slice 8: goals

| Table | Columns | Constraints |
|---|---|---|
| `squad_goals` | `id`, `squad_id`, `metric`, `direction` (`at_most`, `at_least`), `target`, `archived_at?`, timestamps | `metric` is a team metric other than win rate and margin; `target` is 0 to 1 for a percentage, −300 to 300 for the rebound margin and 0 to 300 otherwise; unique `(squad_id, metric, direction, target)` while active |

A new team metric that may be a goal needs a migration that widens the `metric` check; a test compares it with the code.

## Slice 9: sync

| Table | Columns | Constraints |
|---|---|---|
| `sync_state` | `only_row`, `commit_id`, `synced_at` | At most one row; `commit_id` is a Git commit |

## Migrations

`backend/migrations/NNNNN_name.sql`, run by goose (`make migrate`). Never edit a migration that has been merged; add
another. SQLC reads the same files, so run `make generate` after any change to migrations or queries.
