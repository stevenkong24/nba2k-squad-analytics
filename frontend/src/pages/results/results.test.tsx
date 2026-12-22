import { cleanup, fireEvent, screen, within } from "@testing-library/react";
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

const outcomes = (won: number, lost: number) => ({
  won: {
    record: record(won, won),
    metrics: { turnovers: m(won ? 8 : null, won), fg_pct: m(0.5, won) },
  },
  lost: {
    record: record(0, lost),
    metrics: { turnovers: m(lost ? 11 : null, lost), fg_pct: m(0.4, lost) },
  },
  difference:
    won >= 5 && lost >= 5 ? { turnovers: -3, fg_pct: 0.1 } : ({} as object),
  guest_games: 0,
  ended_early_games: 1,
});

/** What the page asks for, before the first game. */
const none = {
  "GET /squads/s/analytics/quarters": report(quarters(0)),
  "GET /squads/s/analytics/outcomes": report(outcomes(0, 0)),
};

test("wins stand beside losses, largest difference first once there are enough games", async () => {
  const page = async (won: number, lost: number) => {
    cleanup();
    open("/results", {
      ...none,
      "GET /squads/s/analytics/outcomes": report(outcomes(won, lost)),
    });
    const chart = await screen.findByRole("list", {
      name: "Per game in wins and losses",
    });
    return {
      lines: within(chart)
        .getAllByRole("listitem")
        .map((l) => l.textContent),
      table: screen.getByRole("region", {
        name: "All statistics in wins and losses",
        hidden: true,
      }),
    };
  };
  let { lines, table } = await page(5, 6);
  expect(lines[0]).toBe("Turnovers (less is better)In wins 8.0In losses 11.0");
  expect(screen.getByText(/^6 losses/)).toBeTruthy();
  expect(table.textContent).toContain("In losses (6 games)");
  expect(table.textContent).toContain("−3.0");
  expect(table.textContent).toContain("+10.0 points");
  expect(table.textContent).not.toContain("Points scored");
  expect(screen.getByText("1 game ended early.")).toBeTruthy();

  ({ lines } = await page(4, 4));
  expect(lines[0]).toContain("Assists"); // the fixed order
  expect(lines[0]).toContain("Not recorded");
  expect(screen.queryByTestId("won-assists")).toBeNull(); // never drawn as zero
  expect(
    parseFloat(screen.getByTestId("won-turnovers").style.left),
  ).toBeCloseTo(53.3, 1); // 8 on an axis from 0 to 15

  ({ lines, table } = await page(5, 0));
  expect(lines[1]).toContain("In losses No games yet");
  expect(table.textContent).not.toContain("Difference");
});

test("tabs keep the dates and show one part at a time", async () => {
  open("/results?from=2026-12-01&view=flow", none);
  const tabs = await screen.findByRole("navigation", { name: "Results" });
  const link = (name: string) => within(tabs).getByRole("link", { name });
  expect(link("Game flow").getAttribute("aria-current")).toBe("page");
  expect(link("Goals").getAttribute("href")).toContain(
    "?from=2026-12-01&view=goals",
  );
  expect(screen.queryByRole("heading", { name: "Wins and losses" })).toBeNull();
  fireEvent.click(link("What wins"));
  expect(
    await screen.findByRole("heading", { name: "Wins and losses" }),
  ).toBeTruthy();
  expect(screen.queryByRole("heading", { name: "By quarter" })).toBeNull();
});

test("quarters show their sample, leads their record, and lost leads their game", async () => {
  open("/results?view=flow", {
    ...none,
    "GET /squads/s/analytics/quarters": report(quarters(6)),
  });
  const table = await screen.findByRole("region", {
    name: "Points by quarter",
  });
  const last = within(table).getByRole("row", { name: /Q4/ });
  expect(last.textContent).toContain("−2.0");
  expect(screen.getByText("6 games")).toBeTruthy();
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
  open("/results?view=flow", none);
  expect(
    await screen.findAllByText("No games with quarter scores yet."),
  ).toHaveLength(2);
  fireEvent.click(screen.getByRole("link", { name: "What wins" }));
  expect(await screen.findByText("No games yet.")).toBeTruthy();
});

