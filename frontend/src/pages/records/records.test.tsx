import { cleanup, fireEvent, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";

import type { GameLine, Lines } from "../../api/analytics";
import { open } from "../../test-server";

afterEach(() => vi.unstubAllGlobals());

const stats = (pts: number | null, reb: number) => ({
  pts,
  reb,
  ast: 2,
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
});
const line = (
  game: string,
  player: string,
  pts: number | null,
  reb: number,
): GameLine => ({
  game_id: game,
  added_at: "2026-12-20T05:00:00Z",
  played_at: `2026-12-${game}T05:00:00Z`,
  won: true,
  scored: 60,
  conceded: 50,
  margin: 10,
  ended_early: false,
  player_id: player,
  build_id: `b${player}`,
  position_played: "PG",
  left_early: null,
  line: stats(pts, reb),
  game_score: pts === null ? null : pts / 2,
  two_pm: null,
  two_pa: null,
  two_pct: null,
  three_pct: null,
  ft_pct: null,
  matchup: "unavailable",
  opponent_position: null,
  opponent: null,
  matchup_plus_minus: null,
  milestones: pts !== null && pts >= 30 ? ["30_points"] : [],
});
const lines: Lines = {
  items: [
    line("12", "1", 31, 2),
    line("11", "2", null, 12),
    line("10", "1", 8, 4),
  ],
  records: [
    {
      key: "points",
      kind: "fame",
      entries: [
        { place: 1, game_id: "12", player_id: "1", build_id: "b1", value: 31 },
        { place: 1, game_id: "10", player_id: "1", build_id: "b1", value: 31 },
      ],
    },
    { key: "turnovers", kind: "shame", entries: [] },
    {
      key: "fg_pct",
      kind: "shame",
      entries: [
        {
          place: 1,
          game_id: "10",
          player_id: "1",
          build_id: "b1",
          value: 0.25,
        },
      ],
    },
  ],
  milestones: [
    {
      player_id: "1",
      double_doubles: 0,
      triple_doubles: 0,
      thirty_point_games: 1,
      forty_point_games: 0,
    },
  ],
  exits: [
    { reason: "graded_out", holders: [] },
    { reason: "fouled_out", holders: [] },
  ],
};
const report = {
  names: {
    players: { "1": "Ayo", "2": "Bea" },
    builds: {
      b1: {
        player_id: "1",
        nickname: "Sniper",
        position: "PG",
        archived: false,
      },
      b2: { player_id: "2", nickname: "Glass", position: "C", archived: false },
    },
  },
  data: lines,
};

const tab = (name: string) =>
  fireEvent.click(screen.getByRole("link", { name }));

test("records name the best and worst games, and every line sorts and filters", async () => {
  open("/records", { "GET /squads/s/analytics/lines": () => report });
  const fame = await screen.findByRole("region", { name: "Hall of fame" });
  const first = within(fame).getByText("Points").closest("li") as HTMLElement;
  expect(first.textContent).toContain("31");
  expect(first.textContent).toContain("Ayo");
  // A tie for 1st: one value, both games linked, and nobody 2nd.
  expect(
    within(first).getAllByRole("link", { name: /12\/1[02]\/26/ }),
  ).toHaveLength(2);
  expect(first.textContent).not.toContain("Then");
  const [topThree] = screen.getAllByText("Show the top three");
  fireEvent.click(topThree as HTMLElement);
  const table = screen.getByRole("region", { name: "Hall of fame, top three" });
  expect(table.textContent).toContain("tied, 2 games");
  expect(table.textContent).toContain("Shared above");
  const shame = screen.getByRole("region", { name: "Hall of shame" });
  expect(within(shame).queryByText("Turnovers")).toBeNull(); // nobody has one
  expect(shame.textContent).toContain("25.0%");
  tab("Milestones");
  expect(
    screen.getByRole("region", { name: "Milestones" }).textContent,
  ).toContain("1");
  expect(screen.queryByRole("region", { name: "Hall of fame" })).toBeNull();

  tab("Every game line");
  const all = screen.getByRole("region", { name: "Every game line" });
  const points = () =>
    within(all)
      .getAllByRole("row")
      .slice(1)
      .map((r) => r.querySelectorAll("td")[4]?.textContent);
  expect(points()).toEqual(["31", "Not recorded", "8"]); // newest first
  fireEvent.click(within(all).getByRole("button", { name: /PTS/ }));
  expect(points()).toEqual(["31", "8", "Not recorded"]); // highest first, missing last
  fireEvent.change(screen.getByRole("combobox", { name: "Player" }), {
    target: { value: "2" },
  });
  expect(points()).toEqual(["Not recorded"]);
  expect(all.textContent).toContain("Glass");
});

test("the hall of shame says who left early most often, with the games", async () => {
  const holder = (place: number, player_id: string, game_ids: string[]) => ({
    place,
    player_id,
    count: game_ids.length,
    game_ids,
  });
  const [newest, ...rest] = lines.items;
  if (!newest) throw new Error("no lines");
  open("/records", {
    "GET /squads/s/analytics/lines": () => ({
      ...report,
      data: {
        ...lines,
        items: [{ ...newest, left_early: "graded_out" }, ...rest],
        records: [], // an exit counts even when no statistic was recorded
        exits: [
          {
            reason: "graded_out",
            holders: [holder(1, "1", ["12", "10"]), holder(2, "2", ["11"])],
          },
          { reason: "fouled_out", holders: [] },
        ],
      },
    }),
  });
  const shame = await screen.findByRole("region", { name: "Hall of shame" });
  const row = within(shame)
    .getByText("Graded out most often")
    .closest("li") as HTMLElement;
  expect(row.textContent).toContain("2 times");
  expect(within(row).getByRole("link", { name: "Ayo" })).toBeTruthy();
  expect(
    within(row).getAllByRole("link", { name: /12\/1[02]\/26/ }),
  ).toHaveLength(2);
  expect(row.textContent).toContain("Then 1 by Bea");
  expect(within(shame).queryByText(/Fouled out most/)).toBeNull(); // it never happened
  expect(screen.queryByRole("region", { name: "Hall of fame" })).toBeNull();

  tab("Every game line");
  const all = screen.getByRole("region", { name: "Every game line" });
  expect(within(all).getAllByText("Graded out")).toHaveLength(1);
});

test("a record with many holders names them all, and who came next", async () => {
  const entry = (
    place: number,
    value: number,
    player: string,
    game = "12",
  ) => ({
    place,
    game_id: game,
    player_id: player,
    build_id: `b${player}`,
    value,
  });
  open("/records", {
    "GET /squads/s/analytics/lines": () => ({
      ...report,
      data: {
        ...lines,
        records: [
          {
            key: "steals",
            kind: "fame",
            entries: [
              entry(1, 4, "1"),
              entry(1, 4, "2"),
              entry(1, 4, "1", "10"),
            ],
          },
          {
            key: "blocks",
            kind: "fame",
            entries: [
              entry(1, 9, "1"),
              entry(2, 5, "2"),
              entry(2, 5, "1", "10"),
              entry(2, 5, "2", "11"),
            ],
          },
        ],
      },
    }),
  });
  const fame = await screen.findByRole("region", { name: "Hall of fame" });
  const row = (name: string) =>
    within(fame).getByText(name).closest("li")?.textContent;
  expect(row("Steals")).toContain("and 2 more games, shared with Bea");
  const tied = within(fame)
    .getByText(/and 2 more games/)
    .closest("details");
  expect(tied?.querySelectorAll("p")).toHaveLength(2);
  expect(row("Blocks")).toContain("Then 5 by Bea and Ayo");
});

test("each player's closest milestone comes first, and not for some dates only", async () => {
  const total = (key: string, total: number | null, next: number) => ({
    key,
    total,
    missing_games: key === "assists" ? 1 : 0,
    next,
    remaining: next - (total ?? 0),
  });
  const answers = {
    "GET /squads/s/analytics/lines": () => report,
    "GET /squads/s/analytics/careers": () => ({
      ...report,
      data: {
        items: [
          {
            player_id: "1",
            games: 8,
            totals: [total("points", 100, 250), total("assists", 80, 100)],
          },
          { player_id: "2", games: 8, totals: [total("points", null, 100)] },
        ],
      },
    }),
  };
  open("/records", answers);
  const next = await screen.findByRole("list", { name: "Next milestones" });
  expect(next.textContent).toContain("Ayo20 short of 100");
  expect(next.textContent).toContain("Assists, 80 so far");
  expect(next.textContent).toContain("1 game not recorded");
  expect(next.textContent).not.toContain("Bea"); // nothing recorded
  cleanup();
  open("/records?from=2026-12-01", answers);
  await screen.findByRole("region", { name: "Hall of fame" });
  expect(screen.queryByText("Next milestones")).toBeNull();
});

test("running totals name the next milestone, unless dates limit them", async () => {
  const careers = {
    "GET /squads/s/analytics/lines": () => report,
    "GET /squads/s/analytics/careers": () => ({
      ...report,
      data: {
        items: [
          {
            player_id: "1",
            games: 8,
            totals: [
              {
                key: "points",
                total: 238,
                missing_games: 1,
                next: 250,
                remaining: 12,
              },
              {
                key: "blocks",
                total: null,
                missing_games: 8,
                next: 50,
                remaining: 50,
              },
            ],
          },
        ],
      },
    }),
  };
  open("/records?view=milestones", careers);
  let table = await screen.findByRole("region", { name: "Running totals" });
  expect(table.textContent).toContain("23812 short of 2501 game not recorded");
  expect(table.textContent).toContain("Not recorded");
  cleanup();
  open("/records?view=milestones&from=2026-12-01", careers);
  table = await screen.findByRole("region", { name: "Running totals" });
  expect(table.textContent).toContain("238");
  expect(table.textContent).not.toContain("short of");
});

test("a month names its award winners, shares ties and says when there are none", async () => {
  const answers = {
    "GET /squads/s/analytics/lines": () => report,
    "GET /squads/s/analytics/awards": () => ({
      ...report,
      data: {
        items: [
          { month: "2027-01", games: 2, awards: [] },
          {
            month: "2026-12",
            games: 8,
            awards: [
              {
                key: "player",
                winners: ["1", "2"].map((player_id) => ({
                  player_id,
                  value: 18.4,
                  games: 8,
                  assumed_games: 0,
                })),
              },
            ],
          },
        ],
      },
    }),
  };
  open("/records?view=awards", answers);
  const awards = await screen.findByRole("region", { name: "Awards by month" });
  expect(within(awards).getByText("January 2027")).toBeTruthy();
  expect(awards.textContent).toContain("Nobody has 5 complete games");
  const player = within(awards).getByText("Player of the month").parentElement;
  expect(player?.textContent).toContain("Ayo");
  expect(player?.textContent).toContain("Bea");
  expect(player?.textContent).toContain("Game Score 18.4 in 8 games");
  cleanup();
  open("/records?view=awards&from=2026-12-01", answers);
  expect(await screen.findByText(/Awards are for whole months/)).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "All games" }));
  expect(
    await screen.findByRole("region", { name: "Awards by month" }),
  ).toBeTruthy();
});
