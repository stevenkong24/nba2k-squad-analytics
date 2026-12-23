# Quick Add game

Status: approved by the owner on 2026-12-23. Issue #150. Part 1 of the redesign; the new Overview comes next.

## Why

The owner opens the app for two things: the Overview, and adding games while playing. Adding one now means leaving the page, uploading,
and looking through about 190 values between two matches.

## What the past imports show

Measured on 2026-12-23 on the ten games added so far, each from one screenshot:

- The reader doubted 0 to 9 values a game, 6 on average (the gamertag cell of the total rows, which is always empty, not counted).
- 15 values were corrected before adding: 11 had been left blank and 4 were wrong. **All 15 had been marked as doubtful.**
- Two games had four blank shooting values each when they were read, show no correction during review, and are complete now. They were probably added
  with the blanks and corrected later. The full page does not point out blanks.
- Seven of ten had a total on the screen that differs from its rows. The game's own totals are sometimes wrong.

So asking only about doubtful and blank values would have caught every known mistake. It cannot show mistakes that nobody noticed.

## What it does

A yellow **Add game** button replaces **Import** in the header, on every page and beside the menu on a phone. It opens a panel:

```
 1 Add                     2 Check                              3 Done
 ┌──────────────────────┐  ┌───────────────────────────────┐   ┌─────────────────────────┐
 │ Paste, drop or       │  │ Win, 72–61                    │   │ Added. You're now 6–5.  │
 │ choose the box score │  │ [screenshot, can be enlarged] │   │                         │
 │                      │  │ Builds   Ayo PG [Ace      v]  │   │ [Add the next game]     │
 │ 1 screenshot waiting │  │          Bex SG [Choose   v]  │   │ Open the game    Close  │
 └──────────────────────┘  │ 3 values to check             │   └─────────────────────────┘
                           │ Bex, 3PM [2]  Bex, 3PA [ ]    │
                           │ [Add game]  See every value   │
                           └───────────────────────────────┘
```

1. **Add.** The upload starts as soon as an image is pasted, dropped or chosen. Several screenshots of one game are chosen together, at most four.
2. **Check.** The result and score, the screenshot, each player's position and build, and one box for every value that is doubtful or blank. A box stays
   when it is filled in. A total that differs from its rows is listed with the existing "I checked these" tick.
3. **Done.** The new record, and **Add the next game**, which goes back to step 1. The page behind shows the new numbers.

Closing the panel loses nothing: the draft is saved on the server, and the button shows how many screenshots are waiting.

## When the full page takes over

The panel says why in one line and offers **Open the full review** instead of **Add game** when:

- the screenshot could not be read;
- it is not clear which team is ours, or a side does not have five rows;
- a player on our side is not recognised by exact gamertag;
- the game may already be recorded;
- something else blocks adding and has no box in the panel.

**See every value** opens the full page at any time, with what was typed so far.

## Approaches

| Approach | Trade-off |
|---|---|
| **Panel over any page (proposed; the owner saw it in the mockup)** | Never leaves the page, and only asks what matters. Two ways to review a game |
| Shorten the Import page | One way to review, but still leaves the page for every game |
| Watch a folder and import by itself | Fastest, but the PC must receive the Xbox files first, and a person must confirm every game anyway |

## Proposed, for the owner to correct

- **Builds come from the existing suggestion, not from "same as last game".** This differs from the mockup. Only 24 of 36 player rows had the same
  build and position as the game before. The suggestion looks at all earlier games, and leaves the build open when several fit.
- **Import leaves the menu, but its page stays** at the same address. "Screenshots waiting" in the panel opens it, for games and builds.
- **A missing date is pointed out.** The time of a game comes only from the Xbox file name. Pasting a copied picture, instead of the file, loses it, and the
  game would then be missing from sessions and date ranges. The panel says so before uploading, and offers **Choose the file** or **Add without a date**.
- **Blanks may stay blank.** They are stored as not recorded, never 0, and the panel says how many are left.

## How

- Frontend only: no new endpoint, table or dependency. The upload, draft, confirm and discard endpoints and their checks stay as they are.
- The panel reuses `Dialog` (with a wider size), `useDraft`, `useChecks`, `Checks` and `Screenshots`. Those that read the squad from the page get it passed
  in, because the panel sits outside the page.
- The boxes are the draft's `unsure` fields plus every empty number in the score, quarters and rows, fixed when the check opens.
- After adding, every loaded report is asked for again. The record comes from the overview report, not from the browser.
- The published copy has no button.

## Must not happen

- A game counts before **Add game** is pressed, or twice when it is pressed twice.
- A build is chosen from position alone, or a player from anything but an exact gamertag.
- A doubtful or blank value, a warning or a possible duplicate is passed over in silence.
- Closing the panel, or opening the full page, loses the last thing typed.

## Settled while building

- The import pages don't show the header button, because they have their own upload and their own **Add game**.
- A total that differs from its rows gets a box as well as the tick, so it can be compared and corrected in place.

## Tests

- Unit: which boxes appear for doubtful, blank and clean readings; every reason for the full page; the missing date; an unaccepted warning blocks adding; a failed
  upload and a failed save.
- Browser: paste, check, add, then add the next game; close half-way and continue; by keyboard and at phone width; no button in the published copy.
- The existing import tests keep passing, apart from the step that opens Import from the menu, if there is one.

Docs: user guide, design system, screenshot ingestion, and a decision entry about the short check.

## Not included

The rest of the redesign, automatic import, dates typed by hand, a better reader, and quick adding of builds.
