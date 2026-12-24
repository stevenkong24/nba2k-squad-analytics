# Screenshot ingestion

Upload → Extract → Match → Suggest builds → Review → Correct → Confirm → Persist → Recalculate.

Builds and games share this pipeline. They differ in payload schema, validation and what `confirm` writes.

## States

```mermaid
stateDiagram-v2
    [*] --> extracting: upload
    extracting --> needs_review: succeeded
    extracting --> extraction_failed: attempts exhausted
    extraction_failed --> extracting: retry
    extraction_failed --> needs_review: continue by hand
    needs_review --> extracting: re-extract
    needs_review --> confirmed: confirm
    needs_review --> discarded: discard
    extraction_failed --> discarded: discard
    confirmed --> [*]
    discarded --> [*]
```

## What is kept

| Data | Where | Mutable |
|---|---|---|
| Original image | `data/uploads/<sha256>` | No |
| Provider's raw response | `extractions.raw_response` | No |
| Normalised extraction | `extractions.payload` | No |
| Human-edited copy | `ingestions.draft` | Until confirmed |
| Verified record | `games` or `builds` tables | Through audited corrections |

An image is PNG, JPEG or WebP, at most 10 MB and 4096 pixels on each side, and is decoded before it is accepted. Larger is
`too_large`; anything else, including a damaged file, is `unsupported_image`. The file is written under a temporary name,
renamed to its hash, and only then recorded, so a record always has its file. The sender's file name is kept for display
only. `UPLOAD_DIR` moves the directory.

Comparing `payload` with `draft` shows exactly which values a person changed.

## What the screens show

Taken from six build and three box-score screenshots supplied by the owner on 2026-12-19, all 1920 × 1080 from an Xbox.

**Attribute Upgrades (builds).** 21 attributes in six colour groups, left to right, exactly as seeded in
`attribute_definitions`. The label runs up the left of each bar.

- The number below the bar is the value. Read it whatever its colour: white or grey normally, black on white for the
  highlighted bar, yellow when the attribute has been cap broken.
- The number at the top is the limit before cap breakers, not the value. A cap-broken value is above it.
- Overall is at the top middle. Height, weight, wingspan, position and the game's own build name are at the top right. That
  name is only a suggested nickname, because two builds can share it.
- The account name at the top right is the player's gamertag.

The colour groups have no names on screen. Finishing, shooting, playmaking, defense, rebounding and physicals are our names.
The limits 25 and 99 are the lowest value and the highest overall seen; no screen states them.

