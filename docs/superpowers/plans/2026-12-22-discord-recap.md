# Discord Recap Implementation Plan

**Goal:** A button on a session's page previews its recap and posts it to Discord.
**Architecture:** Package `discord` turns the existing session report into text and sends it. Two routes in `httpapi`, one dialog in the session page.
**Tech Stack:** Go standard library, React, TanStack Query. No new dependency.
**Spec:** `docs/superpowers/specs/2026-12-22-discord-recap-design.md`. Issue #142. Executed inline.

## Global Constraints

- The link never appears in a response, log or error. Only `https://discord.com/api/webhooks/…`; no redirects; mentions off; no retry.
- Missing is a dash or left out, never 0. Statistics are only formatted here, never calculated. `formula_version` stays.

## Review Focus

- A name with backticks must not break out of the code block (task 1).
- A record of zero, such as 0 blocks, is no record (task 1).
- A very long session still fits and keeps the best and toughest line (task 1).
- A player renamed between preview and post is refused (task 2).
- `make e2e` must never reach a real webhook (task 2).

## Tasks

- [x] **1. Text and sending.** `backend/internal/discord/{text,discord}.go` with tests. `Text(analytics.SessionDetail, reports.Names, *time.Location) string`,
  `NewService(*reports.Service, link string) (*Service, error)`, `Recap(ctx, squadID, sessionID, tz) (Recap, error)`,
  `Post(ctx, squadID, sessionID, tz, text) error`. New fault kind `discord_failed`, status 502.
- [x] **2. Routes.** `GET POST S/analytics/sessions/{id}/recap`, `Services.Discord`, `DISCORD_WEBHOOK_URL` in the server; isolation, conflict and not-set-up tests.
- [x] **3. Dialog.** `frontend/src/pages/sessions/DiscordRecap.tsx`, hidden in the published copy; tests for preview, sent, refused, changed and not set up.
- [x] **4. Docs** and `make check`, `make test-integration`, `make e2e`.
