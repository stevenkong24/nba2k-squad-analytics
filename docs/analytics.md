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
| FGM, FGA, 3PM, 3PA, FTM, FTA | Per-game values (`fgm`, `fga`, `three_made`, `three_attempts`, `ftm`, `fta`) |
| 2PM, 2PA | Per-game `FGM − 3PM` and `FGA − 3PA` (`two_made`, `two_attempts`), from games where both are recorded |
| FG%, 3P%, 2P%, FT% | `made / attempted`; 2P% is `(FGM − 3PM) / (FGA − 3PA)` ; a game log shows them for each game (formula version 7) |
| eFG% | `(FGM + 0.5 × 3PM) / FGA` |
| TS% | `PTS / (2 × (FGA + 0.44 × FTA))` |
| AST/TO | `AST / TOV` |
| Win rate | `wins / games` |
| Rebound share | `REB / (our REB + opponent REB)` |
| Usage proxy | `(FGA + 0.44 × FTA + TOV)` divided by the same sum for our team |
| Scoring share | `PTS / team PTS` |
| Game Score | Per game: `PTS + 0.4 × FGM − 0.7 × FGA − 0.4 × (FTA − FTM) + 0.4 × REB + 0.7 × AST + STL + 0.7 × BLK − TOV − 0.4 × PF` |

Rebound share and the usage proxy are labelled **estimate**. They need complete team rows and are `null` otherwise.
Game Score is John Hollinger's formula, except that every rebound weighs 0.4, between his weights for offensive and defensive ones,
because the game shows only their sum. A game counts only when all of these values are recorded.
The 0.44 factor comes from real basketball and has not been checked against NBA 2K.

## Consistency

For a player's points and Game Score: the lowest and highest game, the median, and the middle half of the games, between the 25th and
75th percentile. A percentile between two games is interpolated. Quartiles need 5 games, and so do these counts:

- A **big game** is 5 or more above the player's own median, and a **poor game** 5 or more below it.

The distance is a judgement, and the same for everyone, so a steady player has few of both. Steady is not the same as good. Players are not
ranked by it, and a game whose value is missing is left out.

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

## Recent change

The team formulas on the last 5 games minus the same formulas on all games before them (formula version 8). It needs 5 games with that metric on both
sides, so it starts at 10 games. Until then, and for a metric that too many games lack, there is no change instead of zero.

## Wins and losses

The team formulas on the games won and, apart, on the games lost, so a ratio is a sum over a sum within its side. A difference is wins minus
losses, and needs 5 games with that metric on both sides. Win rate, margin, points scored and points conceded follow from the result,
so they have no difference. This is an association: a team that is ahead also plays differently.

## Goals

A goal is a team metric, *at most* or *at least*, and a number for one game. The number itself counts as met. The metric is computed for each game
alone, and the goal is met in `games met / games with a value`. A game without that value, or with a percentage without attempts, counts
neither way and is counted apart. The record is split into games in which the goal was met and missed, each with its own sample size.
Win rate and scoring margin cannot be goals, because they are the result itself. Changing a goal checks all games again. This is an
association: reaching a goal and winning can both follow from playing a weaker opponent. Games that ended early count, and are named.

### Automatic goals

Worked out from wins and losses on each read and never stored. One statistic stands for each part of the game: eFG%, assists, turnovers,
rebound margin, steals, blocks, fouls and the opponent's eFG%. For each:

1. It needs 5 wins and 5 losses with a value. Games that ended early are left out here, because their counts are smaller.
2. The target is the median of the wins, rounded to the easier whole number or percent, so at least half of the wins reach it. *At least* or *at most*
   follows from which direction is better, so doing less of something good is never a goal.
3. The gap is the share of wins that reach the target minus the share of losses that do. A gap below 25 percentage points is not used.

The three largest gaps are shown. A goal that a person set replaces the automatic one for its statistic. A range of dates uses its own games. The limits are
judgements. The target is chosen from the same games that it is then checked against, so its record looks better than new games will, and it can move after each game.

## Scoring balance

