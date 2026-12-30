import { fireEvent, screen, within } from "@testing-library/react";
import { expect, test, vi } from "vitest";

import type { Point } from "../api/analytics";
import type { Metric } from "../api/client";
import { spread } from "../components/PlayersChart";
import { scale } from "../components/TrendChart";
import {
  buildMetrics,
  playerMetrics,
  teamMetrics,
  defenceMetrics,
} from "../metrics";
import { open, problem } from "../test-server";
import { best, differs } from "./compare/ComparePage";

const m = (value: number | null, games = 12): Metric => ({
  value,
  sample_size: value === null ? 0 : games,
  reliability: value === null || games < 5 ? "insufficient" : "low",
  estimate: false,
  unavailable_reason: value === null ? "not_recorded" : null,
});
const all = (keys: string[], value: number | null, games?: number) =>
  Object.fromEntries(keys.map((k) => [k, m(value, games)]));
const record = (wins: number, games: number) => ({
  games,
  wins,
  losses: games - wins,
  win_rate: m(games ? wins / games : null, games),
  adjusted_win_rate: games ? 0.55 : null,
  interval: games ? { low: 0.3, high: 0.8 } : null,
});
const entry = (
  id: string,
  rank: number | null,
  wins: number,
  games: number,
  keys = playerMetrics,
) => ({
  id,
  rank,
  record: record(wins, games),
  metrics: all(keys, 0.5, games),
});
const names = {
  players: { "1": "Ayo", "2": "Bea" },
  builds: {
    b1: { player_id: "1", nickname: "Sniper", position: "SG", archived: false },
    b2: { player_id: "2", nickname: "Lock", position: "C", archived: false },
  },
};
const members = [
  { player_id: "1", build_id: "b1", position: "PG" },
  { player_id: "2", build_id: "b2", position: "C" },
];
const lineup = (id: string, rank: number | null, games: number) => ({
  ...entry(id, rank, games - 1, games, teamMetrics),
  members,
  guest_games: 0,
  ended_early_games: 0,
});
const report = (data: unknown) => () => ({
  names,
  data,
  data_revision: 1,
  computed_at: "",
});
const point = (i: number, value: number | null): Point => ({
  game_id: `g${i}`,
  start: `2027-01-0${i + 1}T12:00:00Z`,
  metric: m(value, 1),
  rolling: m(value, i + 1),
});
const trend = (values: (number | null)[]) =>
  report({ points: values.map((v, i) => point(i, v)) });
const base = "GET /squads/s/analytics/";
const result = {
  game_id: "g",
  added_at: "2027-01-01T12:00:00Z",
  played_at: null,
  won: true,
  scored: 60,
  conceded: 50,
  margin: 10,
  ended_early: false,
};
const coverage = {
  confirmed: 2,
  assumed: 5,
  unavailable: 1,
  several_opponents: 0,
};
const person = (games: number) => ({
  record: record(games, games),
  metrics: {
    ...all(buildMetrics, games ? 12 : null, games),
    usage_proxy: { ...m(0.3, games), estimate: true },
  },
  positions: [
    {
      position: "C",
      out_of_position_games: 2,
      record: record(1, 3),
      metrics: all(playerMetrics, 4, 3),
    },
  ],
  builds: [entry("b1", null, 1, 3)],
  matchups: coverage,
  left_early: { graded_out: 0, fouled_out: 0 },
  compatibility: [{ build_id: "b2", rank: null, record: record(1, 3) }],
});
const LINE = {
  pts: 25,
  reb: 4,
  ast: 7,
  stl: 1,
  blk: 0,
  tov: 3,
  pf: 2,
  fgm: 9,
  fga: 20,
  tpm: 3,
  tpa: 8,
  ftm: 4,
  fta: 5,
};
const text = () => document.body.textContent ?? "";
const tab = (page: string, name: string) =>
  fireEvent.click(
    within(screen.getByRole("navigation", { name: page })).getByRole("link", {
      name,
    }),
  );