test("a failure offers another try", async () => {
  open("/results?view=flow", {
    ...none,
    "GET /squads/s/analytics/quarters": () => problem(500, { title: "Broken" }),
  });
  expect(
    (await screen.findAllByRole("button", { name: "Try again" })).length,
  ).toBeGreaterThan(0);
});

test("close games show the record and the chosen metric of each player", async () => {
  const split = (close: number, difference: object) => ({
    close: { record: record(1, 2), metrics: { points: m(close, 2) } },
    other: { record: record(3, 6), metrics: { points: m(15, 6) } },
    difference,
  });
  open("/results?view=flow", {
    ...none,
    "GET /squads/s/analytics/closeness": () => ({
      names: { players: { "1": "Ayo" }, builds: {} },
      data: {
        limit: 5,
        team: split(0, {}),
        players: [{ player_id: "1", ...split(22, {}) }],
        ended_early_games: 1,
      },
    }),
  });
  const players = await screen.findByRole("region", {
    name: "Players in close games",
  });
  expect(players.textContent).toContain("22.0");
  expect(players.textContent).not.toContain("Difference");
  expect(
    screen.getByRole("region", { name: "Record in close games" }).textContent,
  ).toContain("1–1");
  expect(
    screen.getByRole("combobox", { name: "Compare players by" }),
  ).toBeTruthy();
  expect(screen.getByText("Left out: 1 game that ended early.")).toBeTruthy();
});

test("the games of a session stand in order with the chosen player metric", async () => {
  const place = (n: number, points: number) => ({
    place: n,
    team: { record: record(1, 2), metrics: {} },
    players: [
      {
        player_id: "1",
        record: record(1, 2),
        metrics: { points: m(points, 2) },
      },
    ],
  });
  open("/results?view=flow", {
    ...none,
    "GET /squads/s/analytics/session_order": () => ({
      names: { players: { "1": "Ayo", "2": "Bea" }, builds: {} },
      data: {
        items: [
          place(1, 20),
          {
            ...place(4, 12),
            players: [
              ...place(4, 12).players,
              {
                player_id: "2",
                record: record(0, 1),
                metrics: { points: m(3, 1) },
              },
            ],
          },
        ],
        undated_games: 1,
      },
    }),
  });
  const table = await screen.findByRole("region", {
    name: "Players by game of the session",
  });
  expect(table.textContent).toContain("Fourth and later");
  expect(within(table).getByRole("row", { name: /Ayo/ }).textContent).toContain(
    "12.0",
  );
  expect(within(table).getByRole("row", { name: /Bea/ }).textContent).toContain(
    "Didn't play",
  );
  expect(screen.getByText("Left out: 1 game without a date.")).toBeTruthy();
});

test("balanced and top-heavy games stand side by side with their margin", async () => {
  open("/results", {
    ...none,
    "GET /squads/s/analytics/balance": report({
      limit: 0.4,
      balanced: { record: record(4, 5), metrics: { margin: m(9, 5) } },
      top_heavy: { record: record(0, 0), metrics: { margin: m(null, 0) } },
      left_out_games: 2,
    }),
  });
  const table = await screen.findByRole("region", {
    name: "Results by scoring balance",
  });
  const row = within(table).getByRole("row", { name: /Balanced/ });
  expect(row.textContent).toContain("4–1");
  expect(row.textContent).toContain("+9.0");
  expect(
    within(table).getByRole("row", { name: /Top-heavy/ }).textContent,
  ).toContain("No games yet");
  expect(screen.getByText(/40.0% or more/)).toBeTruthy();
  expect(screen.getByText(/^Left out: 2 games/)).toBeTruthy();
});
