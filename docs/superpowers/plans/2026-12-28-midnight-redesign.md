# Midnight Redesign Implementation Plan

**Goal:** Replace the look of the app without changing a number, rule or address.

**Architecture:** Tokens in `frontend/src/index.css` carry the palette and type. Shared components carry the frame and states. Four pages get a new composition.

**Spec:** `docs/superpowers/specs/2026-12-28-midnight-redesign-design.md`. Executed in the session with one second agent.

## Global constraints

- Only tokens from `index.css`; text meets 4.5:1 on `ground`, `panel` and `raised`, marks meet 3:1.
- Accessible names, roles, headings and wording stay, because the tests and screen readers rely on them.
- No statistics in components. Missing is never zero. Colour is never the only cue.
- Controls are 44 pixels high. The page never scrolls sideways from 360 pixels.
- Motion only through CSS, off with reduced motion.

## Tasks

- [x] **1. Tokens and type** (`index.css`, `tokens.test.ts`, `package.json`): new palette, `fill`, `prize`, `font-data`, `figure` and `data` utilities.
- [x] **2. Frame and shared parts** (`Shell`, `Icon`, `sections`, `Button`, `Tabs`, `Table`, `MetricValue`, `Section`, `Filters`, `Form`, `Dialog`, `Court`, `states`).
- [x] **3. Overview** (`pages/overview/*`).
- [x] **4. Charts** (`Plot`, `TrendChart`, `PlayersChart`, `SmallLine`), second agent.
- [x] **5. Player, build and game pages** (`pages/players`, `pages/builds`, `pages/games`), second agent.
- [x] **6. Other pages:** replace one-off looks that contradict the foundation; check screenshots.
- [ ] **7. Docs and all checks:** design system, decision 29, `make check`, browser tests.

## Review focus

- A long squad, player or build name must not widen the rail or masthead (`truncate` or wrap).
- Monospaced digits are wider: tables scroll inside their region at 360 pixels, never the page.
- An empty squad, one game, and a missing value still read properly.
- The published copy has no Import and Settings and shows its footer.
- Forced colours and reduced motion keep the current section and focus visible.
