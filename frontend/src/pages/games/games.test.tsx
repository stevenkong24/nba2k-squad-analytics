import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";

import type { Game, GameEvent } from "../../api/client";
import { open, problem } from "../../test-server";
import { emptyGame } from "../import/gameDraft";

afterEach(() => vi.unstubAllGlobals());

const game = (change: Partial<Game> = {}): Game => {
  const { participants, ...rest } = structuredClone(emptyGame);
  const rows = participants.map((p, i) => ({
    ...p,
    id: String(i),
    player_name: null as string | null,
    build_nickname: null as string | null,
  }));
  const [first, second, third] = rows;
  if (!first || !second || !third) throw new Error("no rows");
  Object.assign(first, {
    gamertag: "Guard_One",
    player_id: "1",
    player_name: "Ayo",
    build_id: "b",
    build_nickname: "Sniper",
  });
  first.stats.pts = 0;
  second.gamertag = "Guest";
  Object.assign(third, { gamertag: "AI Player", is_ai: true });
  return {
    ...rest,
    our_score: 60,
    opponent_score: 50,
    result: "win",
    id: "g",
    edition: "nba2k27",
    revision: 1,
    participants: rows,
    upload_ids: ["u"],
    voided_at: null,
    created_at: "2027-01-01T10:00:00Z",
    updated_at: "2027-01-01T10:00:00Z",
    ...change,
  };
};
const history = (...items: GameEvent[]) => ({
  "GET /squads/s/games/g/history": () => ({ items }),
});
const event = (
  action: GameEvent["action"],
  reason: string | null = null,
  changes: GameEvent["changes"] = [],
): GameEvent => ({ action, reason, changes, created_at: "2027-01-02T10:00Z" });

test("the list marks changed and voided games and keeps filters in the address", async () => {
  const asked: string[] = [];
  open("/games?result=win", {
    "GET /squads/s/games": () => {
      asked.push("list");
      return {
        total: 3,
        items: [
          game(),
          game({ id: "h", revision: 2 }),
          game({ id: "i", revision: 2, voided_at: "2027-01-02T10:00:00Z" }),
        ],
      };
    },
  });
  expect(await screen.findByText("As added")).toBeTruthy();
  expect(screen.getByText("Changed since added")).toBeTruthy();
  expect(screen.getByText("Voided, doesn't count")).toBeTruthy();
  expect(screen.getAllByText("PG Ayo (Sniper)")).toHaveLength(3);
  const filter = screen.getByLabelText<HTMLSelectElement>("Result");
  expect(filter.value).toBe("win");
  fireEvent.change(filter, { target: { value: "loss" } });
  await waitFor(() => expect(asked).toHaveLength(2));
});

test("no games yet differs from no matching games", async () => {
  const none = { "GET /squads/s/games": () => ({ total: 0, items: [] }) };
  open("/games", none);
  expect(await screen.findByText(/No games yet/)).toBeTruthy();
  fireEvent.change(screen.getByLabelText("Position played"), {
    target: { value: "C" },
  });
  expect(await screen.findByText("No games match these filters.")).toBeTruthy();
});

test("a game shows who played, what is missing and what was changed", async () => {
  open("/games/g", {
    "GET /squads/s/games/g": () => game({ revision: 2 }),
    ...history(
      event("confirmed"),
      event("corrected", "Typo", [
        { field: "ours[1].stats.pts", before: 12, after: 0 },
        { field: "opponent_name", before: null, after: "Rivals" },
      ]),
    ),
  });
  const table = await screen.findByRole("region", { name: "Your box score" });
  const cells = within(table)
    .getByRole("row", { name: /Guard_One/ })
    .querySelectorAll("td");
  expect(cells[1]?.textContent).toBe("0");
  expect(cells[2]?.textContent).toBe("Not recorded");
  expect(within(table).getByText("Ayo, Sniper, PG")).toBeTruthy();
  expect(within(table).getAllByText("Not one of your players")).toHaveLength(3);
  expect(within(table).getByText("AI player")).toBeTruthy();
  expect(await screen.findByText("Points, Guard_One: 12 → 0")).toBeTruthy();
  expect(
    screen.getByText("Opponent's name: not recorded → Rivals"),
  ).toBeTruthy();
  expect(screen.getByText("Reason: Typo")).toBeTruthy();
});