A game's balance is the top scorer's share of the points of our four registered players. From 40% it is **top-heavy**, and below that
**balanced**. An even share of four is 25%, so 40% is a judgement: clearly more than one's part. Games in which fewer than four registered players took part, one's
points are missing, or nobody scored are left out and counted. This is an association: a player may also score more because the others are cold.

## Close games

A close game ended within 5 points, about two possessions; the limit is a judgement. The team and player formulas are applied to close games and,
apart, to all others. A difference is close minus other and needs 5 games on both sides; the scoring margin has none, because it makes the split.
Games that ended early are on neither side, because their score was not final. This is an association.

## Quarters

Points, points conceded and margin are per-game values for quarters 1 to 4, from games that recorded the quarter for both teams.
Overtime is counted apart and never added to the fourth quarter. A checkpoint adds up the first two or three quarters, and splits the games into
those we led, tied and trailed there. A **comeback** was won after trailing and a **lost lead** was lost after leading. Only scores at the
end of a quarter are known, so neither the largest lead nor a lead that changed within a quarter is.

These games are left out completely, and counted:

- Games that ended early, because their last quarter is not a whole one.
- Games in which one team's quarters are all recorded but do not add up to its score. One was misread, and nobody knows which.
- Games without any quarter recorded for both teams.

A game with some quarters missing counts wherever the quarters it needs are there. Quarter scores include the AI teammate's points,
because the screen shows no points by player and quarter.

## Game story

Fixed sentences that only repeat recorded numbers: the score at half-time, the quarter with the largest margin, a deficit or lead after three
quarters that did not last, overtime, and the best line by Game Score. A sentence is left out when one of its numbers is missing, and
the most one-sided quarter also when two share the margin. Quarters that do not add up to the score are not used. A game that ended
early only says so. Nothing explains why a game went as it did.

## Sessions

A session is a run of games in which no game was played more than 4 hours after the one before, by the time in the screenshot's name. So playing past
midnight stays one session. The gap is a judgement: longer than a break, shorter than a night. Games without a time belong to no session
and are counted. Sessions are worked out from the games on each read. Any of its games identifies a session, and its `id` is that of the first.

A recap uses the same formulas, on few games. It describes what happened and ranks nobody. A player's total is `null` when one of the games lacks that
value. The best and worst lines are the highest and lowest Game Score, shared when equal. Records are the places its games
hold now among all games, not on that evening. A lineup is everybody of the squad who played a game together.

### Awards

| Award | Highest |
|---|---|
| Player | Mean Game Score |
| Top scorer | Points per game |
| Best matchup | Mean matchup plus/minus. It says in how many games the matchup was assumed, and is not an individual defensive measure |
| Most improved | Mean Game Score minus the mean of all of the player's earlier dated games, of which it takes 5. Only when it rose |

A session gives them for what happened, however few the games. A calendar month, in the reader's time zone, needs 5 games with the value in that
month. Equal values share an award, and nobody gets one without a value.

### Game of the session

Games are split by their place in the session: first, second, third, and fourth or later. The team and player formulas are applied to each group.
This is an association. Later games also differ in lineups and opponents, and evenings that go badly may end sooner, so a drop does not show
that anybody was tired. Games without a time are left out and counted.

## Season Wrapped

The season ends at the constant `SeasonEnd`, January 15, 2027 at 16:00 UTC. A game counts when it was played before that, by the time in the screenshot's name. Games without
a time are left out and counted. Another season needs a new constant and also a start. Everything uses the formulas above on those games.

- **Biggest win and heaviest loss** are the largest final margins, and a **comeback** is a game won with the largest deficit at the end of the first, second or third quarter. Games that
  ended early are left out, and for comebacks games whose quarters do not add up to the score.
- **Best evening:** the session with the largest wins minus losses, then the largest total margin. Only one with more wins than losses.
- **Signature:** the lineup of everybody who played (from 5 games), and the build, with the most games.
- **Averages, awards and titles** need 5 games with the value. Records are first places among the season's games, and never a value of 0.
- **Titles** are for fun. For points, threes, assists, rebounds, steals, blocks and (fewer) turnovers per game, a player's edge is the distance to the average of all our
  players' lines, divided by that average. The largest edge gets its title first; nobody gets two and no title is given twice. A player who is above average in nothing that is left is *the glue*;
  if there are two such players, only one gets it. Rare statistics such as blocks give large edges easily.

