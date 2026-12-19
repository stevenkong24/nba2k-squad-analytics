# Database schema

PostgreSQL 18. This is the target design. Each slice below is delivered and tested by its own issue, and slices marked *migrated* exist. Once a migration lands it is
authoritative; update this file in the same change.

## Conventions

- Primary keys are `uuid DEFAULT uuidv7()`. Timestamps are `timestamptz`.
- Closed sets are `text` with a `CHECK`, not enum types, because they are easier to change.
- Positions are `PG`, `SG`, `SF`, `PF`, `C`.
- Unknown is `NULL`. No statistic column has a default.
- Squad-owned rows carry `squad_id`, so queries and constraints can stay inside one squad.

## Slice 1: identity (migrated)

| Table | Columns | Constraints |
|---|---|---|
| `game_editions` | `code` PK, `name` | Seeded with `nba2k27` |
| `users` | `id`, `display_name`, `created_at` | Future-ready; nothing authenticates yet |
| `squads` | `id`, `name`, `data_revision bigint default 0`, timestamps | |
| `players` | `id`, `user_id?`, `display_name`, `bio?`, `archived_at?`, timestamps | `user_id` unique |
| `player_gamertags` | `id`, `player_id`, `platform`, `gamertag`, `gamertag_key`, `is_current`, `created_at` | `gamertag_key` generated as `lower(gamertag)`; unique `(platform, gamertag_key)`; one current per player and platform; `platform` is `playstation`, `xbox`, `switch` or `pc`; the label `AI Player` is refused |
| `squad_memberships` | `id`, `squad_id`, `player_id`, `joined_at`, `left_at?` | One active membership per squad and player |

## Slice 2: audit (migrated)

| Table | Columns | Constraints |
|---|---|---|
| `audit_log` | `id`, `squad_id?`, `actor_user_id?`, `entity_type`, `entity_id`, `action`, `before jsonb?`, `after jsonb?`, `reason?`, `created_at` | Trigger rejects update, delete and truncate; index on `(entity_type, entity_id, created_at)` |

## Slice 3: builds (migrated)

| Table | Columns | Constraints |
|---|---|---|
| `attribute_definitions` | `edition`, `key`, `label`, `category`, `min_value`, `max_value`, `sort_order` | PK `(edition, key)`. A new attribute is a new row, not new DDL |
| `builds` | `id`, `player_id`, `edition`, `nickname`, `position`, `height_in?`, `weight_lb?`, `wingspan_in?`, `overall?`, `ingestion_id?`, `archived_at?`, timestamps | Unique `(id, player_id)` and `(id, edition)` as foreign-key targets; nickname unique per player and edition while active; `ingestion_id` unique |
| `build_attributes` | `build_id`, `edition`, `key`, `value` | PK `(build_id, key)`; FK `(build_id, edition)`; FK `(edition, key)`. No row means unknown |

`builds.ingestion_id` leads to the original screenshots, so slice 4 adds that foreign key.

## Slice 4: ingestion (migrated)

| Table | Columns | Constraints |
|---|---|---|
| `uploads` | `id`, `squad_id`, `sha256`, `mime_type`, `byte_size`, `original_filename?`, `created_at` | Unique `(squad_id, sha256)` |
| `ingestions` | `id`, `squad_id`, `edition`, `kind` (`build`, `game`), `status`, `draft jsonb?`, `revision`, timestamps | Status is one of those in [screenshot-ingestion.md](screenshot-ingestion.md) |
| `ingestion_uploads` | `ingestion_id`, `upload_id`, `squad_id`, `ordinal` | Composite FKs keep both in the same squad |
| `extractions` | `id`, `ingestion_id`, `attempt`, `status`, `locked_until?`, `provider?`, `model?`, `prompt_version?`, `raw_response jsonb?`, `payload jsonb?`, `error?`, `created_at`, `finished_at?` | Unique `(ingestion_id, attempt)`; one open attempt per ingestion; trigger freezes finished rows |

`extractions` is also the work queue, so there is no separate jobs table.

## Slice 5: games (migrated)

| Table | Columns | Constraints |
|---|---|---|
| `games` | `id`, `squad_id`, `edition`, `ingestion_id`, `played_at`, `played_at_precision` (`minute`, `day`), `our_score`, `opponent_score`, `result`, `ended_early`, `opponent_name?`, `metadata jsonb`, `fingerprint?`, `revision`, `voided_at?`, timestamps | `ingestion_id` unique; `result` agrees with the score unless `ended_early`; unique `(squad_id, fingerprint)` while not voided; index `(squad_id, played_at desc, id)` |
| `game_participants` | `id`, `game_id`, `side`, `slot` 1–5, `gamertag?`, `is_ai`, `player_id?`, `build_id?`, `position_played?` | Unique `(game_id, side, slot)` and `(game_id, player_id)`; FK `(build_id, player_id)` to `builds`; a registered player on our side needs build and position; an AI player is never registered |
| `player_game_stats` | `participant_id` PK, `minutes`, `pts`, `fgm`, `fga`, `tpm`, `tpa`, `ftm`, `fta`, `oreb`, `dreb`, `reb`, `ast`, `stl`, `blk`, `tov`, `pf`, `plus_minus` (all nullable), `extra jsonb` | Non-negative except `plus_minus`; made ≤ attempted; `tpm` ≤ `fgm`; `tpa` ≤ `fga`; `oreb` and `dreb` ≤ `reb` |
| `game_team_stats` | `game_id`, `side`, the team totals | Only when a totals row was visible |

## Slice 6: defensive assignments (migrated)

| Table | Columns | Constraints |
|---|---|---|
| `defensive_assignments` | `id`, `game_id`, `defender_participant_id`, `opponent_participant_id?`, `status` (`confirmed`, `unavailable`), `note?`, `created_at` | Composite FKs force the same game, defender on `ours` and opponent on `opponent`; opponent is null exactly when `unavailable` |

There is deliberately no `assumed` status in storage.

## Slice 7: derived data (rebuildable) (migrated)

| Table | Columns | Constraints |
|---|---|---|
| `lineups` | `id`, `squad_id`, `size` 2–4, `signature` | Unique `(squad_id, signature)` |
| `lineup_members` | `lineup_id`, `player_id`, `build_id`, `position_played` | FK `(build_id, player_id)` |
| `lineup_games` | `lineup_id`, `game_id` | PK on both |
| `analytics_snapshots` | `squad_id`, `subject_type`, `subject_key`, `formula_version`, `data_revision`, `games`, `payload jsonb`, `computed_at` | PK `(squad_id, subject_type, subject_key)` |

Triggers on `games`, `game_participants`, `player_game_stats`, `game_team_stats` and `defensive_assignments` increment
`squads.data_revision` in the same transaction as the change. See [analytics.md](analytics.md#recalculation).

## Migrations

`backend/migrations/NNNNN_name.sql`, run by goose (`make migrate`). Never edit a migration that has been merged; add
another. SQLC reads the same files, so run `make generate` after any change to migrations or queries.