test("an axis has round steps and always includes zero", () => {
  expect(scale([0.42, 0.61])).toEqual([0, 0.2, 0.4, 0.6000000000000001, 0.8]);
  expect(scale([-13, 9])).toEqual([-20, -10, 0, 10]);
  expect(scale([0])[0]).toBe(0);
  expect(scale([0]).length).toBeGreaterThan(1);
});

const overview = (games: number, recent_change = {}) => ({
  recent_change,
  record: record(Math.ceil(games / 2), games),
  metrics: all(teamMetrics, 3, games),
  form: games ? [result] : [],
  streak: games ? { won: true, games: 2 } : null,
  guest_games: 0,
  ended_early_games: 0,
  conflict_game_ids: ["g"],
});

const rated = (id: string, rank: number | null, games: number) => ({
  id,
  position: "SG",
  rank,
  position_rank: rank,
  position_total: 2,
  record: record(1, games),
  matchups: coverage,
  left_early: { graded_out: 0, fouled_out: 0 },
  rating: {
    overall: 56.2,
    available_weight: 1,
    missing: ["defence"],
    components: [
      ["game_score", 0.6, 23.4],
      ["defence", 0.2, null],
      ["win_rate", 0.1, 0.5],
      ["margin", 0.1, 4],
    ].map(([key, weight, value]) => ({
      key,
      weight,
      value,
      games,
      score: value === null ? null : 61,
    })),
  },
});

test("each player's builds are together, and one with few games says what is missing instead of a rating", async () => {
  const other = { ...build, id: "b3", nickname: "Fresh" };
  open("/builds", {
    "GET /players/1/builds": () => ({ items: [other, build], total: 2 }),
    "GET /players/2/builds": () => ({
      items: [{ ...build, id: "b2", player_id: "2", nickname: "Lock" }],
      total: 1,
    }),
    [`${base}ratings`]: report({
      items: [rated("b1", 1, 6), rated("b2", null, 3)],
    }),
    [`${base}trends`]: trend([12, null, 20]),
  });
  const mine = await screen.findByRole("region", { name: "Builds of Ayo" });
  const rows = within(mine)
    .getAllByRole("row")
    .map((r) => r.textContent);
  expect(rows[1]).toContain("56.2");
  expect(rows[1]).toContain("1–5");
  expect(rows[2]).toContain("Fresh"); // no games, so last
  expect(rows[2]).toContain("No games yet");
  const theirs = screen.getByRole("region", { name: "Builds of Bea" });
  expect(theirs.textContent).toContain("Needs 2 more games");
  expect(theirs.textContent).not.toContain("56.2");
  expect(await screen.findAllByTestId("small-line")).toHaveLength(2);
});

test("a build's rating shows its parts, and one with few games has no rank", async () => {
  open("/builds?view=rating", {
    "GET /players/1/builds": () => ({ items: [build], total: 1 }),
    "GET /players/2/builds": () => ({ items: [], total: 0 }),
    [`${base}ratings`]: report({
      items: [rated("b1", 1, 6), rated("b2", null, 3)],
    }),
  });
  const ranked = await screen.findByRole("region", { name: "Rated builds" });
  expect(ranked.textContent).toContain("Game Score (60%)");
  expect(ranked.textContent).toContain("1 of 2 SG");
  expect(ranked.textContent).toContain("23.4Scores 61.0");
  expect(ranked.textContent).toContain("Not recorded");
  const rest = screen.getByRole("region", { name: "Builds without a rank" });
  expect(rest.textContent).toContain("Lock");
  expect(rest.textContent).not.toContain("Rank");
});

test("a new squad sees its next step instead of charts", async () => {
  open("", { [`${base}overview`]: report(overview(0)) });
  expect(await screen.findByText("Add your first game")).toBeTruthy();
  expect(text()).not.toContain("Trend");
  // The court is there, but nobody is placed on it before a game.
  expect(text()).toContain("Your players");
  expect(screen.queryByRole("list", { name: /on the court/ })).toBeNull();
});

