# Domain model

## Vocabulary

| Term | Meaning |
|---|---|
| Edition | A game release, e.g. `nba2k27`. Builds, attributes and games belong to one edition. |
| Player | A real person we track. Has gamertags and builds; may belong to several squads. |
| Gamertag | An account name in the game. The only evidence that identifies a player. |
| Build | A character owned by one player. Has a *build position*. |
| Position played | Where a participant played in one game. Independent of build position. |
| Participant | One of up to ten slots in a game, on side `ours` or `opponent`. |
| Registered participant | A participant linked to a player. On our side this requires a build and a position played. |
| Ingestion | One attempt to import one build or one game from one or more screenshots. |
| Extraction | One run of a vision provider for an ingestion. Immutable once finished. |
| Draft | The human-edited working copy of an extraction. Not verified data. |
| Session | A run of games with at most 4 hours between one and the next. Derived when read, never stored; an undated game belongs to none. |
| Graded out | Left before the end because the teammate grade fell to F and the game disconnected the player. |
| Fouled out | Left before the end because of too many fouls. |
| Lineup | A set of 2, 3 or 4 registered teammates, each with build and position played. |

Rec is five against five and the squad is four people. The fifth teammate is normally computer-controlled and appears as
`AI Player` in the gamertag column. `AI Player` is a label, not a gamertag: it is never matched or registered.

| Fifth teammate | Box-score row | Squad totals | Lineup identity |
|---|---|---|---|
| AI player | Kept as recorded | Subtracted | Not included |
| Unregistered person | Kept as recorded | Counted | Not included |

## Relationships

```mermaid
erDiagram
    SQUAD ||--o{ MEMBERSHIP : has
    PLAYER ||--o{ MEMBERSHIP : joins
    PLAYER ||--|{ GAMERTAG : uses
    PLAYER ||--o{ BUILD : owns
    BUILD ||--o{ BUILD_ATTRIBUTE : has
    SQUAD ||--o{ INGESTION : imports
    INGESTION ||--|{ UPLOAD : reads
    INGESTION ||--o{ EXTRACTION : attempts
    INGESTION ||--o| GAME : confirms
    INGESTION ||--o| BUILD : confirms
    GAME ||--|{ PARTICIPANT : has
    PARTICIPANT }o--o| PLAYER : is
    PARTICIPANT }o--o| BUILD : used
    PARTICIPANT ||--o| PLAYER_GAME_STATS : records
    PARTICIPANT ||--o{ DEFENSIVE_ASSIGNMENT : defends
    LINEUP }o--|{ GAME : appeared_in
```

## Rules and where they are enforced

| # | Rule | Enforced by |
|---|---|---|
| 1 | A gamertag is unique, ignoring case | Unique index |
| 2 | Only an exact gamertag match identifies a player; near matches are suggestions | Matching service |
| 3 | A participant's build must belong to that participant's player | Composite foreign key |
| 4 | Build position never decides position played, and neither proves which build was used | Separate columns; suggestion service |
| 5 | Nothing becomes a game or build without an explicit confirm request | Only `confirm` writes those rows |
| 6 | Extractions and uploads are never altered | Trigger; content-addressed files |
| 7 | Missing statistics are `NULL`, shown as "not recorded", never zero | Nullable columns; analytics types |
| 8 | One ingestion creates at most one game | Unique foreign key |
| 9 | A wrong game is corrected or voided, never deleted | No delete endpoint; audit log |
| 10 | Every correction is audited with before, after and reason | Same transaction as the change |
| 11 | Any change to verified data invalidates derived analytics | Trigger on `squads.data_revision` |
| 12 | Assumed matchups are never stored or shown as confirmed | Check constraint; derived at read time |
| 13 | Comparative statistics always carry a sample size; the interface shows it once, and again where a value has fewer games | API response types; `MetricValue` |
| 14 | Graded out and fouled out are set by a person, only for our registered players, and never concluded from a grade or fouls. The game counts like any other | Check constraints; validation |

## Lineup identity

A lineup's signature is each member's `player_id:build_id:position_played`, sorted by player ID and joined with `|`.
Order of entry therefore never matters, while every member keeps their build and role.
Changing any player, build or position makes a different lineup.

Each game yields every subset of size 2, 3 and 4 of its registered teammates on our side. With four registered
players that is one four-player lineup, four trios and six pairs.

## Gamertag changes

Renaming adds a new current gamertag and keeps the old one, so old screenshots still match. The text seen on screen is
stored on the participant, so history does not change when a player renames.

A player can go back to a former gamertag. Nobody else can take a gamertag that a player has or had.
