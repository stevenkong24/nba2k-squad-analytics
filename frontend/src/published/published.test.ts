import { beforeEach, expect, test } from "vitest";

import { answer, load } from "./answers";
import { canon, recommendKey, seal, unseal, type Bundle } from "./bundle";

const row = (id: string, members: object[]) => ({ id, members });
const place = (player_id: string, build_id: string, position: string) => ({
  player_id,
  build_id,
  position,
});
const game = (id: string, result: string, voided_at: string | null) => ({
  id,
  result,
  voided_at,
  participants: [
    { side: "ours", ...place("ayo", "big", "C"), position_played: "C" },
    { side: "ours", ...place("bea", "guard", "PG"), position_played: "PG" },
  ],
});

const bundle = {
  published_at: "2026-12-20T00:00:00Z",
  months: {},
  pool: [
    { players: {}, builds: { big: { player_id: "ayo" } } },
    row("a", [place("ayo", "big", "C"), place("bea", "guard", "PG")]),
    row("b", [place("bea", "guard", "PG"), place("cas", "wing", "SF")]),
    row("c", [place("ayo", "big", "PF"), place("cas", "wing", "SF")]),
  ],
  reports: {
    "/squads/s/analytics/lineups": {
      names: 0,
      data: { total: 3 },
      ranked: [
        [2, 1],
        [1, 2],
        [3, null],
      ],
    },
    "/squads/s/analytics/lineups?group=players": {
      names: 0,
      data: { total: 0 },
      ranked: [],
    },
  },
  answers: {
    "/squads/s/games": {
      items: [
        game("3", "win", null),
        game("2", "loss", null),
        game("1", "win", "x"),
      ],
      total: 3,
    },
  },
} as Bundle;

beforeEach(() => load(bundle));

type Lines = { data: { items: { id: string; rank: number }[]; total: number } };
const lineups = (query: string) =>
  (answer(`/squads/s/analytics/lineups?${query}`, "GET") as Lines).data;
const gameIds = (query: string) =>
  (
    answer(`/squads/s/games?${query}`, "GET") as { items: { id: string }[] }
  ).items.map((g) => g.id);

test("requests with the same answer have one spelling", () => {
  expect(canon("/a?size=4&tz=X&metric=win_rate&limit=3")).toBe("/a");
  expect(canon("/a?b=2&a=1&c=")).toBe("/a?a=1&b=2");
});

test("a filtered lineup list closes up its ranks", () => {
  expect(lineups("size=4&limit=100").items.map((l) => l.id)).toEqual([
    "b",
    "a",
    "c",
  ]);
  const { items, total } = lineups("player_id=ayo&limit=100");
  expect(items.map((l) => [l.id, l.rank])).toEqual([
    ["a", 1],
    ["c", null],
  ]);
  expect(total).toBe(2);
});

test("player and position must fit the same member", () => {
  expect(lineups("player_id=ayo&position=PG").total).toBe(0);
  expect(lineups("player_id=ayo&position=PF").total).toBe(1);
});

test("a filter that would change the numbers of a group is refused", () => {
  expect(() => lineups("group=players&build_id=big")).toThrow("published copy");
});

test("games are filtered and cut into pages", () => {
  expect(gameIds("limit=25")).toEqual(["3", "2"]);
  expect(gameIds("limit=1&offset=1&include_voided=true")).toEqual(["2"]);
  expect(gameIds("result=win&player_id=ayo&position=C")).toEqual(["3"]);
  expect(gameIds("player_id=ayo&position=PG")).toEqual([]);
});

test("a comparison keeps the order that was asked for", () => {
  const { data } = answer(
    "/squads/s/analytics/compare?type=lineup&ids=c,a",
    "GET",
  ) as Lines;
  expect(data.items.map((i) => i.id)).toEqual(["c", "a"]);
});

const recommend = (preset: string, ids: string[]) =>
  answer("/squads/s/optimiser/recommend", "POST", {
    preset,
    members: ids.map((player_id) => ({ player_id })),
  });

test("a recommendation is found by its preset, whatever the order of the four", () => {
  const key = (preset: string) =>
    recommendKey("/squads/s", preset, ["d", "b", "a", "c"]);
  load({
    ...bundle,
    reports: {
      [key("offence")]: { names: 0, data: { candidates: 1 } },
      [key("defence")]: { names: 0, data: { candidates: 2 } },
    },
  });
  for (const ids of [
    ["a", "b", "c", "d"],
    ["c", "d", "b", "a"],
  ]) {
    expect(recommend("offence", ids)).toEqual({
      names: bundle.pool[0],
      data: { candidates: 1 },
    });
    expect(recommend("defence", ids)).toMatchObject({
      data: { candidates: 2 },
    });
  }
});

test("a group without a published recommendation is reported", () => {
  expect(() => recommend("balanced", ["a", "b", "c", "d"])).toThrow(
    "these four",
  );
});

test("nothing can be changed", () => {
  expect(() => answer("/players", "POST")).toThrow("changed");
});

test("only the right password opens a bundle", async () => {
  const file = (await seal(bundle, "right")).buffer;
  expect(await unseal(file, "right")).toEqual(bundle);
  expect(await unseal(file, "wrong")).toBeNull();
}, 30_000);
