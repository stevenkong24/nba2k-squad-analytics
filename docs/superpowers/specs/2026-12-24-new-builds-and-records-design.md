# New Builds and Records

Status: the owner asked on 2026-12-24 to build it without a separate approval. Issue #159. Part 3 of the redesign, after the new Overview (#152).

## Why

Looked at on 2026-12-24 with 11 games and 11 builds:

- **Builds** opens in order of win rate, which puts other builds first than the rating does. The question before a game is which build each player should
  pick, and each player's builds are scattered over the list.
- Six of the 11 builds have too few games for a rating. No page says how many are missing.
- The rating table is wider than a 1280 pixel screen.
- **Records** is 2,700 pixels long on a computer and 5,400 on a phone, mostly because every tie has its own line.
- "6 short of 250" is small print on another tab.

## Builds

A new first tab, **By player**. Rating, Performance, Shooting and All builds stay.

```
Steve                                                 Alex
Build               Rating   Won–lost  Game Score  Last 10
The Specialist SF   49.8     2–3       17.5        ~~~~
Pull-Up Predator SG Needs 1  3–1       18.7        ~~~~
                    more game
```

- Two players beside each other on a computer, one below the other on a phone. The rating stands next to the name, so a phone shows it without scrolling.
- The order is the API's: rated builds first, best first, then the others by number of games. Builds without a game come last.
- A build without a rank shows what is missing **instead of** its rating. Beside ranked ones, a high number from two games would read as a recommendation.
- No build is called the best. Ratings of 49.5 and 49.3 are the same thing.
- All lines share one scale.
- The rating table names its number of games once, shortens one heading, and leaves out "At its position" while no position has two ranked builds.

## Records

The first tab becomes the **Record book**. Milestones, Awards and Every game line stay.

```
Next milestones
Steve             Harry             Alex             Car
6 short of 250    10 short of 100   23 short of 100  63 short of 250
Points            Rebounds          Assists          Points

Hall of fame                        Hall of shame
Points   Car  12/23/26              Game Score  Harry  12/23/26
38       2-Way Mid-Paint Maestro    0.8         Showtime Glass Guardian
         Then 36 by Steve, 31 by Steve
Show the top three                  Show the top three
```

- One milestone for each player: the one with the smallest part still missing. Milestones count every game, so they are hidden while dates limit the page.
- A record names its holder, build and game. Two who share it are both named; above that it says how many more. The table with every tie is under
  **Show the top three**.

## Must not happen

- A rating is shown beside ranked builds for a build with fewer than 5 full box scores.
- A record or tie that is on the page today can't be found any more.
- One part that fails to load takes the others with it.

## Not included

The page of a single build, the months of the awards, and any new statistic. No endpoint, formula, table or dependency changes.
