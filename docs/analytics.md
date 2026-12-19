# Analytics

Every number is computed in the Go `analytics` package from verified, non-voided games. `formula_version` is a constant
that changes whenever a result could change.

## Missing data

- A value with no usable input is `null` with a reason, never zero: `no_games` or `not_recorded`.
- Every metric returns its own sample size, because a statistic may be missing from some games.
- A ratio uses only games where all of its inputs are present.
- A zero denominator gives `null` (`no_attempts`).
- Season ratios are sums divided by sums, not averages of per-game ratios.

## Individual formulas

| Metric | Formula |
|---|---|
| Per-game value | `sum(stat) / games where stat is present` |
| FG%, 3P%, FT% | `made / attempted` |
| eFG% | `(FGM + 0.5 × 3PM) / FGA` |
| TS% | `PTS / (2 × (FGA + 0.44 × FTA))` |
| AST/TO | `AST / TOV` |
| Win rate | `wins / games` |
| Rebound share | `REB / (our REB + opponent REB)` |
| Usage proxy | `(FGA + 0.44 × FTA + TOV)` divided by the same sum for our team |
| Scoring share | `PTS / team PTS` |

Rebound share and the usage proxy are labelled **estimate**. They need complete team rows and are `null` otherwise.
The 0.44 factor comes from real basketball and has not been checked against NBA 2K.

## Team and lineup formulas

| Metric | Formula |
|---|---|
| Points scored, points conceded | Per-game values |
| Scoring margin | `mean(points scored − points conceded)` |
| Opponent FG%, 3P%, eFG% | The individual formulas on the opponent's totals |
| Turnovers forced, opponent rebounds | Per-game values of the opponent |
| Rebound margin | `mean(our REB − opponent REB)`, without AI teammates' rebounds |

Offence and defence are compared per game. Every game is 20 minutes and nobody is substituted, so games and players are
already comparable. Ratings per possession need offensive rebounds, which the game does not show, so they do not exist
here. Games that ended early are shorter; they are marked `ended_early`.

Team totals come from the verified totals row, or from adding all five participants when every value is present.

**Squad totals** are our team totals minus every AI teammate's values. Wherever a formula says "our" or "team", for
example shares, shooting, rebounds, assists and turnovers, it means squad totals. If an AI teammate's
value is missing, that squad total is `null` for that game, because it cannot be subtracted.

The final score is never adjusted. Result, win rate, scoring margin and points conceded use it as shown on screen.

An unregistered person in the fifth slot is not subtracted, so those results include someone the lineup does not name.
The interface says so.

## Sample size and reliability

| Games | Tier | Treatment |
|---|---|---|
| 0–4 | Insufficient | Shown with counts; excluded from rankings and recommendations |
| 5–14 | Low | Ranked, flagged |
| 15–29 | Moderate | Ranked |
| 30+ | High | Ranked |

Rankings sort by **adjusted win rate**: `(wins + 10 × squad win rate) / (games + 10)`. This pulls small samples towards
the squad's average, so a 2–0 lineup cannot outrank a 30–15 one. The raw win rate, the record and a 95% Wilson interval
are always shown beside it. A metric's
tier comes from its own sample size. Tier limits and the weight of 10 are starting choices, kept in
`analytics/reliability.go`.

## Trends

Games are in the order they were added. A rolling value is the metric over up to ten games, so it is also a sum over a sum.
Weeks start on Monday in the requested time zone.

## Lineups and combinations

Pairs, trios and four-player lineups use the same aggregation over `lineup_games`. Build combinations ignore position,
position combinations ignore player and build; both group the same rows differently. "With and without" compares a
player's games with a given teammate against their other games and is labelled as association, not cause.

## Defence

| Classification | Source |
|---|---|
| Confirmed | A person recorded it |
| Assumed | No record; exactly one opponent played the defender's position. Derived when read |
| Unavailable | Marked unknown, or positions are missing or ambiguous |

We usually guard our own position, so assumed matchups count by default. A person corrects the exceptions when entering a
game, and those become confirmed. Every result says how many of its games were confirmed and how many assumed, and can be
limited to confirmed ones. A confirmed matchup with several opponents is counted but not used, because their totals cannot be
divided. Results by position can cross positions only where a person confirmed the matchup.

A matchup reports the opponent's points, shooting, assists, turnovers and rebounds, our defender's steals and blocks, and
the team margin. Box scores are for the whole game, so a matchup means "mainly guarded", not "every possession".

**Matchup plus/minus** is our player's points minus the points of the opponent they guarded. The game shows no plus/minus,
so this is the only one. It is `null` when the matchup is unavailable, when either score is missing, or when a defender has
several opponents. It appears with this note: *Points scored minus points by the player guarded. Help defence and switches
are not visible, so it does not isolate one defender.*

## Lineup optimiser

A candidate is four members, each with a build and a position, all positions different.

1. Each component becomes a 0–100 score: `50 + 50 × clamp((value − squad average) / scale, −1, 1)`. Scales are fixed,
   documented constants. Turnovers and points conceded are inverted.
2. Each value is first shrunk towards the squad average by the same rule as win rate.
3. The overall score is the weighted mean of available components. Missing components are listed and their weights shared
   among the rest; below half of the total weight, there is no overall score.

| Output | When |
|---|---|
| `historical` | The exact lineup has at least 5 games |
| `projection` | It does not, but every pair has at least 5 games. Uses pair results, in a separate field |
| `insufficient_evidence` | Otherwise. No score, shown as unknown |

Components: win rate, scoring margin, offence, defence, individual efficiency, turnovers, rebounding, assists and build
compatibility (the adjusted win rate of its build pairs). Opponent composition is a filter on the historical games, with
the reduced sample size shown. Presets are balanced, offence and defence. Explanations are generated from component scores.

## Recalculation

`squads.data_revision` rises in the same transaction as any change to verified data. A snapshot is valid only if its
`data_revision` and `formula_version` are both current; otherwise the read recomputes it from source rows and stores it.
Rows and revision are read in one repeatable-read transaction, and an older result never replaces a newer snapshot.
A changed build position raises the revision too. Corrections therefore need no list of affected statistics, and a stale number cannot be served. Filtered requests, trends and
comparisons always compute from source. Names are read for each response. Lineup membership is rewritten inside the transaction that changes the game.

A verification command recomputes everything from source and compares it with stored snapshots.