## Records and milestones

Records are single games, not averages, so they have no sample size and no reliability tier. A game whose value is not recorded
is left out of that record. Equal values share a place and the next place skips as many (1st, 1st, 3rd), and every game
placed 3rd or better is listed, the newer first among equals.

| Hall | Statistics |
|---|---|
| Fame, highest | Points, rebounds, assists, steals, blocks, 3PM, FGM, Game Score, matchup plus/minus, FG% |
| Shame | Lowest Game Score, matchup plus/minus and FG%; most turnovers, fouls and missed shots (`FGA − FGM`) |

The hall of shame also counts, for each player, the games in which they **graded out** or **fouled out**, most first; equal counts share a
place. It is a count over the chosen games and not a rate. Such games count in every other statistic, although the player's line is shorter.

FG% records need at least 10 attempts in the game, so one shot made is not a record.
A **double-double** is 10 or more in two of points, rebounds, assists, steals and blocks, and a **triple-double** in three. They,
and 30 and 40 point games, are milestones. A higher one counts as the lower too, and a value not recorded never counts.

A **running total** adds up one statistic over all of a player's counted games. The next milestone is the first multiple above it: of 250 points,
100 rebounds or assists, and 50 steals, blocks or threes. A total that is exactly on a milestone has reached it. Games that lack the value are counted
beside the total, which is then the least it can be; without any recorded value there is no total. Correcting or voiding a game changes the total.

## Sample size and reliability

| Games | Tier | Treatment |
|---|---|---|
| 0–4 | Insufficient | Shown with counts; excluded from rankings and recommendations |
| 5–14 | Low | Ranked, flagged |
| 15–29 | Moderate | Ranked |
| 30+ | High | Ranked |

Rankings sort by **adjusted win rate**: `(wins + 10 × squad win rate) / (games + 10)`. This pulls small samples towards
the squad's average, so a 2–0 lineup cannot outrank a 30–15 one. The API also returns a 95% Wilson interval.
The interface shows the raw win rate and record, and says that short records count for less. A metric's
tier comes from its own sample size. Tier limits and the weight of 10 are starting choices, kept in
`analytics/reliability.go`.

## Trends

Games are in the order they were played, from the time in the screenshot's name, or the order they were added where it
has none. Weeks use the same moment. A rolling value is the metric over up to ten games, so it is also a sum over a sum.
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

A matchup reports the opponent's points, shooting (FG%, 3P%, eFG% and TS%), assists, turnovers and rebounds, our defender's steals and blocks, and
the team margin. Box scores are for the whole game, so a matchup means "mainly guarded", not "every possession".

**Matchup plus/minus** is our player's points minus the points of the opponent they guarded. The game shows no plus/minus,
so this is the only one. It is `null` when the matchup is unavailable, when either score is missing, or when a defender has
several opponents. It appears with this note: *Points scored minus points by the player guarded. Help defence and switches
are not visible, so it does not isolate one defender.*

## Build rating