test("a lineup stands on the court from its first game, without a rank", async () => {
  open("", {
    [`${base}overview`]: report(overview(1)),
    [`${base}lineups`]: report({ items: [lineup("l1", null, 1)], total: 1 }),
    [`${base}trends`]: trend([3]),
  });
  const court = await screen.findByRole("list", { name: /on the court/ });
  expect(court.textContent).toContain("Sniper");
  expect(screen.getByText(/Won \d of 1 game/)).toBeTruthy();
  expect(text()).toContain("Too few games to rank");
  expect(text()).toContain("9 games more until");
});

test("the overview ranks nobody before five games, and a failed part leaves the rest", async () => {
  open("", {
    [`${base}overview`]: report(overview(3)),
    [`${base}players`]: report({
      items: [entry("1", null, 2, 3), entry("2", null, 0, 0)],
      total: 2,
    }),
    [`${base}ratings`]: () => problem(500, { title: "Trouble", errors: [] }),
    [`${base}lineups`]: report({ items: [], total: 0 }),
    [`${base}trends`]: () => problem(500, { title: "No line", errors: [] }),
    "GET /squads/s/ingestions": () => ({ items: [], total: 2 }),
  });
  const players = await screen.findByRole("region", {
    name: "Players by Game Score",
  });
  expect(players.textContent).toContain("Too few games to rank");
  expect(players.textContent).not.toContain("Bea"); // has not played
  expect(await screen.findByText(/No lineup has a game yet/)).toBeTruthy();
  const alerts = await screen.findAllByRole("alert");
  expect(alerts.map((a) => a.textContent).join()).toContain("Trouble");
  expect(alerts).toHaveLength(1);
  expect(await screen.findAllByText("The line didn't load.")).toHaveLength(5);
  expect(await screen.findByText(/2 screenshots wait/)).toBeTruthy();
  expect(await screen.findByText(/Automatic goals start at 5/)).toBeTruthy();
  expect(text()).toContain("3 games, +3.0 points a game. Won the last 2.");
  expect(text()).toContain("7 games more until");
  expect(text()).not.toMatch(/better|worse|Too few games to compare/);
  expect(text()).toContain("don't add up");
});

test("the change needs five games on both sides, and fewer points conceded is better", async () => {
  open("", {
    [`${base}overview`]: report(
      overview(12, {
        points_scored: -4,
        points_conceded: -3,
        efg_pct: 0.0004,
      }),
    ),
    [`${base}lineups`]: report({ items: [], total: 0 }),
    [`${base}trends`]: trend([3, null, 4, 5]),
  });
  const tile = async (name: string) =>
    (await screen.findByRole("link", { name })).closest("div")?.textContent;
  expect(await tile("Points scored")).toContain("−4.0, worse");
  expect(await tile("Points conceded")).toContain("−3.0, better");
  expect(await tile("Effective field goals")).toContain("No change");
  expect(await tile("Rebound margin")).toContain("Too few games to compare");
  const line = (await screen.findAllByTestId("small-line"))[0];
  expect(line?.getAttribute("d")?.match(/M/g)).toHaveLength(2); // broken at the gap
});

