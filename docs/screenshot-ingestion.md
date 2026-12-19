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

Comparing `payload` with `draft` shows exactly which values a person changed.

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

`vision.New` picks the implementation from one configuration value. `fake` returns invented fixtures, so development and
tests need no key or network. `fake:partial`, `fake:malformed`, `fake:timeout` and `fake:refused` simulate the other
outcomes.

## Validation

Findings are attached to a field path.

**Blocking:** made greater than attempted; three-pointers made greater than field goals made; negative counts; missing
score, result or date; the same player twice; a registered player without a build or position; a build that belongs to
someone else; an attribute outside its defined range.

**Warnings the reviewer must acknowledge:** points differ from `2×FGM + 3PM + FTM`; rebounds differ from offensive plus
defensive; player points do not add up to the team score; a side has other than five participants; a possible duplicate.

Numbers are never repaired silently. An unreadable value is `null`.

## Player matching

1. Compare the extracted gamertag with every current and former gamertag on the game's platform, ignoring case.
2. An exact match is proposed as that player.
3. Otherwise list similar tags as candidates, treating commonly confused characters (`0/O`, `1/l/I`, `5/S`) as close.
   Nothing is preselected.
4. Position and statistics are never used.

If the platform is unknown and the tag exists on more than one, a person chooses.

## Build suggestion

For a matched player, rank their active builds in that edition by evidence: build characteristics visible on screen, then
build position equal to the position shown, then how often the build was used at that position in confirmed games.

| Confidence | When | Interface |
|---|---|---|
| High | Visible characteristics match exactly one build | Preselected |
| Medium | Exactly one build fits position and history | Preselected, flagged |
| Low | Several builds fit, or only position agrees | Nothing selected |

Each suggestion lists its reasons and the alternatives. Position alone is always low confidence, even when the player has
only one build at that position. Every suggestion still needs confirmation.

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

Re-extracting adds an attempt to the same ingestion. It replaces the draft only if the reviewer agrees.
