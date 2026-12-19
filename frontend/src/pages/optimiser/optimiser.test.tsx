import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, test } from "vitest";

import type { Evaluation } from "../../api/analytics";
import { open, problem } from "../../test-server";

const ids = ["1", "2", "3", "4"];
const names = {
  players: { "1": "Ayo", "2": "Bea", "3": "Cid", "4": "Dee" },
  builds: Object.fromEntries(
    ids.map((id) => [
      `b${id}`,
      { player_id: id, nickname: `Main${id}`, position: "PG", archived: false },
    ]),
  ),
};
const spots = ["PG", "SG", "SF", "PF"];
const members = ids.map((id, i) => ({
  player_id: id,
  build_id: `b${id}`,
  position: spots[i] ?? "",
}));
const scores = {
  overall: 61.4,
  available_weight: 0.9,
  missing: ["turnovers"],
  components: [
    {
      key: "margin",
      value: 6.5,
      games: 8,
      average: 2,
      adjusted: 4,
      scale: 10,
      inverted: false,
      score: 60,
      weight: 0.9,
    },
    {
      key: "turnovers",
      value: null,
      games: 3,
      average: null,
      adjusted: null,
      scale: 4,
      inverted: true,
      score: null,
      weight: 0.1,
    },
  ],
};
const evaluation = (change: Partial<Evaluation> = {}): Evaluation => ({
  members,
  evidence: "historical",
  games: 8,
  record: {
    games: 8,
    wins: 5,
    losses: 3,
    win_rate: {
      value: 0.625,
      sample_size: 8,
      reliability: "low",
      estimate: false,
      unavailable_reason: null,
    },
    adjusted_win_rate: 0.55,
    interval: { low: 0.3, high: 0.8 },
  },
  historical: scores,
  projection: null,
  pairs: [
    {
      members: [
        { player_id: "1", build_id: "b1", position: "PG" },
        { player_id: "2", build_id: "b2", position: "SG" },
      ],
      games: 4,
    },
  ],
  strengths: [{ component: "margin", text: "Scoring margin: 6.5" }],
  weaknesses: [],
  explanation: ["Based on 8 games of exactly this lineup."],
  ...change,
});
const report = (data: object) => () => ({
  names,
  data: { weights: {}, games: 20, opponents: null, ...data },
});
const server = {
  "GET /squads/s/members": () => ({
    items: ids.map((id) => ({
      player_id: id,
      display_name: names.players[id as "1"],
    })),
  }),
  ...Object.fromEntries(
    ids.map((id) => [
      `GET /players/${id}/builds`,
      () => ({
        items: [
          {
            id: `b${id}`,
            player_id: id,
            nickname: `Main${id}`,
            position: "PG",
            archived_at: null,
          },
        ],
      }),
    ]),
  ),
  "GET /optimiser/setup": () => ({
    components: ["margin", "turnovers"],
    presets: {
      balanced: { margin: 15, turnovers: 10 },
      offence: { margin: 10, turnovers: 10 },
      defence: { margin: 10, turnovers: 5 },
    },
  }),
};
const people = "p1=1&p2=2&p3=3&p4=4";
const exact = `${people}&${ids.map((id, i) => `b${id}=b${id}&s${id}=${spots[i]}`).join("&")}`;
const button = (name: string) =>
  screen.getByRole<HTMLButtonElement>("button", { name });
const text = () => document.body.textContent ?? "";

test("the question is built step by step and kept in the address", async () => {
  const sent = open("/optimiser", {
    ...server,
    "POST /squads/s/optimiser/recommend": report({
      candidates: 120,
      historical: [],
      historical_total: 0,
      projections: [],
      projection_total: 0,
      insufficient_total: 120,
      reason: "None of the 120 possible lineups has enough evidence.",
    }),
  });
  expect((await screen.findByText("Choose four players first.")).tagName).toBe(
    "P",
  );
  expect(button("Find the best lineups").disabled).toBe(true);
  for (const id of ids)
    fireEvent.change(screen.getByLabelText(`Player ${id}`), {
      target: { value: id },
    });
  const first = within(screen.getByRole("group", { name: "Player 1" }));
  fireEvent.click(first.getByRole("checkbox", { name: "PG" }));
  expect(button("Rate this exact lineup").disabled).toBe(true);
  fireEvent.change(screen.getByLabelText("Against a"), {
    target: { value: "C" },
  });
  fireEvent.click(button("Find the best lineups"));
  expect(
    await screen.findByText(/None of the 120 possible lineups/),
  ).toBeTruthy();
  expect(text()).toContain("Not enough games");
  expect(sent.at(-1)?.body).toMatchObject({
    preset: "balanced",
    opponent_positions: ["C"],
    members: [
      { player_id: "1", build_ids: [], positions: ["PG"] },
      { player_id: "2", positions: [] },
      {},
      {},
    ],
  });
});

