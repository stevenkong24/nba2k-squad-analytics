# Midnight redesign

Status: direction and palette chosen by the owner on 2026-12-28. Issue #168.

**Palette changed by the owner later that day:** near-black and charcoal, champagne for everything that can be selected, green for positive and red for negative. Where this
document says navy, slate or cobalt, `docs/design-system.md` holds the current colours. Ranks are ivory.

## Why

The owner wants the app to feel premium and immersive: a command center crossed with a basketball editorial, dark and sophisticated, where everything
has a reason to exist. Numbers, formulas, rules, wording and addresses stay as they are.

## Approaches

| Approach | Trade-off |
|---|---|
| Recolour only | Quick, but today's layout stays, so it won't feel different |
| **New foundation, then the key pages (chosen)** | Every page changes through the shared parts; Overview, player, build and game also get a new composition |
| Every page on its own | Most variety, but pages drift apart |

## Decided by the owner

- Midnight navy is the page. Slate is panels, navigation and data sections. Electric cobalt is active states, selected players, charts and key
  metrics. Muted champagne is editorial highlights and rankings. Warm ivory is type, headlines and important figures.
- The court stays, for presenting lineups. It is not a decoration elsewhere.
- Statcast is not a model for this.
- Condensed athletic type for prominent numbers, monospaced type for statistical data.
- Integrated sections, subtle dividers, nested layouts and negative space instead of a floating rounded card for everything. Borders, not shadows.
- Custom charts, hover and state transitions, one set of icons, distinctive active and selected states.

## Calls made while designing

- **Frame:** a slate rail on the left from 1024 pixels, with an icon and a label for each section. The current section has a cobalt edge. Below that width the
  menu stays.
- **Cobalt twice:** electric cobalt is too dark for text on slate, so it fills buttons and marks, and a lighter tint of it is for links and text.
- **Win and loss** keep colours of their own, warm gold and coral, because cobalt means "selected". (Sea green was tried first; the owner found that it clashed with the blue.) Filled and outlined still tell them apart.
- **Type:** Archivo at its narrowest for figures and headings. JetBrains Mono for tables and values. Sentence case, no labels above headings.
- **Overview:** the record at display size with the last ten games in one band, the four main numbers in one divided strip, then players, builds and goals
  beside the lineup on its court.
- **Player, build, game:** a masthead with the name or score at display size and the record or facts beside it, divided by lines.
- **Motion** answers an action, or shows a change. None runs with reduced motion.

## Not included

New statistics, a light theme, changes to the API, and new layouts for the other pages.

## What would make it a failure

Numbers harder to read than before, a phone page that scrolls sideways, a state shown by colour alone, or decoration that says nothing.
