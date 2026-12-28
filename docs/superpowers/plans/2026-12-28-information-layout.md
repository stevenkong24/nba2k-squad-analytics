# Information Layout Implementation Plan

**Goal:** Issue #169. Rearrange what each page shows, without changing a number, rule or address. Branch `169-information-layout`, on top of `168-midnight-redesign` (PR #170).

- [x] **1. Player and build:** `mainMetrics` = points, rebounds, assists, game_score, efg_pct, shown large. `grouped(keys)` returns `{ title, keys }[]` for the rest:
      Shooting; Passing and ball control (ast_to, turnovers); Rebounds and defence (rebound_share, steals, blocks, fouls); Role and matchup (usage_proxy, scoring_share,
      matchup_plus_minus). Plus/minus never stands under defence. Each name still opens its trend. `MetricList` stays for lineups and Results.
- [x] **2. Game:** one row per defender in "Who guarded whom": name and status on the left, six equal choices on the right (two columns on a phone). Keep the `group` role, its name,
      the checkboxes, their labels and several answers per defender. Put `Success` in one block with the masthead, so its empty line leaves no gap.
- [x] **3. Overview:** Goals under the lineup, which then no longer needs to be sticky. Put the sentence level with the bottom of the last ten games.
- [x] **4. Records:** one line per record. Other tied games open with a click, and everybody who shares the record is named. Update the "names two" test.
- [x] **5. Docs and checks:** `design-system.md`, `user-guide.md`, unit tests with `--maxWorkers=2`, browser tests, screenshots at 360, 1024 and 1280 pixels.