test("a full overview has players, builds, goals, and a dropdown that changes the lineup", async () => {
  const rated = (id: string, rank: number | null) => ({
    id,
    rank,
    record: record(rank ? 8 : 1, rank ? 12 : 2),
    rating: { overall: 56.2, components: [] },
  });
  const goal = (id: string, automatic: boolean) => ({
    id,
    automatic,
    metric: "assists",
    direction: "at_least",
    target: 20,
    when_met: record(5, 5),
    when_missed: record(0, 5),
    last: [
      { ...result, value: 22, met: true },
      { ...result, game_id: "g2", value: null, met: null },
    ],
  });
  open("", {
    [`${base}overview`]: report(overview(12)),
    [`${base}players`]: report({ items: [entry("1", 1, 8, 12)], total: 1 }),
    [`${base}ratings`]: report({ items: [rated("b1", 1), rated("b2", null)] }),
    [`${base}goals`]: report({
      items: ["a", "b", "c", "d"].map((id) => goal(id, id !== "a")),
      needed: 5,
      wins: 6,
      losses: 6,
    }),
    [`${base}lineups`]: report({
      items: [
        lineup("l1", 1, 5),
        { ...lineup("l2", 2, 9), members: members.slice(0, 1) },
      ],
      total: 2,
    }),
    [`${base}trends`]: trend([3, 4]),
  });
  const court = () => screen.findByRole("list", { name: /on the court/ });
  expect((await court()).textContent).not.toContain("Lock"); // the most used one first
  fireEvent.change(screen.getByRole("combobox", { name: "Lineup" }), {
    target: { value: "l1" },
  });
  expect((await court()).textContent).toContain("Lock");
  expect(
    screen.getByRole("link", { name: "Open this lineup" }).getAttribute("href"),
  ).toBe("/squads/s/lineups/l1");
  const builds = await screen.findByRole("region", { name: "Best builds" });
  expect(builds.textContent).toContain("8–4");
  expect(builds.textContent).not.toContain("Lock");
  expect(text()).toContain("1 build has fewer than 5 games");
  expect(await screen.findAllByText(/5–0 when you do/)).toHaveLength(3);
  const games = screen.getAllByRole("list", { name: "Last games" })[0];
  expect(games?.textContent).toBe("Not recordedMet"); // newest last
  expect(
    screen.getByRole("link", { name: "Points scored" }).getAttribute("href"),
  ).toBe("/squads/s/results?view=averages&metric=points_scored");
});

test("every team average is on Results, with the trend that the overview leads to", async () => {
  open("/results?view=averages&metric=points_scored", {
    [`${base}overview`]: report(overview(12)),
    [`${base}trends`]: trend([3, 4]),
  });
  expect(
    await screen.findByRole("heading", { name: "Trend: Points scored" }),
  ).toBeTruthy();
  const margin = await screen.findByRole("link", { name: "Scoring margin" });
  expect(margin.getAttribute("href")).toContain("metric=margin#trend");
  expect(margin.closest("dl")?.querySelectorAll("dt")).toHaveLength(
    teamMetrics.length,
  );
});

test("a trend breaks its line at a gap, speaks to the keyboard and has a table", async () => {
  open("/players/1?metric=points", {
    [`${base}players/1`]: report(person(5)),
    [`${base}players/1/teammates`]: report({ items: [] }),
    [`${base}trends`]: trend([10, 20, null, 15, 5]),
    "GET /squads/s/games": () => ({ items: [], total: 0 }),
  });
  const line = await screen.findByTestId("line");
  expect(line.getAttribute("d")?.match(/M/g)).toHaveLength(2);
  const slider = screen.getByRole("slider", { name: "Points over time" });
  expect(slider.getAttribute("aria-valuetext")).toContain("5.0, 5 games");
  fireEvent.change(slider, { target: { value: "2" } });
  expect(slider.getAttribute("aria-valuetext")).toContain("no value");
  const table = screen.getByRole("region", {
    name: "Points over time",
    hidden: true,
  });
  expect(within(table).getAllByText("Not recorded")).toHaveLength(2);
});

test("names at the end of lines keep their order and never cover each other", () => {
  expect(spread([50, 20], 10)).toEqual([50, 20]);
  expect(spread([50, 50, 48], 10)).toEqual([58, 68, 48]);
  expect(spread([99, 100, 10], 10)).toEqual([90, 100, 10]); // stays inside
});

const squadPlayers = {
  "GET /players": () => ({
    items: ["1", "2"].map((id) => ({
      id,
      display_name: names.players[id as "1"],
      gamertags: [],
      archived_at: null,
    })),
  }),
};

