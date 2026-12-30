import { fireEvent, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { GameLine, Wrapped } from "../../api/analytics";
import { open, problem } from "../../test-server";

const end = Date.parse("2027-01-15T16:00:00Z");
beforeEach(() => vi.useFakeTimers({ toFake: ["Date"], now: end }));
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const game = (id: string, scored: number, conceded: number) => ({
  game_id: id,
  added_at: "2026-12-20T15:00:00Z",
  played_at: "2026-12-20T15:00:00Z",
  won: scored > conceded,
  scored,
  conceded,
  margin: scored - conceded,
  ended_early: false,
});
const line = (pts: number, score: number): GameLine => ({
  ...game("g1", 70, 50),
  player_id: "1",
  build_id: "b1",
  position_played: "PG",
  left_early: null,
  line: {
    ...{ pts, reb: 1, ast: 7, stl: 0, blk: 0, tov: 2, pf: 0 },
    ...{ fgm: 5, fga: 10, tpm: 0, tpa: 0, ftm: 0, fta: 0 },
  },
  game_score: score,
  two_pm: 5,
  two_pa: 10,
  two_pct: 0.5,
  three_pct: null,
  ft_pct: null,
  matchup: "unavailable",
  opponent_position: null,
  opponent: null,
  matchup_plus_minus: null,
  milestones: [],
});
const title = { player_id: "1", key: "assists", value: 8, average: 4.8 };
const wrapped: Wrapped = {
  end: "2027-01-15T16:00:00Z",
  undated_games: 1,
  squad: {
    games: 6,
    wins: 4,
    losses: 2,
    sessions: 1,
    biggest_win: [game("g1", 70, 50), game("g2", 75, 55)],
    heaviest_loss: [game("g3", 40, 60)],
    points: [
      { player_id: "1", total: 114, missing_games: 0 },
      { player_id: "2", total: 50, missing_games: 1 },
    ],
    total_points: 164,
    best_sessions: [],
    comebacks: [{ ...game("g4", 55, 50), deficit: 12, after: 2 }],
    lineups: [],
    awards: [],
    titles: [title],
  },
  players: [
    {
      player_id: "1",
      games: 6,
      wins: 4,
      losses: 2,
      totals: [
        {
          key: "points",
          total: 114,
          missing_games: 0,
          next: 250,
          remaining: 136,
        },
        {
          key: "rebounds",
          total: null,
          missing_games: 6,
          next: 100,
          remaining: 100,
        },
      ],
      best: [line(30, 25.5)],
      worst: [],
      builds: [{ build_id: "b1", games: 5, wins: 4 }],
      averages: {},
      records: [{ key: "points", value: 30, shared: true }],
      title,
    },
  ],
};
const answers = (data: Wrapped = wrapped) => ({
  "GET /squads/s/analytics/wrapped": () => ({
    names: {
      players: { "1": "Ayo", "2": "Bea" },
      builds: {
        b1: {
          player_id: "1",
          nickname: "Sniper build",
          position: "PG",
          archived: false,
        },
      },
    },
    data,
  }),
});
const next = () =>
  fireEvent.click(screen.getByRole("button", { name: "Next" }));
const card = () =>
  screen.getByRole("region", { name: "Story" }).textContent ?? "";

test("the squad's story moves by button, key and swipe, and never past its ends", async () => {
  open("/wrapped", answers());
  expect(await screen.findByText("6 games")).toBeTruthy();
  expect(screen.getByText(/1 game without a date is left out/)).toBeTruthy();
  expect(card()).toContain("Card 1 of 6");
  fireEvent.keyDown(window, { key: "ArrowLeft" });
  expect(card()).toContain("Card 1 of 6");
  next();
  expect(card()).toContain("164");
  expect(card()).toContain("Beaat least 50"); // one game lacks the value
  fireEvent.keyDown(window, { key: "ArrowRight" });
  expect(card()).toContain("+20"); // shared, so no single score
  const story = screen.getByRole("region", { name: "Story" });
  const swipe = (from: number, to: number, down = 0) => {
    fireEvent.touchStart(story, { touches: [{ clientX: from, clientY: 0 }] });
    fireEvent.touchEnd(story, {
      changedTouches: [{ clientX: to, clientY: down }],
    });
  };
  swipe(200, 100);
  expect(card()).toContain("40–60");
  swipe(200, 100, 300); // scrolling
  expect(card()).toContain("40–60");
  swipe(200, 100);
  expect(card()).toContain("12 down");
  expect(card()).toContain("after the first half");
  next();
  const link = screen.getByRole("link", { name: "Ayo, Floor General" });
  expect(link.getAttribute("href")).toBe("/squads/s/wrapped/1");
  fireEvent.click(screen.getByRole("button", { name: "Start again" }));
  expect(card()).toContain("Card 1 of 6");
});

test("a player's story leaves out what is not known", async () => {
  open("/wrapped/1", answers());
  expect(
    await screen.findByRole("heading", { name: /^Ayo: the season/ }),
  ).toBeTruthy();
  expect(card()).toContain("Card 1 of 5"); // no averages and no game to forget
  expect(card()).toContain("114 points");
  expect(card()).not.toContain("rebound");
  next();
  expect(card()).toContain("30 points");
  expect(card()).toContain("1 rebound, 7 assists");
  next();
  expect(card()).toContain("5 games, 4–1");
  next();
  expect(card()).toContain("1 record");
  expect(card()).toContain("Points: 30 (shared)");
  next();
  expect(card()).toContain("Floor General");
  expect(card()).toContain("8.0 assists a game");
});

test("no games, no story of this player, and a failure", async () => {
  open(
    "/wrapped",
    answers({
      ...wrapped,
      squad: { ...wrapped.squad, games: 0 },
      players: [],
    }),
  );
  expect(await screen.findByText("No story yet")).toBeTruthy();
  open("/wrapped/2", answers());
  expect(await screen.findByText("The squad's story")).toBeTruthy();
  open("/wrapped", {
    "GET /squads/s/analytics/wrapped": () =>
      problem(500, { type: "internal", title: "Something went wrong" }),
  });
  expect(await screen.findByText("Something went wrong")).toBeTruthy();
});

test("nothing is told before the season ends", async () => {
  vi.setSystemTime(end - 1);
  open("/wrapped", answers());
  expect(await screen.findByText(/opens when the season ends/)).toBeTruthy();
  expect(screen.queryByText("6 games")).toBeNull();
});