test("voiding needs a reason, and a voided game can only be restored", async () => {
  let now = game();
  const sent = open("/games/g", {
    "GET /squads/s/games/g": () => now,
    ...history(event("confirmed")),
    "POST /squads/s/games/g/void": () => {
      if ((sent.at(-1)?.body as { reason: string }).reason === "")
        return problem(422, {
          type: "validation_failed",
          title: "Not valid",
          errors: [{ field: "reason", code: "required", message: "Required" }],
        });
      now = game({ revision: 2, voided_at: "2027-01-02T10:00:00Z" });
      return now;
    },
  });
  fireEvent.click(await screen.findByRole("button", { name: "Void" }));
  const dialog = within(screen.getByRole("dialog"));
  fireEvent.click(dialog.getByRole("button", { name: "Void" }));
  expect(await dialog.findByText("Required")).toBeTruthy();
  fireEvent.change(dialog.getByLabelText("Reason"), {
    target: { value: "Not ours" },
  });
  fireEvent.click(dialog.getByRole("button", { name: "Void" }));
  expect(await screen.findByText("The game was voided.")).toBeTruthy();
  expect(await screen.findByRole("button", { name: "Restore" })).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Correct" })).toBeNull();
});

const correct = (put: () => unknown) =>
  open("/games/g/correct", {
    "GET /squads/s/games/g": () => game(),
    "GET /players/1/builds": () => ({
      items: [
        { id: "b", nickname: "Sniper" },
        { id: "c", nickname: "Slasher" },
        { id: "d", nickname: "Old", archived_at: "2027-01-01T10:00:00Z" },
      ].map((b) => ({
        archived_at: null,
        ...b,
        player_id: "1",
        edition: "nba2k27",
        position: "PG",
        height_in: null,
        overall: null,
      })),
    }),
    "GET /players/2/builds": () => ({ items: [] }),
    "PUT /squads/s/games/g": put,
    ...history(event("confirmed")),
  });
const save = () => screen.getByRole("button", { name: "Save correction" });

test("a correction lists old and new values, needs a reason and warns first", async () => {
  let warned = false;
  const sent = correct(() => {
    if (warned) return game({ revision: 2 });
    warned = true;
    return problem(422, {
      type: "unacknowledged_warnings",
      title: "Not accepted",
      errors: [
        {
          field: "participants",
          code: "removes_assignments",
          message: "Defensive assignments this also removes: 1",
        },
      ],
    });
  });
  const points = await screen.findByLabelText("Points, Guard_One");
  expect((save() as HTMLButtonElement).disabled).toBe(true);
  fireEvent.change(points, { target: { value: "12" } });
  const build = screen.getByLabelText<HTMLSelectElement>("Build, Guard_One");
  expect([...build.options].map((o) => o.value)).toEqual(["", "b", "c"]);
  fireEvent.change(build, { target: { value: "c" } });
  expect(screen.getByText("Points, Guard_One: 0 → 12")).toBeTruthy();
  expect(screen.getByText("Build, Guard_One: Sniper → Slasher")).toBeTruthy();

  fireEvent.click(save());
  expect(await screen.findByText(/Say why/)).toBeTruthy();
  expect(sent.some((s) => s.request.startsWith("PUT"))).toBe(false);
  fireEvent.change(screen.getByLabelText("Reason"), {
    target: { value: "Wrong build" },
  });
  fireEvent.click(save());
  expect(await screen.findByText(/this also removes: 1/)).toBeTruthy();
  fireEvent.click(screen.getByRole("checkbox", { name: /I checked these/ }));
  fireEvent.click(save());
  expect(await screen.findByText("The correction was saved.")).toBeTruthy();
  const body = sent.filter((s) => s.request.startsWith("PUT")).at(-1)?.body;
  expect(body).toMatchObject({
    revision: 1,
    reason: "Wrong build",
    acknowledged_warnings: ["participants:removes_assignments"],
  });
  const row = (body as { game: { participants: object[] } }).game
    .participants[0];
  expect(row).toMatchObject({ build_id: "c", stats: { pts: 12, reb: null } });
  expect(row).not.toHaveProperty("player_name"); // the API refuses unknown fields
});

test("a revision conflict keeps the edits", async () => {
  correct(() =>
    problem(409, {
      type: "revision_conflict",
      title: "Somebody changed this game.",
      errors: [],
    }),
  );
  fireEvent.change(await screen.findByLabelText("Points, Guard_One"), {
    target: { value: "12" },
  });
  fireEvent.change(screen.getByLabelText("Reason"), {
    target: { value: "Typo" },
  });
  fireEvent.click(save());
  expect((await screen.findByRole("alert")).textContent).toContain(
    "Somebody changed this game.",
  );
  const points = () =>
    screen.findByLabelText<HTMLInputElement>("Points, Guard_One");
  expect((await points()).value).toBe("12");
  fireEvent.click(screen.getByRole("button", { name: /Drop my edits/ }));
  await waitFor(async () => expect((await points()).value).toBe("0"));
});
