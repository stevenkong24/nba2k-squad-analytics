# Decisions

One entry per decision. Add a new entry rather than rewriting an old one; mark replaced entries as superseded.

## 1. Modular monolith with an in-process worker

One Go binary serves the API and runs extractions. Four users do not justify a broker or separate services.
**Cost:** a restart interrupts running extractions. Leases make them retry.

## 2. The extractions table is the queue

`FOR UPDATE SKIP LOCKED` on `extractions` gives retries and history without another table or dependency.
**Cost:** a second kind of background job would need its own table or a general queue.

## 3. Screenshots on disk, metadata in PostgreSQL

Files are named by SHA-256 under `data/uploads/`, which removes duplicate files and keeps the database small.
**Cost:** a backup must include both.

## 4. Analytics computed from source, cached by revision

Any change to verified data raises `squads.data_revision`, which makes every snapshot for that squad stale. We rejected
incremental counters because a missed adjustment leaves wrong numbers that nobody notices.
**Cost:** the first read after a change recomputes. Measured with 5,000 games
(issue 92): at most 0.4 seconds to recompute any report and 10 ms to read a stored one, so the decision stands. Trends, filtered
lists and the optimiser are never stored and always take the longer time. `make benchmark` measures again.

## 5. Attributes as rows

`attribute_definitions` and `build_attributes` instead of columns or free-form JSON. A new edition needs no DDL, and
foreign keys still reject unknown attributes.
**Cost:** reading a build takes a join.

## 6. Assumed matchups are never stored

They are derived when read, so a guess cannot later be mistaken for a fact.

## 7. A lineup is the registered players, not all five

The fifth Rec teammate is usually a stranger. Including them would make nearly every lineup unique.
**Cost:** results include an influence the lineup does not name, so the interface says so.

## 8. Games are voided, not deleted

History and original evidence stay available. Voided games are left out of analytics and duplicate checks.

## 9. Standard library router, pgx, SQLC and goose

`net/http` covers method and path routing. SQL stays visible and typed. goose and SQLC read the same migration files.

## 10. Screenshots are read on this computer

The owner wants no paid API, and checks every value before saving it. The game draws the same characters in the same places,
so a reader can compare each digit with known examples. Tesseract reads gamertags. A trial on six real screenshots read 352
of 360 box-score numbers and 62 of 63 build ratings; the last was covered by a game logo. It marked all nine as unsure.
Claude's API was considered: about $0.002 to $0.08 per screenshot, billed separately from a Claude subscription.
**Cost:** it only works for 1920 × 1080 screenshots of this layout, and a game update that moves things breaks it until the
positions are updated. Typing values by hand always works. The adapter stays behind `vision.Extractor`.

## 11. No generated API client yet

TypeScript types are written by hand beside the client. Revisit if the two drift apart.

## 12. AI teammates are subtracted from our totals

The owner's squad plays with an `AI Player` in the fifth slot. Its box score is stored as evidence, but our team totals
exclude it, so squad and lineup statistics describe the people. This narrows decision 7, which still applies when the
fifth teammate is an unregistered person.
**Cost:** one missing AI value makes that squad total unknown for the game, and the final score still includes AI points.

## 13. PostgreSQL on port 5433

The owner's machine already runs another PostgreSQL on 5432. Ours moves rather than theirs.

## 14. React Router and TanStack Query

Nine sections need links, a working back button and the squad in the address, and nearly every page loads data with loading,
error and retry states. Both libraries are widely used and small, and replace code we would otherwise write for each page.
**Cost:** two dependencies to keep current. React Router 8 raises the minimum Node version to 22.22.

## 15. Record only what the screen shows and the owner uses

Platform, date, minutes, offensive and defensive rebounds and recorded plus/minus are gone. The date came back in decision 19. The owner does not need the
first two, everyone plays the whole game, and the rest are not on screen.
**Cost:** no statistics per possession, and games entered out of order appear in that order.

## 16. Assumed matchups count by default

The squad usually guards by position, so counting only confirmed matchups would hide most games. Assumed ones are still
derived, never stored, and always counted separately beside the result.

## 17. Charts are hand-written SVG

The app needs one line chart and one range bar. A chart library would be the largest dependency of the frontend, and gaps,
hollow marks and keyboard reading would still need custom code.
**Cost:** a new kind of chart has to be written. Reconsider a library when a third kind is needed. (Since then the range bar is gone and a dot chart, made of positioned elements, was added.)

## 18. A read-only, encrypted copy on GitHub Pages

The owner wants teammates to see the statistics for free. Pages serves only files, so the copy holds recorded answers of the API,
encrypted in the browser's own formats. It lives on the branch `gh-pages` of this repository, whose single commit each publish
replaces. A private tunnel to the full app was considered: it needs the owner's computer on and software on every device.
Its optimiser offers four members and a preset, because those answers can be recorded; weights, limits and opponents have too many
combinations.
**Cost:** no import or editing there, it is as old as the last publish, and the password can be guessed offline.