Each build that belongs to the squad's players gets a score from 0 to 100 from all its games, at whatever positions it played.
Components are scored as in the [optimiser](#lineup-optimiser): shrunk towards the average, `50` at the average, and weighted.

| Component | Measured as | Average | Scale | Weight |
|---|---|---|---|---|
| `game_score` | Game Score | Of all our players | 10 | 60 |
| `defence` | Points of the opponent it guarded, inverted | What our players allow at the same position played | 10 | 10 |
| `defence_ts` | True shooting of the opponent it guarded, inverted | What our players allow at the same position played, weighted by the opponent's shooting possessions | 0.1 | 10 |
| `win_rate` | Win rate | Of the squad | 0.25 | 10 |
| `margin` | Scoring margin | Of the squad | 10 | 10 |

Points alone cannot tell 20 points on 10 of 10 shots from 20 on 10 of 25, so half of the defence weight goes to how efficiently the
opponent scored. A scale of 0.1 means ten points of true shooting move a score from 50 to 0 or 100.
The weights and scales are judgements, not fitted to results. The result and margin weigh little, because the whole team shares them.
Missing components share their weight among the rest; without a Game Score there is no rating, because less than half would be left.

A build needs 5 games with a Game Score for a rank. `position_rank` is among ranked builds with the same build position. Builds
without a rank follow by number of games, not by score.

Read it with care: it rates a build together with whoever played it. The defence part includes assumed matchups, which are counted
beside it, and cannot show help defence. When one build is the only one at a position, it is its own average there and scores 50.

## Lineup optimiser

A candidate is four members, each with a build and a position, all positions different.

1. Each component becomes a 0–100 score: `50 + 50 × clamp((value − squad average) / scale, −1, 1)`. Scales are fixed,
   documented constants. Turnovers and points conceded are inverted.
2. Each value is first shrunk towards the squad average by the same rule as win rate. Build compatibility is already made of
   adjusted rates, so it is not shrunk twice.
3. The overall score is the weighted mean of available components. Missing components are listed and their weights shared
   among the rest; below half of the total weight, there is no overall score. A component with fewer than 5 games is missing.

| Output | When |
|---|---|
| `historical` | The exact lineup has at least 5 games |
| `projection` | It does not, but every pair, with the same builds and positions, has at least 5 games. Each component is the mean of its six pairs, in a separate field |
| `insufficient_evidence` | Otherwise. No score, shown as unknown |

A scale is the distance from the squad average that moves a score from 50 to 0 or 100. They are judgements about what a large
difference between lineups of one squad is, not results. Raise `formula_version` when one changes.

| Component | Measured as | Scale | Reason | Balanced | Offence | Defence |
|---|---|---|---|---|---|---|
| `win_rate` | Win rate | 0.25 | From half of the games to three in four | 20 | 10 | 10 |
| `margin` | Scoring margin | 10 | Ten points is a clear win | 15 | 10 | 10 |
| `offence` | Points scored | 10 | As for the margin | 10 | 30 | 5 |
| `defence` | Points conceded, inverted | 10 | As for the margin | 10 | 5 | 40 |
| `efficiency` | True shooting of the members together | 0.08 | About the gap between an average and a very good shooter | 10 | 20 | 5 |
| `turnovers` | Turnovers, inverted | 4 | One more or fewer for each member | 10 | 10 | 5 |
| `rebounding` | Rebound margin | 8 | Two for each member | 10 | 5 | 20 |
| `assists` | Assists | 6 | One and a half for each member | 5 | 10 | 0 |
| `compatibility` | Mean adjusted win rate of the six build pairs, at any position | 0.25 | As for the win rate | 10 | 0 | 5 |

Own weights go from 0 to 100 for each component and are divided by their sum. The squad average is taken over the same games
as the lineup. With a filter on opponent positions these are only the games whose opponents included those positions; games with
an unknown opponent position are left out and counted. Opponents' builds are never known.

Candidates combine each member's allowed active builds and positions, with four different positions. More than 50,000 of them is
an error. Historical results and projections are ranked in separate lists, by overall score, then games, then a fixed order.
A candidate without an overall score counts as insufficient. Ranking uses no other rule, so a projection may score higher than a
result and is still shown second.

A score from 60 is a strength and one up to 40 a weakness; at most three of each are named, the furthest from 50 first. Texts come
from fixed templates and only repeat numbers of the response.

## Recalculation

`squads.data_revision` rises in the same transaction as any change to verified data. A snapshot is valid only if its
`data_revision` and `formula_version` are both current; otherwise the read recomputes it from source rows and stores it.
Rows and revision are read in one repeatable-read transaction, and an older result never replaces a newer snapshot.
A changed build position raises the revision too. Corrections therefore need no list of affected statistics, and a stale number cannot be served. Filtered requests, trends and
comparisons always compute from source. Names are read for each response. Lineup membership is rewritten inside the transaction that changes the game.

A verification command recomputes everything from source and compares it with stored snapshots.