/** Answers a trend by the player in its address. */
const trendsOf = (points: Record<string, Point[] | Response>) => {
  const answer = globalThis.fetch;
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    const id = url.includes("/trends?")
      ? new URL(url, "http://x").searchParams.get("id")
      : null;
    const found = id && points[id];
    if (!found) return answer(url, init);
    return Promise.resolve(
      found instanceof Response
        ? found
        : Response.json(report({ points: found })()),
    );
  });
};

test("everybody's trend is in one chart, matched by game", async () => {
  open("/players?view=trends", squadPlayers);
  trendsOf({
    "1": [point(0, 10), point(1, 12), point(2, 14)],
    "2": [point(0, 20), point(2, 22)], // did not play the second game
  });
  const slider = await screen.findByRole("slider", {
    name: "Game Score of each player over time",
  });
  const lines = screen.getAllByTestId("line");
  expect(lines).toHaveLength(2);
  expect(lines[0]?.getAttribute("d")?.match(/M/g)).toHaveLength(1);
  expect(lines[1]?.getAttribute("d")?.match(/M/g)).toHaveLength(2);
  expect(lines[0]?.getAttribute("stroke-dasharray")).not.toBe(
    lines[1]?.getAttribute("stroke-dasharray"),
  );
  expect(slider.getAttribute("aria-valuetext")).toContain("Ayo 14.0, Bea 22.0");
  fireEvent.change(slider, { target: { value: "1" } });
  expect(slider.getAttribute("aria-valuetext")).toContain(
    "Ayo 12.0, Bea no value",
  );
  const table = screen.getByRole("region", {
    name: "Game Score of each player over time",
    hidden: true,
  });
  expect(within(table).getAllByRole("row", { hidden: true })).toHaveLength(4);
  expect(within(table).getByText("Did not play")).toBeTruthy();
});

test("a player whose trend fails leaves the others in the chart", async () => {
  open("/players?view=trends", squadPlayers);
  trendsOf({
    "1": [point(0, 10)],
    "2": problem(500, { type: "internal", title: "Trouble", errors: [] }),
  });
  expect((await screen.findByRole("alert")).textContent).toContain(
    "Bea's line didn't load",
  );
  expect(screen.getAllByTestId("line")).toHaveLength(1);
});

test("a chart of all players without games says so", async () => {
  open("/players?view=trends", {
    ...squadPlayers,
    [`${base}trends`]: trend([]),
  });
  expect(
    await screen.findByText("No games yet, so there is nothing to draw."),
  ).toBeTruthy();
});

test("one point and no points are both drawn honestly", async () => {
  open("/players/1", {
    [`${base}players/1`]: report(person(5)),
    [`${base}players/1/teammates`]: report({ items: [] }),
    [`${base}trends`]: trend([10]),
    "GET /squads/s/games": () => ({ items: [], total: 0 }),
  });
  expect((await screen.findByTestId("line")).getAttribute("d")).toMatch(
    /^M50.00 [\d.]+$/,
  );
});

test("a profile labels estimates, samples and play out of position", async () => {
  open("/players/1", {
    [`${base}players/1`]: report({
      ...person(5),
      left_early: { graded_out: 2, fouled_out: 0 },
    }),
    [`${base}players/1/teammates`]: report({
      items: [
        {
          id: "2",
          with: entry("2", null, 2, 3),
          without: entry("2", null, 1, 2),
          difference: {},
        },
      ],
    }),
    [`${base}trends`]: trend([null]),
    "GET /squads/s/games": () => ({ items: [], total: 0 }),
  });
  expect(await screen.findByRole("heading", { name: "Ayo" })).toBeTruthy();
  expect(text()).toContain("(est.)");
  expect(screen.getByText("Graded out 2")).toBeTruthy();
  expect(text()).toContain("2 confirmed, 5 assumed");
  expect(
    await screen.findByText(/was not recorded in these games/),
  ).toBeTruthy();
  tab("Ayo", "Builds and positions");
  expect(text()).toContain("2 of 3 games");
  expect(text()).not.toContain("Career averages");
  tab("Ayo", "Teammates");
  expect(await screen.findAllByText("Too few games to compare")).toHaveLength(
    2,
  );
  fireEvent.change(screen.getByRole("combobox", { name: "Metric" }), {
    target: { value: "assists" },
  });
  expect(screen.getByText("Assists with")).toBeTruthy();
  tab("Ayo", "Latest games");
  expect(
    await screen.findByRole("region", { name: "Latest games" }),
  ).toBeTruthy();
  expect(screen.queryByRole("group", { name: "Dates played" })).toBeNull(); // they don't limit it
  expect(
    screen.getByRole("link", { name: "Averages" }).getAttribute("href"),
  ).toContain("metric=assists");
});

