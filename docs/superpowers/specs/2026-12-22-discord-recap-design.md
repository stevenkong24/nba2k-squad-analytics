# Discord recap

Status: waiting for approval.

## Why

The squad should see how an evening went in the chat they already use, without opening the app.

## What it does

A **Post to Discord** button on a session's page opens a dialog with the exact message. **Post** sends it and says whether it arrived.

The message holds, in this order: weekday, date and won–lost record; player of the session; top scorer; best line; first places in the
squad's records, at most three and then "and N more"; toughest line. A part without a value is left out. Shared places name everybody.

## Approaches

| Approach | Trade-off |
|---|---|
| **Button (chosen by the owner)** | One click, but the numbers are checked and the evening is complete |
| Automatic after the last import | No click, but the app cannot know which import is the last, and could post a mistake |
| Discord bot with commands | Teammates could ask for statistics, but it needs a program that always runs |

## Decided by the owner

- A button, not automatic posting.

## Proposed, for the owner to correct

- **Tone:** a light roast. One "toughest line", the lowest Game Score of the session, and no other low points.
- **Names:** player names only. No gamertags, opponents or screenshots.
- **Posting twice:** allowed, for instance after a correction. The app does not remember what it posted.
- **One channel:** `DISCORD_WEBHOOK_URL` in `.env` serves every squad. Without it the dialog explains how to set it up.

## How

- A new package `discord` turns a session report into text (pure) and sends it with `net/http`. No new dependency or table.
- `GET S/analytics/sessions/{id}/recap?tz=` returns the text, the data revision and whether a webhook is set. `POST` to the same path sends it.
  It carries the previewed revision and is refused with a conflict when the data has changed since, so what was seen is what is sent.
- Every number comes from the existing session report. `formula_version` stays.
- The published copy has no button.

## Must not happen

- The webhook link is a secret: never in a response, a log or an error. Go's HTTP errors contain the address, so they are not passed on.
- Only `https://discord.com/api/webhooks/…` is accepted, and redirects are not followed.
- A player's name must not ping anybody: mentions are switched off in the request.
- After a timeout the app says that the message may have arrived. It never retries by itself.

## Tests

Message text for normal, missing, shared and many-record sessions; sending against a local test server, including refusal and timeout, and
that no error shows the link; both routes in the squad isolation test; the dialog's loading, error, not-set-up and success states.
Docs: API contracts, architecture (first outgoing connection), user guide, a decision entry, `.env.example`.

## Not included

Automatic posting, a bot, images, a channel per squad, and Season Wrapped, which gets its own design.
