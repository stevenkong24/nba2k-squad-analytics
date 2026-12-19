# Design system

**Status:** proposed. The owner approves the sample screen before any page is built (#66). To see it, run `make web` and
open `/design-sample.html`. Its numbers are invented, and it is not part of the production build.

The tokens live in `frontend/src/index.css`. Tailwind's own colours, text sizes and corner radii are switched off, so a
page cannot use anything else by accident.

## Idea

The app's job is to stop small samples from looking like facts, so uncertainty is the main visual element. The **evidence
strip** draws a win rate as its likely range instead of a single number. Everything around it stays quiet.

- Solid bar: the 95% interval. More games make it shorter.
- White mark: the adjusted win rate used for ranking.
- Dashed outline without a mark: fewer than 5 games, so not ranked.

## Colour

| Token | Use |
|---|---|
| `ground`, `panel`, `raised` | Page, table, hover or selection |
| `line` | Decorative dividers only |
| `control` | Borders of inputs and dashed outlines |
| `ink`, `quiet` | Main text, supporting text |
| `accent` | Links, current section, focus, main button. Never a result |
| `win`, `loss` | Results |
| `danger` | Errors and destructive actions |
| `series-1` to `series-4` | Chart lines, one per player or build |

`src/tokens.test.ts` checks every text colour on every surface for WCAG AA (4.5:1), and control borders and chart marks
for 3:1.

The four series colours were chosen by simulating protanopia, deuteranopia and tritanopia; the closest pair differs by 11
(OKLab × 100). Colour is still never the only cue: series also differ by dash pattern and marker, and carry a direct label.

## Meaning without colour

| State | Shown as |
|---|---|
| Win, loss | Filled square with `W`, outlined square with `L` |
| Reliability | The words High, Moderate, Low or Too few games |
| Not ranked | "Not ranked" instead of an adjusted rate |
| Missing | "Not recorded" or the reason. Never 0, a dash or an empty cell |
| Estimate | "(est.)" in the label |

## Type

One typeface, Archivo (OFL licence), served from our own files. Its width is adjustable: headings and the score are wide,
and tables are narrow so that more columns fit. Digits in tables have equal widths.

Sizes: `note` 13, `body` 15, `section` 18, `title` 26, `score` 56 pixels at the default browser setting. Use sentence case.

## Layout

- Spacing uses Tailwind's 4-pixel steps. Table cells have 12 by 8 pixels of padding.
- Prefer tables. Do not put sections in cards. Corners are 2 pixels on marks and 4 on controls.
- Controls are at least 44 pixels high.
- Wide tables scroll inside their own focusable region; the page itself never scrolls sideways.
- Focus is a 2-pixel accent outline. Animation is off when the system asks for reduced motion.