## 19. The date of a game, from the screenshot's name

On 2026-12-20 the owner asked for game logs and for statistics by week and month, which need dates. The screen still shows none,
but Xbox names each screenshot after the moment it was taken, so the date costs nobody any typing. It is parsed in PostgreSQL,
so the migration that fills in old games and confirming a new one use the same rule.
**Cost:** a renamed or non-Xbox screenshot has no date, and such a game sorts by when it was added.

## 20. Date ranges only in the local app

Superseded by decision 21.

On 2026-12-20 the owner chose that a range of dates filters every report in the local app, and the published copy shows all
games only. A range changes every number, and the published copy holds only answers recorded when it was published.
**Cost:** teammates cannot see a week or a month on the published copy. Recording each month there would make it possible.

## 21. Whole months in the published copy

On 2026-12-22 the owner chose that teammates see months in the published copy, which supersedes decision 20. Publishing also records what the player,
build and defence pages ask for in each calendar month with dated games. A month is the publisher's: its answers are stored under its first and last day,
so every reader sees the same numbers. Any other range in the address shows a message instead of the page.
**Cost:** each month makes the file larger and publishing slower (#118 has the measurements), and other ranges and pages still need the app itself.

## 22. Plain numbers in the interface

On 2026-12-22 the owner found the likely range of the win rate, the adjusted rate and the games and reliability under every number unnecessary. The
interface now shows records and averages as they are, and the number of games once. The API still returns all of it, because the order of lists,
the rule of 5 games and the optimiser use it.
**Cost:** a page no longer says how much a number could still move. Nothing with fewer than 5 games is ranked, as before.

## 23. Recaps go to Discord through a webhook, by a button

On 2026-12-22 the owner asked for a session's recap in Discord and chose a button over posting automatically: the app cannot know which import is the last
of an evening, and a person sees the numbers first. A webhook needs no program that always runs, unlike a bot. The message is sent only when it is still
the one that was shown.
**Cost:** player names and statistics leave this computer, one channel serves every squad, and nothing stops posting a session twice.

## 24. Season Wrapped is one report with a fixed end

On 2026-12-23 the owner asked for a story of the season for the squad and each player, and named its end. One report holds every story, because the browser may not work out statistics
and the published copy needs one request. The end is a constant: there is one season so far, and every recorded game belongs to it.
**Cost:** the next season needs a code change and a start date. A "best teammate" is left out, because all four have played every game together.

## 25. A short check for adding a game

On 2026-12-23 the owner approved adding games from a panel on every page that asks only for doubtful and blank values, those with a finding, and builds. All 15
values corrected while reviewing the first ten games had been marked doubtful by the reader. The full review stays for every unusual game and is always offered.
**Cost:** a wrong value that the reader was sure of, and that breaks no rule, is easier to miss than on the full page.

## 26. An Overview of answers instead of everything

On 2026-12-24 the owner had the Overview rebuilt from the design in `docs/superpowers/specs/2026-12-23-new-overview-design.md`. It shows the record, four numbers with their recent
change, and who and what is behind them. All team averages and the large trend moved to *Averages* on Results. Players are ordered by Game Score, because
four people who always play together share one win rate, and builds by the rating of the Builds page.
**Cost:** the other averages are one click further away, and the recent change compares only 5 games, so one unusual game moves it.

## 27. Builds by player, and records in one line

On 2026-12-24 the owner had Builds and Records rebuilt from the design in `docs/superpowers/specs/2026-12-24-new-builds-and-records-design.md`. Builds opens with each player's
builds in the order of the rating, because the choice before a game is between one person's builds. Records names the holder of each record and each player's
closest milestone first; ties for second and third are one click away. No formula changed.
**Cost:** builds of different players are compared on a second tab, and the order by win rate is no longer the first thing shown.

## 28. Two computers meet in a private Git repository

On 2026-12-26 the owner chose this over a USB stick, a direct connection and OneDrive (`docs/superpowers/specs/2026-12-26-two-computers-design.md`). Git already keeps old versions, which the
merge compares with, and refuses an upload that would replace another. Files are encrypted before they reach it, with a password of their own, because everybody who can open the
site knows that one and screenshots are never published.
**Cost:** every version stays in the repository, so it grows with each sync, and a new source column must also be added to the synced data.

## 29. A dark look with a rail, where green and red mean results

On 2026-12-28 the owner asked for a premium command center with an editorial side (`docs/superpowers/specs/2026-12-28-midnight-redesign-design.md`). It replaces the look of
#66. The first palette was navy and cobalt, but the blue clashed with green wins, and the owner wants positive to be green and negative red. So the page is charcoal, the one
accent is champagne, and green and red are kept for results, besides messages and destructive buttons. Statistics use a second typeface, JetBrains Mono, because Archivo has no monospaced form.
**Cost:** red and green are the hardest pair for colour-blind people, so every result also needs a word or a filled or outlined mark. One more font to download, and the rail takes 208 pixels, so side-by-side columns start on wider screens.
