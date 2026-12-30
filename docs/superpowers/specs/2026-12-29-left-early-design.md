# Graded out and fouled out: design

Decided with the owner on 2026-12-29.

**Why:** a teammate who is disconnected after their grade falls to F, or who fouls out, leaves a short line in the box score. Nothing said so.

**What:** each row of one of our registered players can say *Graded out* or *Fouled out*. A person sets it, in the quick add panel, the full
review or a correction. It is shown beside the player on the game's page and in every game log, counted on the player's page, and listed in
the hall of shame.

| Rule | Decided by |
|---|---|
| Such a game counts in every average, rating and record as before | Owner |
| It is clearly marked, and in the hall of shame | Owner |
| The hall of shame lists who it happened to most often, for each kind, with links to the games. It is a count, because a single game has no worst value | Our call |
| Never set from the grade or the number of fouls: a final F does not prove a disconnect | Our call |
| Not for opponents, AI players or guests | Our call |
| Dates limit the counts like every number beside them | Our call |

**Approaches:** a nullable column on `game_participants` (picked: PostgreSQL enforces the values and who may have one); a key in the
statistics' `extra` JSON (no migration, but no constraint); a row in a separate events table (room for several events, which nobody needs).

**Not included:** when somebody left, leaving out or scaling short games, Discord and Season Wrapped.