test("a player without games is told what to do", async () => {
  open("/players/1", { [`${base}players/1`]: report(person(0)) });
  expect(await screen.findByText(/No games yet/)).toBeTruthy();
  expect(screen.getByRole("link", { name: /Add a game/ })).toBeTruthy();
});

const build = {
  id: "b1",
  player_id: "1",
  edition: "nba2k27",
  nickname: "Sniper",
  position: "SG",
  height_in: 79,
  weight_lb: null,
  wingspan_in: null,
  overall: 99,
  attributes: { steal: 80 },
  archived_at: null,
};
const attributes = {
  "GET /editions/nba2k27/attributes": () => ({
    items: [
      { key: "steal", label: "Steal", category: "Defence", min: 25, max: 99 },
      { key: "dunk", label: "Dunk", category: "Finishing", min: 25, max: 99 },
    ],
  }),
};

test("a build shows attributes, unknown ones too, and works without games", async () => {
  open("/builds/b1", {
    "GET /builds/b1": () => build,
    [`${base}builds/b1`]: report(person(0)),
    ...attributes,
  });
  expect(await screen.findByText(/No games with this build yet/)).toBeTruthy();
  tab("Sniper", "Attributes");
  expect(await screen.findByText("Finishing")).toBeTruthy();
  expect(screen.getByText("Dunk").parentElement?.textContent).toBe(
    "DunkNot recorded",
  );
});

const defence = (extra: object) => ({
  player_id: "1",
  build_id: null,
  position: null,
  opponent_position: null,
  games: 7,
  coverage,
  metrics: all(defenceMetrics, 4, 7),
  ...extra,
});
const matchups = (items: object[]) => ({
  by: "defender",
  note: "It does not isolate one defender.",
  coverage,
  items,
  open_games: [result],
  open_total: 1,
});

