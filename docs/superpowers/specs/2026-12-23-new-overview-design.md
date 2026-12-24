# New Overview

Status: approved by the owner on 2026-12-24. Issue #152. Part 2 of the redesign, after quick Add game (#150).

## Why

The owner looks at the Overview first, and wants it to read like a proper analytics dashboard: how are we doing, is it getting better or worse, who and
what is behind it.

## What the page does today

Looked at on 2026-12-23 with the ten games added so far:

- It is about 2,800 pixels long on a computer and 3,600 on a phone.
- 21 team averages have the same size, so none stands out, and none says whether it is rising or falling.
- **Leading players** ranks by win rate. The four always play together, so every row has the same record. It can't tell them apart.
- **Leading builds** ranks by win rate too, while the Builds page ranks by rating.
- No lineup has 5 games. The most used one has 3.
- The automatic goals already name what the wins have in common (assists, rebound margin, shooting), but they are only on *Results*.

## The new page

```
 5–5                                 Last 10 games
 +2.2 points a game. Lost the last.  [bars, as today]
 ─────────────────────────────────────────────────────────────
 Scoring      Shooting eFG%   Points allowed   Rebound margin
 64.4         58.5%           62.2             +0.2
 change in the last 5, better or worse, and a small line of the last ten games
 ─────────────────────────────────────────────────────────────
 Players by Game Score               Lineup [choose        v]
 name   ~~~~ line ~~~~    20.1       [court]
 Best builds                         2–1 in 3 games, too few to rank
 build  owner    5–2      71
 Goals
 At least 20 assists   ▢▣▣▣▢▢▣▢▣▢
 5–0 when you do, 0–5 when you don't
```

On a phone the order is: record, last ten games, four numbers in two rows, players, builds, goals, lineup.

| Part | What it shows | Leads to |
|---|---|---|
| Record | Won–lost, average margin, current streak. Under it, as today: screenshots waiting, games whose rows don't add up, guests, games ended early, and Season Wrapped once the season ends | Games |
| Last 10 games | As today, with its list | Each game |
| Four numbers | Points scored, effective field goals, points allowed, rebound margin. Each with the change in the last 5 games and a line | That statistic's trend |
| Players | All four, by average Game Score, each with a line of the last ten games | The player |
| Best builds | Top three by rating, with won–lost, and how many builds have too few games | The build, all builds |
| Goals | Up to three, own goals first: the target, won–lost when met and missed, last ten games | All goals |
| Lineup | The court with the most used lineup. A dropdown replaces the list of four | The lineup, all lineups |

## Approaches

| Approach | Trade-off |
|---|---|
| **One screen of answers, details one click away (proposed)** | About half as long. The full list of team averages moves to another page |
| Keep everything, only restyle and reorder | Nothing moves, but it stays long and the important numbers still compete with 21 others |
| Tiles that each person can arrange | Flexible, but four people need one good page, and it is far more to build and keep working |

## Proposed, for the owner to correct

- **All 21 team averages and the large trend chart move to a new *Averages* tab on Results.** Nothing is dropped, and there they can be limited to dates,
  which the Overview can't do.
- **Players are ordered by Game Score, not win rate.**
- **Builds use the same rating as the Builds page**, so the two pages never disagree about the best build.
- **Goals replace "What your wins have in common"** from the mockup, because the automatic goals come from the same comparison and would repeat it.
- **Small lines start at zero, and the players share one scale.** The first mockup stretched each line to its full height, which made small changes look
  large, and an average of 10 look like one of 20.

## How

- "Change in the last 5" is the last five games minus all games before them. It is calculated in `analytics` and added to the overview report, using the
  existing `difference`, which gives nothing unless both sides have 5 games with the value. Until then the page says how many games are missing. The
  formula version goes up, because the stored report changes.
- The lines use the existing trend reports, players and builds the existing players and ratings reports, and goals the existing goals report. No new
  endpoint, table or dependency. The published copy already holds all of these.
- One new component, a small line without axes. It is hidden from screen readers, because the value and the change stand beside it, and the full chart with
  its table is one click away. A missing value breaks the line.
- Better and worse are written in words, with the colour only as support. For points allowed, fewer is better.
- `docs/design-system.md` changes: the large `display` size is also for the record, small lines are allowed, and the Overview's order is described.

## Must not happen

- A missing value becomes 0, or a line joins across it.
- A build or player with fewer than 5 games is called best, or a change is shown on fewer than 5 games on either side.
- A goal is worded as the cause of a win.
- One part that fails to load takes the others with it.
- A statistic that is on the Overview today can't be found any more.

## Tests

- Go: the recent change with normal, missing and too few games.
- Unit: empty squad, 1 to 4 games, 5 to 9 games, a full page, a failed part, fewer points allowed counted as better, a gap in a line, the lineup dropdown.
- Browser: `look` at every width with and without games, by keyboard, and the published copy.

Docs: user guide, design system, analytics, API contracts, and a decision entry.

## Not included

Records on the Overview, a date filter there, and the new Builds and Records pages, which are part 3.
