import { screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";

import type { Quarters } from "../../api/analytics";
import type { Metric } from "../../api/client";
import { open, problem } from "../../test-server";

afterEach(() => vi.unstubAllGlobals());

const m = (value: number | null, games: number): Metric => ({
  value,
  sample_size: games,
  reliability: games < 5 ? "insufficient" : "low",
  estimate: false,
  unavailable_reason: value === null ? "no_games" : null,
});
const record = (wins: number, games: number) => ({
  games,
  wins,
  losses: games - wins,
  win_rate: m(games ? wins / games : null, games),
  adjusted_win_rate: games ? 0.5 : null,
  interval: games ? { low: 0.2, high: 0.8 } : null,
});
const quarters = (games: number): Quarters => ({
  games,
  quarters: [1, 2, 3, 4].map((quarter) => ({
    quarter,
    scored: m(games ? 18 : null, games),
    conceded: m(games ? 20 : null, games),
    margin: m(games ? -2 : null, games),
    won: 1,
    tied: 0,
    lost: 5,
  })),
  checkpoints: [2, 3].map((after) => ({
    after,
    leading: record(4, games && 5),
    tied: record(0, 0),
    trailing: record(0, games && 1),
    comebacks: [],
    lost_leads: games
      ? [
          {
            game_id: "g",
            added_at: "2026-12-20T05:00:00Z",
            played_at: "2026-12-20T05:00:00Z",
            won: false,
            scored: 73,
            conceded: 74,
            margin: -1,
            ended_early: false,
          },
        ]
      : [],
  })),
  overtime: record(0, 0),
  ended_early_games: 1,
  conflict_games: 0,
  not_recorded_games: 2,
});
const report = (data: unknown) => () => ({
  names: { players: {}, builds: {} },
  data,
});

test("quarters show their sample, leads their record, and lost leads their game", async () => {
  open("/results", { "GET /squads/s/analytics/quarters": report(quarters(6)) });
  const table = await screen.findByRole("region", {
    name: "Points by quarter",
  });
  const last = within(table).getByRole("row", { name: /Q4/ });
  expect(last.textContent).toContain("−2.0");
  expect(last.textContent).toContain("6 games");
  expect(document.body.textContent).toContain(
    "Left out: 1 game that ended early, 2 games without quarter scores.",
  );
  const leads = screen.getByRole("region", { name: "Record by situation" });
  expect(
    within(leads).getByRole("row", { name: /Leading at half-time/ })
      .textContent,
  ).toContain("4–1");
  expect(leads.textContent).not.toContain("Tied"); // it never happened
  expect(screen.getAllByRole("link", { name: /12\/20\/26/ })).toHaveLength(2);
});

test("without quarter scores the page says so", async () => {
  open("/results", { "GET /squads/s/analytics/quarters": report(quarters(0)) });
  expect(
    await screen.findAllByText("No games with quarter scores yet."),
  ).toHaveLength(2);
});

test("a failure offers another try", async () => {
  open("/results", {
    "GET /squads/s/analytics/quarters": () => problem(500, { title: "Broken" }),
  });
  expect(
    (await screen.findAllByRole("button", { name: "Try again" })).length,
  ).toBeGreaterThan(0);
});