test("results and estimates are apart and differ in words", async () => {
  open(`/optimiser?${people}&run=recommend`, {
    ...server,
    "POST /squads/s/optimiser/recommend": report({
      candidates: 9,
      historical: [evaluation()],
      historical_total: 3,
      projections: [
        evaluation({
          evidence: "projection",
          games: 0,
          historical: null,
          projection: scores,
        }),
      ],
      projection_total: 1,
      insufficient_total: 5,
      reason: null,
    }),
  });
  const played = await screen.findByRole("group", { name: "Played results" });
  const guessed = screen.getByRole("group", { name: "Estimates" });
  expect(played.textContent).toContain("The best 1 of 3");
  expect(played.textContent).not.toContain("(est.)");
  expect(guessed.textContent).toContain("(est.)");
  expect(text()).toContain("5 have too few games to judge");
  expect(text()).toContain("Unknown, 3 games");
  expect(text()).toContain("Played result");
  fireEvent.click(within(guessed).getByRole("radio"));
  expect(text()).toContain("Scores 61.4 (est.)");
  expect(text()).toContain("Never played like this");
  expect(text()).toContain("1 more needed");
});

test("one lineup without evidence says what is missing and has no score", async () => {
  open(`/optimiser?${exact}&run=evaluate`, {
    ...server,
    "POST /squads/s/optimiser/evaluate": report({
      evaluation: evaluation({
        evidence: "insufficient_evidence",
        games: 2,
        historical: null,
        strengths: [],
        explanation: ["Unknown: this lineup has 2 games."],
      }),
    }),
  });
  expect(await screen.findByText("No overall score")).toBeTruthy();
  expect(text()).toContain("Unknown: this lineup has 2 games.");
  expect(text()).toContain("1 more needed");
  expect(screen.queryByText("Strengths")).toBeNull();
});

test("weights are checked, sent and reset", async () => {
  const sent = open(`/optimiser?${exact}&preset=defence`, {
    ...server,
    "POST /squads/s/optimiser/evaluate": report({ evaluation: evaluation() }),
  });
  fireEvent.change(await screen.findByLabelText("What matters"), {
    target: { value: "custom" },
  });
  const margin = () =>
    screen.getByRole<HTMLInputElement>("spinbutton", {
      name: "Scoring margin",
    });
  expect(margin().value).toBe("10");
  fireEvent.change(margin(), { target: { value: "101" } });
  fireEvent.blur(margin());
  expect(screen.getByRole("alert").textContent).toContain("from 0 to 100");
  fireEvent.change(margin(), { target: { value: "70" } });
  fireEvent.blur(margin());
  fireEvent.click(button("Rate this exact lineup"));
  await waitFor(() =>
    expect(sent.at(-1)?.body).toMatchObject({
      weights: { margin: 70, turnovers: 5 },
      members: [{ player_id: "1", build_id: "b1", position: "PG" }, {}, {}, {}],
    }),
  );
  fireEvent.click(button("Reset to preset"));
  expect(screen.getByLabelText<HTMLSelectElement>("What matters").value).toBe(
    "defence",
  );
});

test("a refused question names the player", async () => {
  open(`/optimiser?${exact}&run=evaluate`, {
    ...server,
    "POST /squads/s/optimiser/evaluate": () =>
      problem(422, {
        type: "validation_failed",
        title: "Some fields are wrong",
        errors: [
          {
            field: "members[1].build_id",
            code: "archived",
            message: "This build is archived",
          },
        ],
      }),
  });
  expect(
    await screen.findByText("Player 2: This build is archived"),
  ).toBeTruthy();
});