test("a build with games shows positions, compatibility and labelled matchups", async () => {
  open("/builds/b1", {
    "GET /builds/b1": () => build,
    [`${base}builds/b1`]: report(person(5)),
    [`${base}matchups`]: report(matchups([defence({ build_id: "b1" })])),
    [`${base}trends`]: trend([1]),
    [`${base}builds/b1/games`]: report({
      items: [
        {
          ...result,
          game_id: "g2",
          played_at: "2027-01-02T05:36:01Z",
          build_id: "b1",
          position_played: "PG",
          left_early: null,
          line: { ...LINE, fga: null, pts: null },
          game_score: null,
          two_pm: 6,
          two_pa: null,
          two_pct: null,
          three_pct: 0.375,
          ft_pct: 0.8,
          matchup: "unavailable",
          opponent_position: null,
          opponent: null,
          matchup_plus_minus: null,
        },
        {
          ...result,
          won: false,
          scored: 50,
          conceded: 55,
          build_id: "b1",
          position_played: "SG",
          left_early: null,
          line: LINE,
          game_score: 14.3,
          two_pm: 6,
          two_pa: 12,
          two_pct: 0.5,
          three_pct: 0.375,
          ft_pct: 0.8,
          matchup: "assumed",
          opponent_position: "SG",
          opponent: { ...LINE, pts: 30, fgm: 12, fga: 18 },
          matchup_plus_minus: -5,
        },
      ],
    }),
    ...attributes,
  });
  const performance = (
    await screen.findByRole("heading", { name: "Performance" })
  ).parentElement as HTMLElement;
  // Averages made and attempted beside each shooting percentage.
  for (const label of [
    "Three-pointers made",
    "Two-point attempts",
    "Two-pointers",
    "Free throws made",
    "Free throw attempts",
  ])
    expect(within(performance).getByText(label)).toBeTruthy();
  tab("Sniper", "Game log");
  const log = await screen.findByRole("region", { name: "Game log" });
  const rows = within(log).getAllByRole("row");
  const cells = (i: number) =>
    [...(rows[i]?.querySelectorAll("td") ?? [])].map((c) => c.textContent);
  // Newest first; missing values are not zero.
  expect(cells(1).slice(0, 4)).toEqual(["W 60–50", "PG", "Not recorded", "4"]);
  // Made, attempted and percentage for threes, twos and free throws.
  expect(cells(1).slice(9)).toEqual([
    "Not recorded",
    "3",
    "8",
    "37.5%",
    "6",
    "Not recorded",
    "Not recorded",
    "4",
    "5",
    "80.0%",
    "Not recorded",
    "Unavailable",
    "Not recorded",
  ]);
  expect(cells(2).slice(14, 16)).toEqual(["12", "50.0%"]);
  expect(cells(2).slice(-4)).toEqual([
    "80.0%",
    "14.3",
    "SG: 30 pts, 12–18 FG assumed",
    "−5",
  ]);
  tab("Sniper", "Matchups");
  expect(await screen.findByText(/5 assumed, 1 unavailable/)).toBeTruthy();
  expect(text()).toContain("It does not isolate one defender.");
  expect(text()).toContain("SG build");
  expect(screen.getByRole("region", { name: "Positions played" })).toBeTruthy();
  tab("Sniper", "Teammates");
  const pairs = screen.getByRole("region", { name: "Teammates' builds" });
  expect(pairs.textContent).toContain("Not ranked");
  expect(pairs.textContent).toContain("1–2");
  expect(text()).not.toMatch(/Reliability|Adjusted|probably/);
});

test("lineups with few games are in their own group, and two can be compared", async () => {
  const sent = open("/lineups?size=2", {
    [`${base}lineups`]: report({
      items: [lineup("l1", 1, 9), lineup("l2", null, 2)],
      total: 2,
    }),
    [`${base}combinations`]: () =>
      problem(500, { title: "Trouble", errors: [] }),
    "GET /players/1/builds": () => ({ items: [] }),
    "GET /players/2/builds": () => ({ items: [] }),
  });
  const ranked = await screen.findByRole("region", { name: "Ranked lineups" });
  const rest = screen.getByRole("region", { name: "Unranked lineups" });
  expect(ranked.textContent).toContain("PG Ayo (Sniper), C Bea (Lock)");
  expect(within(rest).queryByText("Rank")).toBeNull();
  expect(text()).toContain("5 games are needed for a rank");
  screen.getAllByRole("checkbox").forEach((box) => fireEvent.click(box));
  expect(
    screen
      .getByRole("link", { name: "Compare 2 lineups" })
      .getAttribute("href"),
  ).toBe("/squads/s/compare?type=lineup&ids=l1,l2");
  fireEvent.change(screen.getByLabelText("Same"), {
    target: { value: "position" },
  });
  expect(await screen.findByRole("alert")).toBeTruthy();
  expect(sent.some((s) => s.request === `${base}combinations`)).toBe(true);
});

