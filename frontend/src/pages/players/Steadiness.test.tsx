import { screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";

import type { Consistency, Spread } from "../../api/analytics";
import { open, problem } from "../../test-server";

afterEach(() => vi.unstubAllGlobals());

const none: Spread = {
  sample_size: 0,
  reliability: "insufficient",
  low: null,
  median: null,
  high: null,
  lower_quartile: null,
  upper_quartile: null,
  big_games: null,
  poor_games: null,
};
const data: Consistency = {
  items: [
    {
      player_id: "2",
      points: { ...none, sample_size: 4, low: 6, median: 18, high: 30 },
      game_score: none,
    },
    {
      player_id: "1",
      points: {
        sample_size: 8,
        reliability: "low",
        low: 0,
        median: 18,
        high: 31,
        lower_quartile: 15.5,
        upper_quartile: 20,
        big_games: 2,
        poor_games: 0,
      },
      game_score: { ...none, sample_size: 1, low: -3, median: -3, high: -3 },
    },
  ],
};
const players = {
  "GET /players": () => ({ items: [] }),
};

test("a player's usual range shows its sample, and few games or none are named as such", async () => {
  open("/players?view=consistency", {
    ...players,
    "GET /squads/s/analytics/consistency": () => ({
      names: { players: { "1": "Ayo", "2": "Bea" }, builds: {} },
      data,
    }),
  });
  const points = await screen.findByRole("region", {
    name: "Consistency of Points",
  });
  const [, ayo, bea] = within(points).getAllByRole("row"); // by name
  expect(ayo?.textContent).toContain("15.5 to 20.0");
  expect(ayo?.textContent).toContain("0.0 to 31.0");
  expect(ayo?.textContent).toContain("2 of 8");
  expect(ayo?.textContent).toContain("0 of 8");
  expect(bea?.textContent).toContain("Too few games");
  expect(bea?.textContent).toMatch(/4$/);
  const scores = screen.getByRole("region", {
    name: "Consistency of Game Score",
  });
  expect(scores.textContent).toContain("−3.0 to −3.0");
  expect(
    within(scores).getByRole("row", { name: /Bea/ }).textContent,
  ).toContain("Not recorded");
});

test("no games and a failure are told apart", async () => {
  open("/players?view=consistency", {
    ...players,
    "GET /squads/s/analytics/consistency": () =>
      problem(500, { title: "Broken" }),
  });
  expect(await screen.findByRole("button", { name: "Try again" })).toBeTruthy();
});
