# Season Wrapped

Status: approved by the owner on 2026-12-23.

## Why

At the end of the season the squad should relive it: one story for the squad and one for each player, on a phone, together or alone.

## Decided by the owner

- Both stories: the squad's and each player's.
- The season ends on January 15, 2027 at 9:00 AM MT (16:00 UTC). Every game recorded so far belongs to it.

## Approaches

| Approach | Trade-off |
|---|---|
| **One new report, shown as full-screen cards (proposed)** | Formulas stay in `analytics`, one request, and it works in the published copy |
| Cards put together in the browser from existing reports | No new endpoint, but about eight requests, and statistics would be worked out in components, which the project forbids |
| Generated pictures or a video | Easy to share, but a new dependency, hard to read aloud and to keep correct |

## The stories

A card appears only when its numbers exist. Cards marked 5 need 5 games, as everywhere in the app.

| Squad | Player |
|---|---|
| Games, record, evenings | Games, record, total points, rebounds and assists |
| Biggest win and heaviest loss | Best game: the highest Game Score with its line |
| Points together, and each player's part | Signature build: the most played, with its record |
| Best evening, by wins minus losses, then margin | Season averages (5) |
| Biggest comeback: the largest deficit after a quarter in a game won | Records held: first places in the hall of fame |
| Signature lineup: the most played, with its record (5) | One to forget: the lowest Game Score with its line |
| Season awards (5) | Title (5) |
| Everybody's titles, then links to the players' stories | |

**Titles.** Bucket (points), Sniper (threes made), Floor General (assists), Glass Cleaner (rebounds), Pickpocket (steals), The Wall (blocks), Steady Hand
(fewest turnovers). All per game. Whoever is furthest above the squad's average, relative to it, gets that title first; then the next, one title for each
player. Somebody above average in nothing that is left is The Glue. Titles are for fun and say which number they rest on. None uses matchup plus/minus.

**No best teammate.** All four played in every game so far, so everybody has the same record with everybody.

## How

- `analytics.WrappedOf(games, lineups, end)` is pure. `GET S/analytics/wrapped` returns the squad's story and all players' stories. Games after the end are left
  out. Games without a date are left out and counted, because nobody knows their season.
- The end is a constant in `analytics`. Until then it is hidden, on the owner's wish of 2026-12-23: no button, its address only says when it opens, and publishing leaves it out.
- Existing formulas are used throughout; `formula_version` stays. A tie names everybody, as elsewhere.
- Pages `S/wrapped` and `S/wrapped/{player_id}`, opened by a button on the overview, not another item in the full navigation. Also in the published copy.
- One card fills the screen: a large number, a sentence and progress marks. Next and Back buttons, arrow keys and swiping. It never moves on by itself, and follows
  the system's setting for reduced motion. Only the existing colours and typeface.

## Tests

Each card with normal, missing, tied and too few games; the cut-off to the second; titles are distinct and never given below 5 games; squad isolation;
keyboard, phone and accessibility in the browser; the published copy.

## Not included

Sharing as a picture, posting Wrapped to Discord, sound, and choosing between seasons. A second season needs a start date as well.
