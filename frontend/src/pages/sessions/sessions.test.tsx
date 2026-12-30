import { fireEvent, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";

import type { GameLine, SessionDetail } from "../../api/analytics";
import type { Metric, Stats } from "../../api/client";
import { open, problem } from "../../test-server";

afterEach(() => vi.unstubAllGlobals());

const session = {
  id: "g1",
  start: "2026-12-20T15:00:00Z",
  end: "2026-12-20T17:00:00Z",
  games: 2,
  wins: 1,
  losses: 1,
};
const m = (value: number | null): Metric => ({
  value,
  sample_size: value === null ? 0 : 2,
  reliability: "insufficient",
  estimate: false,
  unavailable_reason: value === null ? "not_recorded" : null,
});
const stats: Stats = {
  pts: 40,
  reb: null,
  ast: 9,
  stl: 1,
  blk: 0,
  tov: 3,
  pf: 1,
  fgm: 5,
  fga: 10,
  tpm: 1,
  tpa: 4,
  ftm: 0,
  fta: 0,
};
const result = (id: string, won: boolean) => ({
  game_id: id,
  added_at: session.start,
  played_at: session.start,
  won,
  scored: won ? 60 : 50,
  conceded: 55,
  margin: won ? 5 : -5,
  ended_early: false,
});
const entry = {
  place: 1,
  game_id: "g1",
  player_id: "1",
  build_id: "b1",
  value: 21.4,
};
const line: GameLine = {
  ...result("g1", true),
  player_id: "1",
  build_id: "b1",
  position_played: "PG",
  left_early: null,
  line: stats,
  game_score: 21.4,
  two_pm: 4,
  two_pa: 6,
  two_pct: 0.66,
  three_pct: 0.25,
  ft_pct: null,
  matchup: "unavailable",
  opponent_position: null,
  opponent: null,
  matchup_plus_minus: null,
  milestones: ["40_points"],
};
const detail: SessionDetail = {
  ...session,
  results: [result("g1", true), result("g2", false)],
  players: [
    {
      player_id: "1",
      games: 2,
      totals: stats,
      metrics: { points: m(20), rebounds: m(4), fg_pct: m(0.5) },
    },
  ],
  lines: [line],
  best: [entry],
  worst: [],
  awards: [
    {
      key: "matchup",
      winners: [{ player_id: "1", value: 7, games: 2, assumed_games: 1 }],
    },
  ],
  records: [{ ...entry, place: 2, key: "points", kind: "fame", value: 40 }],
  lineups: [
    {
      id: "l",
      members: [{ player_id: "1", build_id: "b1", position: "PG" }],
      games: 2,
      wins: 1,
    },
  ],
};
const report = (data: unknown) => () => ({
  names: {
    players: { "1": "Ayo" },
    builds: {
      b1: {
        player_id: "1",
        nickname: "Sniper",
        position: "PG",
        archived: false,
      },
    },
  },
  data,
});

test("sessions link to their recap and count undated games", async () => {
  open("/sessions", {
    "GET /squads/s/analytics/sessions": report({
      items: [session],
      undated_games: 1,
    }),
  });
  const link = await screen.findByRole("link", { name: /December 20, 2026/ });
  expect(link.getAttribute("href")).toBe("/squads/s/sessions/g1");
  expect(
    screen.getByRole("region", { name: "Sessions" }).textContent,
  ).toContain("1–1");
  expect(screen.getByText(/1 game without a date is in no/)).toBeTruthy();
});

test("a recap shows totals, the best line, records and lineups", async () => {
  open("/sessions/g1", {
    "GET /squads/s/analytics/sessions/g1": report(detail),
  });
  const players = await screen.findByRole("region", {
    name: "Averages in this session",
  });
  const ayo = within(players).getByRole("row", { name: /Ayo/ });
  expect(ayo.textContent).toContain("40 in total");
  expect(ayo.textContent).toContain("4.0"); // the average of the games that have it, without a total
  expect(ayo.textContent?.match(/in total/g)).toHaveLength(1);
  expect(screen.getByText("Game Score 21.4")).toBeTruthy();
  expect(
    screen.getByText("+7.0 a game in 2 games, 1 of them assumed"),
  ).toBeTruthy();
  expect(screen.queryByText("Worst")).toBeNull();
  expect(screen.getByRole("region", { name: "Records" }).textContent).toContain(
    "PointsFame2nd: 40, Ayo",
  );
  expect(screen.getByRole("link", { name: "PG Ayo (Sniper)" })).toBeTruthy();
  expect(screen.getByText("40 points")).toBeTruthy();
});

test("no sessions, and one that does not exist", async () => {
  open("/sessions", {
    "GET /squads/s/analytics/sessions": report({ items: [], undated_games: 0 }),
  });
  expect(await screen.findByText("No sessions yet.")).toBeTruthy();
  open("/sessions/x", {
    "GET /squads/s/analytics/sessions/x": () =>
      problem(404, { type: "not_found", title: "No such session" }),
  });
  expect(await screen.findByText(/No such session/)).toBeTruthy();
});

const recapPath = "/squads/s/analytics/sessions/g1/recap";
const openRecap = async (answers: Record<string, () => unknown>) => {
  const sent = open("/sessions/g1", {
    "GET /squads/s/analytics/sessions/g1": report(detail),
    ...answers,
  });
  fireEvent.click(
    await screen.findByRole("button", { name: "Post to Discord" }),
  );
  return sent;
};

test("a recap is posted as it was shown", async () => {
  const sent = await openRecap({
    [`GET ${recapPath}`]: () => ({ text: "Friday: 1–1", ready: true }),
    [`POST ${recapPath}`]: () => new Response(null, { status: 204 }),
  });
  expect(await screen.findByText("Friday: 1–1")).toBeTruthy();
  expect(sent.some((s) => s.request.startsWith("POST"))).toBe(false);
  fireEvent.click(screen.getByRole("button", { name: "Post" }));
  expect(await screen.findByText("The recap is in Discord.")).toBeTruthy();
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(sent.filter((s) => s.request.startsWith("POST"))).toEqual([
    { request: `POST ${recapPath}`, body: { text: "Friday: 1–1" } },
  ]);
});

test("a recap that changed is shown again, and a failure is explained", async () => {
  let text = "Old";
  let answer = () => {
    text = "New";
    return problem(409, {
      type: "revision_conflict",
      title: "The recap has changed",
    });
  };
  await openRecap({
    [`GET ${recapPath}`]: () => ({ text, ready: true }),
    [`POST ${recapPath}`]: () => answer(),
  });
  await screen.findByText("Old");
  fireEvent.click(screen.getByRole("button", { name: "Post" }));
  expect(await screen.findByText("New")).toBeTruthy();
  expect(await screen.findByText("The recap has changed")).toBeTruthy();
  answer = () =>
    problem(502, { type: "discord_failed", title: "It may have arrived" });
  fireEvent.click(screen.getByRole("button", { name: "Post" }));
  expect(await screen.findByText("It may have arrived")).toBeTruthy();
  expect(screen.queryByText("The recap is in Discord.")).toBeNull();
});

test("without a webhook the recap explains how to set one up", async () => {
  await openRecap({
    [`GET ${recapPath}`]: () => ({ text: "Friday: 1–1", ready: false }),
  });
  expect(await screen.findByText(/DISCORD_WEBHOOK_URL/)).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Post" })).toBeNull();
});

test("a recap that does not load can be tried again", async () => {
  await openRecap({
    [`GET ${recapPath}`]: () =>
      problem(404, { type: "not_found", title: "No such session" }),
  });
  expect(await screen.findByText("No such session")).toBeTruthy();
  expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy();
});