test("a lineup explains the fifth teammate", async () => {
  open("/lineups/l1", {
    [`${base}lineups/l1`]: report({
      ...lineup("l1", null, 2),
      member_summaries: members.map((p) => ({
        ...p,
        ...entry("", null, 1, 2),
      })),
      company: [{ player_ids: [], record: record(1, 2) }],
      games: [result],
    }),
    [`${base}trends`]: trend([1, 2]),
  });
  expect(
    await screen.findByText(/Who else was on the team differs/),
  ).toBeTruthy();
  expect(text()).toContain("Nobody else from the squad");
  expect(text()).toContain("of 2 games");
});

test("nothing is called best on a small or missing sample, and fewer turnovers are better", () => {
  const item = (id: string, value: number | null, games = 9) => ({
    ...entry(id, null, 1, 9),
    metrics: { turnovers: m(value, games), usage_proxy: m(value, games) },
  });
  expect(best([item("a", 3), item("b", 2)], "turnovers")).toBe(2);
  expect(best([item("a", 3), item("b", 2, 4)], "turnovers")).toBeNull();
  expect(best([item("a", 3), item("b", null)], "turnovers")).toBeNull();
  expect(best([item("a", 3), item("b", 3)], "turnovers")).toBeNull();
  expect(best([item("a", 3), item("b", 2)], "usage_proxy")).toBeNull();
});

test("a comparison says how each member differs", () => {
  const ayo = { player_id: "1", build_id: "b1", position: "PG" };
  expect(differs(ayo, [[ayo]])).toBeNull();
  expect(differs(ayo, [[{ ...ayo, build_id: "x", position: "SG" }]])).toBe(
    "Other build, Other position",
  );
  expect(differs(ayo, [[]])).toBe("Not in every lineup");
});

test("comparing starts from the address and marks the best", async () => {
  const better = entry("2", 1, 8, 12);
  better.metrics = all(playerMetrics, 0.6);
  open("/compare?type=player&ids=1,2", {
    [`${base}players`]: report({
      items: [entry("1", 1, 8, 12), better],
      total: 2,
    }),
    [`${base}compare`]: report({ items: [entry("1", 1, 8, 12), better] }),
  });
  const table = await screen.findByRole("region", { name: "Comparison" });
  const row = within(table).getByRole("row", { name: /^Turnovers/ });
  expect(within(row).getAllByRole("cell")[0]?.textContent).toContain("Best");
  expect(within(row).getAllByRole("cell")[1]?.textContent).not.toContain(
    "Best",
  );
  fireEvent.click(screen.getByRole("button", { name: "Remove Bea" }));
  expect(await screen.findByText(/Choose two to four/)).toBeTruthy();
});

test("defence shows coverage, empty cells and the games that need an answer", async () => {
  open("/defence?metric=matchup_plus_minus", {
    [`${base}matchups`]: report(
      matchups([defence({ position: "PG", opponent_position: "C" })]),
    ),
    [`${base}trends`]: trend([1]),
  });
  expect(
    await screen.findByText(
      /Of 8 matchups, 2 confirmed, 5 assumed, 1 unavailable/,
    ),
  ).toBeTruthy();
  expect(text()).toContain("1 game still needs a matchup");
  expect(text()).toContain("It does not isolate one defender");
  tab("Defence", "By position");
  const grid = await screen.findByRole("region", {
    name: "Position against position",
  });
  expect(within(grid).getAllByText("No data")).toHaveLength(24);
  expect(grid.textContent).toContain("2 confirmed, 5 assumed");
  expect(text()).toContain("It does not isolate one defender");
  tab("Defence", "Trend");
  expect(await screen.findByText(/Ayo as defender/)).toBeTruthy();
  expect(text()).toContain("It does not isolate one defender");
});

test("every defence tab says when there are no matchups", async () => {
  open("/defence?view=positions", {
    [`${base}matchups`]: report(matchups([])),
  });
  expect(await screen.findByText("No matchups to show.")).toBeTruthy();
  tab("Defence", "Trend");
  expect(await screen.findByText("No matchups to show.")).toBeTruthy();
  expect(screen.queryByRole("slider")).toBeNull();
});
