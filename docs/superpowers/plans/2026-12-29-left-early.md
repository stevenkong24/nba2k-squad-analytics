# Graded out and fouled out: plan

**Goal:** record, mark and count a teammate who graded out or fouled out. **Spec:** `../specs/2026-12-29-left-early-design.md`

**Shared names:** column and JSON field `left_early`, with `graded_out`, `fouled_out` or null.

- [x] **1. Storage and validation.** Migration `00015_left_early.sql` with two checks (values; only our registered players). `ClearPlayers` also
  clears it, or a correction breaks the check. `games.Participant.LeftEarly *string`. Findings `unknown_reason` and `not_our_player`.
  Tests: constraints, `TestValidate`, a correction that swaps two players and sets it, and its history.
- [x] **2. Analytics.** `Member.LeftEarly`, `LogEntry.LeftEarly`, `Lines.Exits` (per kind: `place`, `player_id`, `games` newest first; ties share a
  place), `Exits` counts on the player's detail. `FormulaVersion` 9. Tests: order, ties, none.
- [x] **3. Entering it.** A *Left early* choice in the quick add panel, the full review and corrections; cleared with the player.
- [x] **4. Showing it.** Box score, game logs, latest games, player's masthead, hall of shame, history.
- [x] **5. Docs and checks.** Domain model, schema, API, analytics, user guide. `make check`, `make test-integration`.

**Review focus:** a draft saved before this change; swapping sides or players; an old copy from the other computer without the field; a hall of
shame with no statistics but an exit.
