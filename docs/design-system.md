# Design system

**Status:** palette and direction chosen by the owner on 2026-12-28 (#168); it replaces the look of #66. To see the sample screen, run `make web` and
open `/design-sample.html`. Its numbers are invented, and it is not part of the production build.

The tokens live in `frontend/src/index.css`. Tailwind's own colours, text sizes and corner radii are switched off, so a
page cannot use anything else by accident.

## Idea

The **court** is the main visual. Picking a lineup moves its players to their positions on a half-court, so the choice and
its result are seen together. The fifth slot shows the AI player with a dashed outline, because it is left out of squad
totals. It presents lineups and is never decoration. Everything else is near-black with
charcoal sections, divided by lines instead of cards. The
overview always shows it: empty until four players have a game together, then with the most used lineup even when it is too early to rank.

Numbers are **plain**. A win rate is won–lost and a percentage, without a prediction of the true rate. The number of games stands once, with
the record. A number repeats it only when some of those games lack the value: "in 6 of 8 games". (The sample screen still shows the older range bars.)

Put the evidence for a choice directly under the control that changes it.

## Colour

| Token | Use |
|---|---|
| `ground` | Near-black: the page |
| `panel`, `raised` | Charcoal: navigation, table headings and data sections; hover or selection |
| `line` | Decorative dividers only |
| `control` | Borders of inputs and dashed outlines |
| `ink`, `quiet` | Main text, supporting text |
| `accent` | Champagne: links, main button, current section or tab, focus. Never a result |
| `on-mark` | Text on a light mark |
| `win`, `loss` | Positive is green and negative is red. Besides these, only `danger` is reddish, and a success message is green. Filled against outlined, or a word, tells them apart without colour |
| `danger` | Errors and destructive actions |
| `floor`, `floor-seam`, `floor-line`, `floor-paint` | The drawn court only |
| `series-1` to `series-4` | Chart lines, one per player or build |

`src/tokens.test.ts` checks every text colour on every surface for WCAG AA (4.5:1), and control borders and chart marks
for 3:1.

The four series colours were chosen by simulating protanopia, deuteranopia and tritanopia; the closest pair differs by 11
(OKLab × 100). Colour is still never the only cue: series also differ by dash pattern and marker, and carry a direct label.

## Meaning without colour

| State | Shown as |
|---|---|
| Win, loss | Filled bar above the line with `+`, outlined bar below it with `−` |
| Not ranked | A separate table without ranks, or "Not ranked" |
| Missing | "Not recorded" or the reason. Never 0, a dash or an empty cell |
| Estimate | "(est.)" after the value |

## Type

Two typefaces, both with the OFL licence and served from our own files.

| Utility | Use |
|---|---|
| `figure` | Archivo at its narrowest: prominent numbers and names. Headings look the same without it |
| `data` | JetBrains Mono: statistics in tables and lists. `Table` sets it for numeric columns; notes inside it keep Archivo |

Sizes: `note` 13, `body` 15, `value` 17, `section` 22, `title` 34 pixels at the default browser setting. `display` grows with the screen from 64 to 136
pixels. It is for the record on the Overview, the name or score on a player, build or game page, and the figure of a Season Wrapped card. Use sentence case.

## Layout

- Spacing uses Tailwind's 4-pixel steps. Table cells have 12 by 8 pixels of padding.
- Navigation is a charcoal rail on the left, with an `Icon` and a name for each section. The current one has a champagne edge. Below 1024 pixels it is a menu.
- The rail takes 208 pixels, so columns that need room start at `xl`, not `lg`.
- A long page is split with `Tabs`: links in a `nav` with the tab in the address (`?view=`). Controls that a tab uses stand inside it, and what
  they chose stays when the tab changes. A link to a list opens its tab, such as `players?view=roster`.
- Prefer tables. Do not put sections in cards; divide them with `line`. Corners are 2 pixels on marks and 4 on controls.
- Controls are at least 44 pixels high.
- Wide tables scroll inside their own focusable region; the page itself never scrolls sideways.
- Focus is a 2-pixel accent outline. Motion only answers an action or shows a change, and is off when the system asks for reduced motion.

## Charts

- The Overview answers in this order: the record, the last ten games, the four main numbers, players, best builds, the lineup and goals. Details are one click
  away. On a wide screen the lineup and goals stand beside the players and builds.
- Builds opens with each player's own builds, and Records with the closest milestones and one holder for each record; other tied games open with a click, and everybody who shares the record is named. A build without a rank shows the games
  it still needs instead of its rating wherever it stands beside ranked ones.
- A chart is only for change over time (`TrendChart`, `PlayersChart`, `SmallLine`) and for wins against losses (`WinsAndLosses`, on *Results*). Use a table for the rest.
- Wins against losses is a dot chart: a filled dot for wins, an outlined ring for losses, and both numbers written beside them. Percentages and
  numbers per game have a scale each. The largest difference comes first once both sides have 5 games; before that the order is fixed.
- Every axis includes zero, so none is ever cut off. Axes are labelled, and there is only one vertical axis.
- A `SmallLine` has no axes. It stands beside its number, includes zero, and leads to the full chart. Lines that are compared share one scale.
- "Better" and "worse" are written in words; the colour only supports them.
- A missing value lifts the pen. Never draw it as zero, and never join the points on either side of it.
- The trend line covers up to ten games. Small grey dots are single games.
- The value of the chosen point is written below the chart. Arrow keys, pointer and touch all move it.
- "Show as a table" under a trend holds the same numbers.
- Leave out a column of differences while none has 5 games on both sides.
- "Best" in a comparison needs at least 5 games on every side, and a metric where more or less is clearly better.

## Components

In `frontend/src/components/`. Use these before writing a new one.

| Component | Use |
|---|---|
| `MetricValue` | Any number from analytics. Takes the API's whole metric and the number of games of its record, so a partial sample always shows |
| `Table` | Any list. The API sorts and pages, or the browser sorts by a column's `value` when every row is loaded; an empty cell reads "Not recorded" |
| `Filters` | Dropdown filters above a list |
| `Form`, `TextField`, `SelectField` | Forms. API errors appear beside the field they name, or above the button |
| `Dialog` | A short task on top of a page. Open while rendered; `wide` leaves room for a picture beside the controls |
| `Button`, `LinkButton` | `main` once per view, besides **Add game** in the header, `plain`, or `danger` for destructive actions. `LinkButton` goes to another page |
| `Section` | A part of a page with its own request. Its failure leaves the rest usable |
| `RecordLine`, `recordColumns` | A record in words, or as table columns |
| `Tabs` | The parts of a long page. Only the chosen one loads |
| `MetricList`, `MetricGroups`, `Trend` | All metrics of a team or lineup; those of a player or build, with the main five large and the rest in groups (`grouped` in `metrics.ts`); and the trend that each name opens. Keep a list and its trend on one tab |
| `TrendChart` | One metric of one subject over time |
| `PlayersChart` | One metric of several players over time, matched by game. Never two metrics, because they don't share a scale |
| `Plot` | The axes and the slider that both charts share |
| `SmallLine` | The last ten games beside a number, without axes. Hidden from screen readers |
| `Court` | A lineup on the floor |
| `Icon` | The mark of a section, always beside its name |
| `Masthead`, `Rank` | In `pages/players/parts.tsx`: the head of a player or build page, and a place in a ranking |
| `Loading`, `Failure`, `Notice`, `Success` | Page states |

Filters, sorting and the page offset live in the address through `useUrlState`, so links and the back button restore them. `AppRouter` turns
the router's transitions off, so that a quick second change never overwrites the first.

`selectLook` in `select.ts` is the look of a dropdown outside a `Form`. A disabled `main` button looks plain.

## Accessibility checks

`look` in `frontend/e2e/look.ts` runs in the browser tests on every page, with and without games. It fails for a serious or
critical finding of axe, and for a page that scrolls sideways at 360, 768, 1280 or 1920 pixels. Its screenshots are in
`frontend/test-results/`. Call it for every new page.

The journeys from upload to confirmation, for a build and for a game, move through the controls with the Tab key only. Axe does
not judge how a page sounds, so listen to new forms with a screen reader.