**2K Card (anybody's build).** The first page of a player's card, for builds that are not your own. The same 21 bars in the same
order, smaller and in slightly different colours, with the same meaning of white, yellow and the number at the top.

- Overall is in the ring. The gamertag is beside it, with position in words, height and weight below.
- The build name is at the top right, on one or two lines.
- **Not shown:** wingspan. It stays null, and a note says why.

**Game Stats (box scores).** Two teams labelled `My Team` and `Opponent`, in either order, with five rows and a total each.

- Columns: grade, points, rebounds, assists, steals, blocks, fouls, turnovers, and made/attempted field goals, three-pointers
  and free throws. Scores by quarter are on the left. Grade and quarter scores go to `extra` and `metadata`.
- Rows are in position order: PG, SG, SF, PF, C, on both sides. This fills in position played for a person to check.
- **Not shown, and not recorded:** platform, minutes, plus/minus, and offensive or defensive rebounds. Everyone plays
  all 20 minutes, because Rec has no substitutes.
- **Date:** not on screen, but Xbox names the file after the moment it was taken, in UTC:
  `NBA 2K27 (XBOX Series X_S)-2026_12_20-05_36_01.png`. Confirming stores the earliest such time of the game's screenshots as
  `played_at`; any other name leaves it empty, and the game is ordered by when it was added.
- A green arrow marks the viewer and a red arrow the opponent they guarded. When that opponent plays another position, it is
  offered as a correction to the assumed matchup. Nothing similar is shown for the other teammates.
- The yellow row is only the cursor. Its text is black, and the slash in made/attempted pairs is one thin, pale pixel wide, so
  only in those cells the reader follows faint ink that joins a shape. `AI Player` rows have no account icon.
- The game's own totals can be wrong. One screenshot shows five opponent fouls in the rows and 3 in the total.

## Provider interface

```go
type Extractor interface {
    Extract(ctx context.Context, req Request) (Response, error)
}
```

`Request` carries the images, the kind and the edition's attribute keys. `Response` carries the raw output and a
normalised payload. The payload has a fixed JSON schema in which every field has a nullable `value` and a `confidence`
of `high`, `medium` or `low`. Provider confidence is a hint for the reviewer, not a probability. `vision.Decode` refuses
unknown fields, missing values and wrong types.

A failure that wraps `vision.ErrTemporary`, or a deadline, may be retried. Malformed output counts as temporary, because a
model may do better next time. Any other error is permanent.

`vision.New` picks the implementation from `VISION_PROVIDER`, which is `local` unless set. `fake` returns invented fixtures, so development and
tests need no key or network. `fake:partial`, `fake:misread`, `fake:cropped`, `fake:malformed`, `fake:timeout` and
`fake:refused` simulate the other outcomes. An image that ends with the bytes `fail once` is refused the first time.

### Build payload

`gamertag`, `name` (the game's own), `position`, `height_in`, `weight_lb`, `wingspan_in`, `overall`, and `attributes` by key.
Heights are in inches. `notes` explain what could not be read.

Several screenshots of one build are combined: a value that only some show is kept. When they disagree, the value is null and
`conflicts` lists what each one showed, such as `{"field": "attributes.steal", "values": ["83", "85"]}`.

### Game payload

`teams` from top to bottom, each with `side` (`ours` or `opponent`, from the labels), `score`, `quarters`, five `players` and a
`total`. A row has `gamertag`, `grade` and the thirteen counts; `7/12` becomes a made and an attempted value. `AI Player` in the
gamertag column is a label. `matchups` holds the pair of rows that the arrows mark, counted from 1.

Several screenshots of one game are combined by side and gamertag. A row without a shared gamertag goes to its own position, or
the first free one. Conflicts work as for builds, with paths such as `teams[0].players[2].pts`.

## The local reader

`local` reads 1920 × 1080 screenshots of the three screens above, on this computer, one to four of the
same build or game. Another size or screen is a permanent error that says why. It recognises a screen by the fixed colours of its frame.

- **Numbers, grades and ratings:** it cuts out each known position, splits it into connected shapes and compares each with
  examples in `glyphs.json`. These are single characters cut from real screenshots.
- **Text:** Tesseract reads gamertags, height, weight, wingspan, position and build name. Without it those are null, and
  the payload's `notes` say so.
- **Side:** `My Team` and `Opponent` are told apart by their letters and width.

| Confidence | When |
|---|---|
| High | Every shape clearly beats the runner-up and nothing crosses the edge of the cell. Never given to text |
| Medium | Text that Tesseract scores 80 or more |
| Low | Anything doubtful or possibly covered: for example a rating below 25, or more shots made than attempted |

Measured on the nine screenshots with examples from the others: 352 of 360 box-score numbers, 34 of 36 grades, 126 of 126
ratings, and all sides, overalls, heights, weights, wingspans, positions and build names. All 24 quarter scores, 6 final scores and 3 pairs of arrows
were right. Of the 8 numbers not right, 3 were missing and 5 wrong; every one of them was marked low, and so were both grades. All 15 of the squad's gamertags were right, and 9 of 14 others; one wrong one was not marked. Tesseract cannot
tell a capital I from a small l here. The settings were chosen on these same screenshots, so expect somewhat worse on new ones.
Three of the nine are 2K Cards. Their 63 ratings were right before any of them was used as an example. One of their three gamertags
ended in a zero that was read as the letter O; it was marked low.

To teach it more, add screenshots and their values to `data/expected.json`, run `make measure`, then run in `backend/`:

```bash
SCREENSHOTS=../../../data LEARN=1 go test ./internal/vision -run Real -v  # rewrite glyphs.json
```

## Worker

The API process also runs one worker, which takes the oldest queued row of `extractions` each second. Several could run at once.

| Limit | Value |
|---|---|
| One attempt | 60 seconds |
| Reserved for a worker (lease) | 90 seconds |
| Attempts | 3, then `extraction_failed`; asking again starts another three |
| Wait before another attempt | 10 seconds, then 20 |

- Each attempt is its own row with provider, model, version, raw output and error. A finished row never changes.
- `locked_until` is the end of the lease while running, and the earliest start while queued.
- An attempt whose lease ran out is marked failed and tried again. Its late result is discarded.
- Stopping the program puts the current attempt back in the queue.
- Only temporary failures are retried. A crash in the reader fails that attempt and leaves the program running.

## Validation

Findings are attached to a field path.

**Blocking for a game:** made greater than attempted; three-pointers greater than field goals; a count below 0 or above 999;
missing score or result; a result that does not fit the score, unless the game ended early; the same player twice; an AI row
with a player; a registered player on our side without a build or position; a build of someone else or of another edition; the
same game again.

**Warnings the reviewer must acknowledge:** points differ from `2×FGM + 3PM + FTM`; a column does not add up to the team
total; the score differs from the total points or from the sum of the quarters; a side has other than five participants; the
screenshots disagree and the value is still empty; it is not readable which team is ours; a row on our side that is not
an AI player and has nobody chosen; a possible duplicate.

A rule is skipped when one of its values is missing. `games.Validate` applies them to drafts, confirmations and corrections.

**Build findings** are about the draft. Blocking: no player, no nickname, and the other rules for saving a build. Warnings:
`missing` for a number without a value, and `conflict` for screenshots that disagree until the value is filled in.

Numbers are never repaired silently. An unreadable value is `null`.

## Player matching

1. Compare the extracted gamertag with every current and former gamertag, ignoring case.
2. An exact match is proposed as that player.
3. Otherwise list similar tags as candidates, treating commonly confused characters (`0/O`, `1/l/I`, `5/S`) as the same.
   Nothing is preselected. Similar means at most one character in four differs.
4. Position and statistics are never used.
5. Only rows on our side are matched. A tag of a player outside the squad is pointed out, not chosen.

## Build suggestion

For a matched player, rank their active builds in that edition by evidence: build characteristics visible on screen, then
build position equal to the position shown, then how often the build was used at that position in confirmed games.

| Confidence | When | Interface |
|---|---|---|
| High | Visible characteristics match exactly one build | Preselected |
| Medium | Exactly one build has the position shown and was used there before, and no other build was | Preselected, flagged |
| Low | Several builds fit, or only position agrees | Nothing selected |

Each suggestion lists its reasons and the alternatives. Position alone is always low confidence, even when the player has
only one build at that position. Every suggestion still needs confirmation.

## The short check

**Add game** in the header shows only the values that need a person: `unsure` ones, blank ones in the score, quarters and rows, and those with a finding, beside
position and build. Of the first ten imported games, every value that was corrected during review had been read with low confidence. A wrong value read with high
confidence and without a finding would not be shown, so the full review stays one press away. It takes over when nothing was read, the sides or rows are
unclear, a player on our side has no exact match, or a duplicate is possible. Both save the same draft and confirm in the same way.

## Duplicates

1. **Same image:** the hash matches an earlier upload, and the API returns the ingestion that used it.
2. **Same ingestion:** a unique foreign key makes a second confirm return the existing game.
3. **Same game:** the fingerprint is a hash of edition, final score and each side's sorted gamertags with points. It is set
   only when all of those are known, and an exact match blocks confirmation.
4. **Probably the same game:** same score and mostly the same gamertags. This warns and shows both games.

## Confirmation

One transaction: lock the ingestion, check the draft revision, validate again, check duplicates, insert the game and its
participants, statistics and lineups, write the audit entry, and mark the ingestion confirmed. Any failure rolls back
everything.

Re-extracting adds an attempt to the same ingestion. It replaces a saved draft only if the reviewer agrees.
