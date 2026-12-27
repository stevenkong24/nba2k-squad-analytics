# The app on two computers

Status: approved by the owner on 2026-12-26. Part 1 is issue #163; part 2 gets its own issue and plan.

## Why

The owner wants to add builds and games on either of two computers and have one set of data. The first computer, which holds all of it, is out of reach for
now. The owner does not want OneDrive.

## Goals

- **Part 1:** this computer starts today from the published copy, with the original IDs.
- **Part 2:** `make sync` on each computer combines both sets of data.

Not goals: working on both at the same moment, automatic syncing, screenshots in the published copy.

## Approaches

| Approach | Trade-off |
|---|---|
| **Private GitHub repository, encrypted files (chosen)** | Needs only internet access and the GitHub account both computers already use |
| USB stick | Nothing online, but a file is carried for every sync |
| Direct connection to one database | Nothing to merge, but both computers must be on |

## Part 1: load the published copy

`make import-published` downloads `data.bin` from GitHub Pages, opens it with `SITE_PASSWORD` and writes one transaction into a migrated database
without any squad, player, build or game.

- Kept: IDs of squads, players, builds, games, participants, goals and ingestions; dates, revisions, voided and archived states, confirmed and unavailable matchups.
- An ingestion is recreated as confirmed, without draft or screenshots. That is how part 2 recognises one whose evidence is still on the other computer.
- Not in the copy: screenshots, extractions, unfinished imports, former members, archived goals and full audit entries. Each game and build gets one audit entry, `imported`.
- IDs of gamertags, memberships and matchups are not published, so they are new. Part 2 matches those by their content.
- Before the commit every record is read back and compared with the published one. Any difference cancels everything.

## Part 2: sync

- `make sync` backs up locally, downloads what the other computer saved, merges it in one transaction, and uploads this computer's data. Files are encrypted before
  they go to a private repository that is separate from this public one.
- Records are matched by ID. New ones are added, with their screenshots. Audit entries of both are kept. Derived data is worked out again.
- The same game on both, by fingerprint, or an identical build, counts once.
- A record changed on both sides stops the sync, which shows both versions and asks which to keep.
- An ingestion without evidence takes the evidence of the other computer.

Until the first sync, publishing from either computer replaces the site with only that computer's data, so neither should publish.
