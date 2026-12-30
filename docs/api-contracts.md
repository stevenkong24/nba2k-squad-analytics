# API contracts

JSON over REST under `/api/v1`. `GET /health` answers `ok`, or 503 when the database is unreachable.

## Conventions

- Field names are `snake_case`. IDs are UUID strings. Times are RFC 3339 in UTC.
- Unknown values are `null`, never omitted and never zero.
- Request bodies reject unknown fields.
- Lists take `limit` (default 25, maximum 100), `offset`, `sort` (`-created_at` is descending) and documented filters, and
  return `{"items": [], "total": 0, "limit": 25, "offset": 0}`.
- Endpoints marked as needing a `revision` must send the one they read. A mismatch returns 409.
- JSON bodies are limited to 1 MiB.
- Every response has an `X-Request-ID` header, which matches `request_id` in errors and in the server log.
- Requests that change data are refused when a browser sends them from another website.

Errors use `application/problem+json`:

```json
{
  "type": "validation_failed",
  "title": "The request is not valid",
  "status": 422,
  "request_id": "J5K2…",
  "errors": [{ "field": "participants[2].stats.fgm", "code": "made_exceeds_attempted", "message": "…" }]
}
```

| Status | Types |
|---|---|
| 400 | `malformed_request` |
| 403 | `cross_origin` |
| 404 | `not_found` (also an unknown path or method) |
| 409 | `revision_conflict`, `gamertag_taken`, `nickname_taken`, `duplicate_game`, `invalid_state` |
| 413, 415 | `too_large`, `unsupported_image` |
| 422 | `validation_failed`, `unacknowledged_warnings` |
| 502 | `discord_failed`: refused, or not confirmed, in which case the message may have arrived |
| 500 | `internal` (details are logged, not returned) |

Every metric has the same shape:

```json
{ "value": 0.541, "sample_size": 12, "reliability": "low", "estimate": false, "unavailable_reason": null }
```

## Endpoints

`S` stands for `/squads/{squad_id}`.

