import { fireEvent, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";

import { open as openPage, problem } from "../../test-server";
import { toGoal } from "./Goals";

afterEach(() => vi.unstubAllGlobals());

const missing = () => problem(404, { type: "not_found", title: "Not here" });
/** The page's other sections have their own tests. */
const open = (path: string, answers: Record<string, () => unknown>) =>
  openPage(path, {
    "GET /squads/s/analytics/outcomes": missing,
    "GET /squads/s/analytics/quarters": missing,
    ...answers,
  });

const record = (won: number, games: number) => ({
  games,
  wins: won,
  losses: games - won,
  win_rate: { value: null, sample_size: games, reliability: "insufficient" },
});
const game = (id: string, value: number | null, met: boolean | null) => ({
  game_id: id,
  value,
  met,
});
const goals = () => ({
  names: { players: {}, builds: {} },
  data: {
    items: [
      {
        id: "g1",
        metric: "fg_pct",
        direction: "at_least",
        target: 0.45,
        automatic: false,
        met: { value: 0.5, sample_size: 2, reliability: "insufficient" },
        when_met: record(1, 1),
        when_missed: record(0, 1),
        missing_games: 1,
        last: [
          game("3", 0.5, true),
          game("2", null, null),
          game("1", 0.4, false),
        ],
      },
    ],
    needed: 5,
    wins: 5,
    losses: 4,
    guest_games: 0,
    ended_early_games: 0,
  },
});

test("a goal shows its samples and says met, missed or not recorded", async () => {
  open("/results", { "GET /squads/s/analytics/goals": goals });
  const row = await screen.findByRole("row", {
    name: /Field goals: at least 45\.0%/,
  });
  expect(row.textContent).toContain("50.0%2 games");
  expect(row.textContent).toContain("1 game without a value");
  expect(row.textContent).toContain("1–0");
  expect(
    within(row)
      .getAllByRole("listitem")
      .map((i) => i.textContent),
  ).toEqual(["50.0%Met", "Not recorded", "40.0%Missed"]);
});

test("a goal is added, changed and archived", async () => {
  const sent = open("/results", { "GET /squads/s/analytics/goals": goals });
  fireEvent.click(await screen.findByRole("button", { name: /^Change Field/ }));
  expect(screen.getByLabelText<HTMLInputElement>("Number").value).toBe("45");
  fireEvent.change(screen.getByLabelText("Number"), {
    target: { value: "50" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Save changes" }));
  await screen.findByText("The goal was changed.");
  fireEvent.click(screen.getByRole("button", { name: /^Archive Field/ }));
  fireEvent.click(screen.getByRole("button", { name: "Archive goal" }));
  await screen.findByText("The goal was archived.");
  expect(sent.filter((s) => s.request.startsWith("PATCH"))).toEqual([
    {
      request: "PATCH /squads/s/goals/g1",
      body: { metric: "fg_pct", direction: "at_least", target: 0.5 },
    },
    { request: "PATCH /squads/s/goals/g1", body: { archived: true } },
  ]);
});

test("a wrong number stays in the form, and so does what the server refuses", async () => {
  open("/results", {
    "POST /squads/s/goals": () =>
      problem(409, {
        type: "invalid_state",
        title: "The squad already has this goal",
      }),
  });
  await screen.findByText(/Automatic goals start/);
  fireEvent.click(screen.getByRole("button", { name: "Add goal" }));
  const dialog = within(screen.getByRole("dialog"));
  const add = () =>
    fireEvent.click(dialog.getByRole("button", { name: "Add goal" }));
  add();
  await dialog.findByText("Must be a number");
  fireEvent.change(dialog.getByLabelText("Number"), { target: { value: "9" } });
  add();
  await dialog.findByText("The squad already has this goal");
});

test("a failure to load leaves the rest of the page", async () => {
  open("/results", {
    "GET /squads/s/analytics/goals": () =>
      problem(404, { type: "not_found", title: "Broken" }),
  });
  expect((await screen.findByText(/Broken/)).textContent).toContain(
    "didn't load",
  );
  expect(screen.getByRole("heading", { name: "Results" })).toBeTruthy();
});

test("percentages are typed as people say them", () => {
  const target = (metric: string, text: string) =>
    toGoal({ metric, direction: "at_least", target: text }).target;
  expect(target("fg_pct", "45,5 %")).toBe(0.455);
  expect(target("rebound_margin", "−3")).toBe(-3);
  for (const wrong of ["", "ten", "1e3"])
    expect(() => target("steals", wrong)).toThrow();
});

test("an automatic goal is marked and can be replaced by an own one", async () => {
  const sent = open("/results", {
    "GET /squads/s/analytics/goals": () => {
      const answer = goals();
      return {
        ...answer,
        data: {
          ...answer.data,
          items: answer.data.items.map((g) => ({ ...g, automatic: true })),
        },
      };
    },
  });
  const row = await screen.findByRole("row", { name: /Automatic/ });
  expect(screen.queryByText(/Automatic goals start/)).toBeNull();
  expect(within(row).queryByRole("button", { name: /^Archive/ })).toBeNull();
  fireEvent.click(within(row).getByRole("button", { name: /^Set your own/ }));
  fireEvent.click(
    within(screen.getByRole("dialog")).getByRole("button", {
      name: "Add goal",
    }),
  );
  await screen.findByText("The goal was added.");
  expect(sent.find((s) => s.request.startsWith("POST"))).toEqual({
    request: "POST /squads/s/goals",
    body: { metric: "fg_pct", direction: "at_least", target: 0.45 },
  });
});

test("missing wins or losses are counted", async () => {
  open("/results", { "GET /squads/s/analytics/goals": goals });
  expect(
    await screen.findByText(/start at 5 wins and 5 losses. You have 5 and 4/),
  ).toBeTruthy();
});