| Method and path | Purpose |
|---|---|
| `GET POST /squads`, `GET PATCH S` | Squads |
| `GET POST S/members`, `DELETE S/members/{player_id}` | Active members; delete ends the membership and keeps history; adding an active member returns `invalid_state` |
| `GET POST /players`, `GET PATCH /players/{id}` | Players; `POST` needs a first gamertag; `PATCH` takes `archived`, and `"bio": ""` clears it; `include_archived=true` lists archived players too |
| `POST /players/{id}/gamertags` | Set the current gamertag, keeping the previous one. Returns the player |
| `GET POST /players/{id}/builds`, `GET PATCH /builds/{id}` | Builds; `POST` needs `edition`, `nickname` and `position`; `PATCH` takes `archived`, changes only the fields sent, and `null` makes a number unknown; `include_archived=true` as for players |
| `GET /editions/{code}/attributes` | Attribute definitions in the game's order: `key`, `label`, `category`, `min`, `max` |
| `POST S/ingestions` | Multipart: `kind` (`build` or `game`), `edition`, and one to four files named `images`. Returns 202 and the ingestion. When an image already belongs to one that was not discarded, returns 200 and that one with `"repeated": true`, and stores nothing. An unusable image is named in `errors` as `images[0]` |
| `GET S/ingestions/{id}` | One ingestion |
| `GET S/ingestions` | Newest first; filters `status` and `kind`. The status `open` means neither confirmed nor discarded. Items have `id`, `kind`, `status`, `upload_ids`, `build_id`, `game_id`, `created_at` |
| `PUT S/ingestions/{id}/draft` | Replace the draft; needs `revision` and `draft`. Returns the ingestion |
| `POST S/ingestions/{id}/extractions` | Read the screenshots again. Keeps a saved draft unless `replace_draft` is true. `invalid_state` while one is running |
| `POST S/ingestions/{id}/confirm` | Persist; sends `revision` and `acknowledged_warnings`. Returns the build or game; confirming again returns the same one |
| `POST S/ingestions/{id}/discard` | Abandon. Returns the ingestion |
| `GET S/uploads/{id}/image` | Original image |
| `GET S/games`, `GET S/games/{id}` | Newest first. Filters: `edition`, `result`, `player_id`, `build_id`, `position`, `include_voided`. Player, build and position must fit the same row on our side |
| `PUT S/games/{id}` | Correct: `revision`, `reason`, `acknowledged_warnings` and the whole `game`. The rules are those of confirming. Not for a voided game |
| `POST S/games/{id}/void`, `POST S/games/{id}/restore` | Exclude from analytics, or include again; needs `reason` |
| `GET S/games/{id}/history` | `action`, `reason`, `changes` and `created_at` of every audit entry, oldest first |
| `GET PUT S/games/{id}/assignments` | Matchups of your players. `PUT` replaces every record: `game_revision` and `entries` with `participant_id`, `status` (`confirmed` or `unavailable`) and `opponent_ids`. A defender without an entry goes back to what can be assumed |
| Every `GET S/analytics/…` | Also takes `from` and `to`, RFC 3339 times such as `2026-12-01T00:00:00-05:00`: only games played from `from` until before `to` count, and games without `played_at` are left out. Such a result is computed for the request and never stored. `422` with `invalid_time`, or `before_from` when `to` is not after `from` |
| `GET S/analytics/overview` | Record, team metrics, `recent_change` (the last 5 games minus all before them, without a metric that has fewer than 5 games on either side), form, streak, and games whose totals disagree |
| `GET S/analytics/trends` | `subject` (`squad`, `player`, `build`, `lineup`, `defender`), `id`, `metric`, `bucket` (`game` or `week`, which needs `tz`) |
| `GET S/analytics/players`, `…/players/{id}` | Ranked list; detail with `positions`, `builds`, `matchups` and `left_early`, the number of games by reason |
| `GET S/analytics/builds`, `…/builds/{id}` | Ranked list; detail with `positions`, `matchups` and `compatibility` |
| `GET S/analytics/ratings` | Every build with `rating` (`overall` and `components`, as in the optimiser), `rank`, `position_rank` of `position_total`, `record` and `matchups` |
| `GET S/analytics/lines` | Every game line of the squad's players, newest first: the game log's fields with `player_id` and `milestones`. Also `records`, each `{key, kind: fame or shame, entries}` with every game placed 3rd or better (`place`, `game_id`, `player_id`, `build_id`, `value`); equal values share a `place` and the next skips as many, newest first among them, `milestones` counted for each player, and `exits`, each `{reason, holders}` for `graded_out` and `fouled_out` with who left early (`place`, `player_id`, `count`, `game_ids` newest first), most often first |
| `GET S/analytics/sessions` | Sessions, newest first: `id`, `start`, `end`, `games`, `wins` and `losses`; and `undated_games`, which belong to none |
| `GET S/analytics/sessions/{id}` | The session with the game `id`: also `results` in order, `players` with `totals` and `metrics`, `lines`, `best` and `worst` by Game Score, the `records` its games hold, and `lineups` |
| `GET POST S/analytics/sessions/{id}/recap` | `GET` returns the `text` for Discord with days in the zone `tz` (UTC without it), and `ready`, whether a webhook is set up. `POST` sends it: `text` must be what `GET` returned, or it returns `revision_conflict`; without a webhook `invalid_state`. Returns 204 when Discord confirms the message. Neither takes `from`, `to` or `edition` |
| `GET S/analytics/wrapped` | The season up to `end`, also before then, when the interface hides it: `squad` and `players`, each with what its story tells, and `undated_games`, which are left out. Lists such as `biggest_win` or `best` hold more than one entry only when it is shared, and are empty without one. `averages` holds only metrics with 5 games. A `title` has a `key`, the `value` per game and the `average` of all our players; for `glue` the value is games. No title is `null` |
| `GET S/analytics/session_order` | `items` for each `place` in a session, where 4 is the fourth and later: `team` and `players`, each with a record and metrics; `undated_games` are left out |
| `GET S/analytics/balance` | The squad's `balanced` and `top_heavy` games, each with a record and the team metrics; `limit` is the top scorer's share from which a game is top-heavy, and `left_out_games` have no share |
| `GET S/analytics/careers` | `items` with `player_id`, `games` and `totals`, each with a `key`, the `total` (`null` when never recorded), `missing_games`, the `next` milestone and what is `remaining`. Not ranked |
| `GET S/analytics/awards` | `items` for each `month`, newest first, in the zone `tz` (UTC without it): its `games` and `awards`, each with a `key` (`player`, `scorer`, `matchup`, `improved`) and `winners` with `player_id`, `value`, `games` and `assumed_games`. A session has `awards` too |
| `GET S/analytics/closeness` | Games within `limit` points and the others: `team` and each of `players` with `close`, `other` and `difference`; `ended_early_games` are left out |
| `GET S/analytics/consistency` | `items` with `player_id` and, for `points` and `game_score`, the `sample_size`, `reliability`, `low`, `median` and `high`, and `lower_quartile`, `upper_quartile`, `big_games` and `poor_games`, which are `null` with fewer than 5 games. Not ranked |
| `GET S/analytics/outcomes` | The squad's `won` and `lost` games, each with a record and the team metrics, and their `difference`, which leaves out a metric with fewer than 5 games on either side and those that follow from the result |
| `POST S/goals`, `PATCH S/goals/{id}` | A goal: `metric` (a team metric other than `win_rate` and `margin`), `direction` (`at_most` or `at_least`) and `target`, where a percentage is a fraction. `PATCH` changes only the fields sent and takes `archived`. `invalid_state` when the same goal is active already |
| `GET S/analytics/goals` | Every active goal in `items`, then up to three with `automatic: true`, which are worked out from wins and losses: `met`, the share of games as a metric, `when_met` and `when_missed` records, `missing_games` without a value, and the `last` ten games with `value` and `met`, which are `null` without a value; also `guest_games` and `ended_early_games`. Automatic goals need `needed` wins and as many losses; `wins` and `losses` are what there is, without games that ended early. Never stored |
| `GET S/analytics/quarters` | `quarters` 1 to 4 with the metrics `scored`, `conceded` and `margin` and the counts `won`, `tied` and `lost`; `checkpoints` after 2 and 3 quarters with a record for `leading`, `tied` and `trailing`, and the games of `comebacks` and `lost_leads`; the `overtime` record; `games` used, and `ended_early_games`, `conflict_games` and `not_recorded_games` left out |
| `GET S/analytics/games/{id}/story` | How one game went: `sentences`, and `best` with the `player_id`, `game_score` and `line` of the highest Game Score, more than one when shared. 404 for a voided game |
| `GET S/analytics/players/{id}/games`, `…/builds/{id}/games` | Game log, newest first: `items` with the fields of a `form` result, `build_id`, `position_played`, `left_early`, `line` (the thirteen counts, `null` when not recorded), `game_score`, `two_pm`, `two_pa`, `two_pct`, `three_pct`, `ft_pct` (that game's shooting splits; a percentage is `null` when not recorded or with no attempts), `matchup` (`confirmed`, `assumed`, `unavailable`), and `opponent`, `opponent_position` and `matchup_plus_minus`, which are `null` unless exactly one known opponent was guarded |
| `GET S/analytics/players/{id}/teammates`, `…/builds/{id}/teammates` | With and without each teammate, or each teammate's build with `by=build` |
| `GET S/analytics/lineups`, `…/lineups/{id}` | `size` 2–4 (default 4), `group=players`, `player_id`, `build_id`, `position`. The last three must fit one member |
| `GET S/analytics/combinations` | `by` (`build` or `position`) and `size` |
| `GET S/analytics/compare` | `type` (`player`, `build` or `lineup`) and two to four `ids`, separated by commas |
| `GET S/analytics/matchups` | `by` (`defender`, `build`, `position`), `classification=confirmed`, `player_id`, `build_id`, `position`, `opponent_position` |
| `GET /optimiser/setup` | Component names and preset weights |
| `POST S/optimiser/evaluate` | Score one configuration |
| `POST S/optimiser/recommend` | Rank candidates from allowed players, builds, positions and weights |

Analytics endpoints accept `edition`. Ranked lists also accept `metric`, `min_games`, `limit` and `offset`.

### Build

```json
{
  "id": "…", "player_id": "…", "edition": "nba2k27", "nickname": "Sniper", "position": "SG",
  "height_in": 79, "weight_lb": 180, "wingspan_in": null, "overall": 99,
  "attributes": { "close_shot": 75, "strength": null },
  "ingestion_id": null, "archived_at": null, "created_at": "…", "updated_at": "…"
}
```

A response lists every attribute of the edition, with `null` for unknown. `attributes` in a request replaces all of them: one
that is missing or `null` becomes unknown. Errors name the field, such as `attributes.steal`.

### Ingestion

```json
{
  "id": "…", "squad_id": "…", "edition": "nba2k27", "kind": "build", "status": "needs_review", "revision": 0,
  "upload_ids": ["…"],
  "extraction": {
    "id": "…", "attempt": 1, "status": "succeeded", "provider": "local", "model": "…",
    "payload": { "overall": { "value": null, "confidence": "low" } },
    "error": null, "created_at": "…", "finished_at": "…"
  },
  "draft": {
    "player_id": null, "nickname": "Sniper", "position": "SG", "height_in": 79, "weight_lb": 180, "wingspan_in": 84,
    "overall": null, "attributes": { "steal": 83 }
  },
  "findings": [{ "field": "overall", "code": "missing", "message": "…", "severity": "warning" }],
  "build_id": null, "game_id": null, "created_at": "…", "updated_at": "…"
}
```

`extraction` is the latest attempt. `build_id` and `game_id` name what confirming created. `draft` starts as a copy of what was read, without a player, and may be saved incomplete.
`findings` are about the draft. Both are `null` until something was read or typed; `findings` is `[]` when nothing is wrong.
`severity` is `blocking` or `warning`. Confirming with blocking findings returns `validation_failed`. Every warning must be in
`acknowledged_warnings` as `field:code`, such as `overall:missing`, or the answer is `unacknowledged_warnings`. The payload is in [screenshot-ingestion.md](screenshot-ingestion.md#build-payload).

`suggestions`, `changes`, `unsure` and `duplicates` are for games only, and `null` for a build:

```json
{
  "suggestions": [{
    "match": { "status": "matched", "player_id": "…", "reason": "…", "candidates": [] },
    "build": {
      "build_id": null, "confidence": "low", "reasons": ["…"],
      "options": [{ "build_id": "…", "nickname": "Sniper", "position": "SG", "height_in": 79, "overall": 99, "games": 0 }]
    }
  }],
  "changes": [{ "field": "participants[9].stats.ast", "before": 0, "after": null }],
  "unsure": ["participants[3].gamertag"],
  "duplicates": [{ "game_id": "…", "created_at": "…", "exact": false }]
}
```

`unsure` names unchanged values that were read with low confidence. There is one suggestion for each participant of the draft. `match.status` is `matched`, `similar`, `unknown`, `not_member`,
`unread`, `ai` or `opponent`. `build` is `null` without a chosen player.

### Game

The draft of a game has the same shape without `id`s, names, `revision` and times:

```json
{
  "id": "…", "squad_id": "…", "edition": "nba2k27", "ingestion_id": "…", "revision": 1,
  "our_score": 70, "opponent_score": 62, "result": "win", "ended_early": false, "opponent_name": null,
  "quarters": { "ours": [22, 14, 17, 17], "opponent": [14, 16, 12, 20] },
  "participants": [{
    "id": "…", "side": "ours", "slot": 1, "gamertag": "Guard_One", "is_ai": false, "player_id": "…", "build_id": "…",
    "position_played": "PG", "left_early": null, "grade": "A", "stats": { "pts": 12, "reb": 0, "fgm": 6, "fga": 10 },
    "player_name": "Ayo", "build_nickname": "Sniper"
  }],
  "team_stats": { "ours": { "pts": 70 }, "opponent": { "pts": 62 } },
  "upload_ids": ["…"], "played_at": "2026-12-20T05:36:01Z", "voided_at": null, "created_at": "…", "updated_at": "…"
}
```

`played_at` comes from the screenshot's name and is null when the name has no time. Games are listed by it, newest first, and by
`created_at` where it is null; a result in `form` has `played_at` and `added_at` too.
`revision` above 1 means the game was changed after confirming. In `history`, a field names the side and slot, such as
`ours[1].stats.pts`. `left_early` is `graded_out`, `fouled_out` or `null`, and only
for one of our registered players. A statistics line always has all thirteen counts: `pts`, `reb`, `ast`, `stl`, `blk`, `pf`, `tov`, `fgm`, `fga`, `tpm`, `tpa`,
`ftm` and `fta`.

### Assignments

```json
{
  "game_revision": 1,
  "defenders": [{
    "participant_id": "…", "classification": "assumed", "reason": "same_position", "opponent_ids": ["…"],
    "marked_opponent_id": null
  }]
}
```

`reason` is `recorded`, `marked_unknown`, `same_position`, `nobody_at_position`, `several_at_position` or `position_missing`.
`marked_opponent_id` is whom the arrows on the screenshot point at. It is a hint and never counts by itself.

### Reports

Every analytics endpoint returns the same envelope:

```json
{
  "data_revision": 41, "computed_at": "…",
  "names": {
    "players": { "…": "Ayo" },
    "builds": { "…": { "player_id": "…", "nickname": "Sniper", "position": "SG", "archived": false } }
  },
  "data": {
    "record": {
      "games": 12, "wins": 7, "losses": 5, "win_rate": { "value": 0.58, "sample_size": 12, "reliability": "low" },
      "adjusted_win_rate": 0.54, "interval": { "low": 0.32, "high": 0.81 }
    },
    "metrics": { "points": { "value": 14.2, "sample_size": 11, "reliability": "low", "estimate": false, "unavailable_reason": null } }
  }
}
```

`data` holds IDs only; `names` explains them. It always has a `record` and `metrics` for each subject, and more as listed above.

| Subject | Metrics |
|---|---|
| All | `win_rate`, `rebounds`, `assists`, `steals`, `blocks`, `turnovers`, `fouls`, `fg_pct`, `three_pct`, `ft_pct`, `efg_pct`, `ts_pct`, `ast_to` |
| Player, build | `points`, `scoring_share`, `matchup_plus_minus`, and the estimates `rebound_share` and `usage_proxy` |
| Squad, lineup | `points_scored`, `points_conceded`, `margin`, `opponent_fg_pct`, `opponent_three_pct`, `opponent_efg_pct`, `turnovers_forced`, `opponent_rebounds`, `rebound_margin` |
| Defender | `opponent_points`, `opponent_assists`, `opponent_rebounds`, `turnovers_forced`, `opponent_fg_pct`, `opponent_three_pct`, `opponent_efg_pct`, `steals`, `blocks`, `margin`, `matchup_plus_minus` |

- A ranked list has `items`, `total`, `limit`, `offset` and the `metric`. `rank` is `null` with fewer than 5 games, or than
  `min_games` if that is more, and those items come last. `min_games` also hides items with fewer games. `win_rate` is ranked by
  its adjusted value.
- A trend has `points` with `start`, `metric`, and for games also `game_id` and `rolling`, which covers up to ten games. A week
  without games is a point without a value.
- `teammates` has `"relation": "association"` and `items` with `with`, `without` and `difference`. A metric is missing from
  `difference` when either side has fewer than 5 games with it.
- A lineup has `members`, `guest_games` and `ended_early_games`. Its detail adds `member_summaries`, `company` (who else of the
  squad played; nobody is an empty list) and `games`. Fields that a group ignores are empty in `members`.
- Matchups have `coverage`: how many games were `confirmed`, `assumed` and `unavailable`, and how many confirmed ones have
  `several_opponents`, which no metric uses. `open_games` are the latest ten games in which a matchup still has to be recorded,
  out of `open_total`.

### Optimiser

```json
{
  "members": [{ "player_id": "…", "build_ids": ["…"], "positions": ["PG", "SG"] }],
  "preset": "defence", "opponent_positions": ["C", "C"], "limit": 5
}
```

This is a request to `recommend`, with exactly four members. Leaving out `build_ids` allows every active build, and leaving out
`positions` every position. `evaluate` takes one `build_id` and one `position` for each member, and no `limit`. Both accept
`weights` (0 to 100 by component) instead of `preset`; without either, the preset is `balanced`. Both accept `edition`.

The answer is a [report](#reports). `data` has `weights` (adding up to 1), `games` and `opponents` (`null`, or `positions` and
`unknown_games`), and for `evaluate` an `evaluation`:

```json
{
  "members": [{ "player_id": "…", "build_id": "…", "position": "PG" }],
  "evidence": "historical", "games": 8, "record": { "games": 8, "wins": 5 },
  "historical": {
    "overall": 61.4, "available_weight": 0.9, "missing": ["turnovers"],
    "components": [{
      "key": "margin", "value": 6.5, "games": 8, "average": 2.1, "adjusted": 4.06, "scale": 10, "inverted": false,
      "score": 59.8, "weight": 0.15
    }]
  },
  "projection": null,
  "pairs": [{ "members": [{}, {}], "games": 11 }],
  "strengths": [{ "component": "defence", "text": "…" }], "weaknesses": [], "explanation": ["…"]
}
```

`recommend` has `candidates`, `historical` and `projections` with the best evaluations of each kind, their totals
`historical_total` and `projection_total`, and `insufficient_total`. When both lists are empty, `reason` says why; that is a
normal answer.
