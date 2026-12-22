import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { App } from "../../App";
import { noReport } from "../../test-server";

afterEach(() => vi.unstubAllGlobals());

const tag = (gamertag: string, is_current = true) => ({ gamertag, is_current });
const person = (id: string, name: string, ...gamertags: object[]) => ({
  id,
  display_name: name,
  bio: null,
  archived_at: null as string | null,
  gamertags,
});

/** An API with squad "s". Entries in replies, such as "POST /players", answer once each; a status of 400+ is a problem. */
function open(
  path: string,
  players: ReturnType<typeof person>[],
  members: string[],
  replies: Record<string, { status: number; body?: object }[]> = {},
) {
  const sent: string[] = [];
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    const request = `${init.method ?? "GET"} ${url.replace("/api/v1", "")}`;
    if (init.method !== "GET")
      sent.push(
        `${request} ${typeof init.body === "string" ? init.body : ""}`.trim(),
      );
    const reply = replies[request]?.shift();
    if (reply) {
      const type = reply.status >= 400 ? "problem+json" : "json";
      return Promise.resolve(
        new Response(reply.status === 204 ? null : JSON.stringify(reply.body), {
          status: reply.status,
          headers: { "Content-Type": `application/${type}` },
        }),
      );
    }
    const list = (items: object[]) =>
      Promise.resolve(Response.json({ items, total: items.length }));
    if (request.startsWith("GET /squads/s/analytics"))
      return Promise.resolve(Response.json(noReport));
    if (request.startsWith("GET /squads/s/members"))
      return list(members.map((player_id) => ({ player_id })));
    if (request.startsWith("GET /squads"))
      return list([{ id: "s", name: "Squad" }]);
    if (request.startsWith("GET /players")) return list(players);
    throw new Error(`unexpected ${request}`);
  });
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
  return sent;
}

const button = (name: string) => screen.getByRole("button", { name });
const type = (label: string, value: string) =>
  fireEvent.change(screen.getByRole("textbox", { name: label }), {
    target: { value },
  });
const taken = {
  status: 409,
  body: {
    type: "gamertag_taken",
    title: "Taken",
    request_id: "R",
    errors: [
      { field: "gamertag", code: "taken", message: "Another player has it" },
    ],
  },
};

test("an empty squad says what to do next", async () => {
  open("/squads/s/players?view=roster", [], []);
  expect(await screen.findByText("Nobody is in this squad yet.")).toBeTruthy();
  expect(screen.getByText(/Add 4 more/)).toBeTruthy();
  expect(screen.queryByText("Not in this squad")).toBeNull();
});

test("a taken gamertag is shown on its field, and fixing it adds the player", async () => {
  const sent = open("/squads/s/players?view=roster", [], [], {
    "POST /players": [
      taken,
      { status: 201, body: person("1", "Ayo", tag("Free")) },
    ],
    "POST /squads/s/members": [{ status: 201, body: {} }],
  });
  await screen.findByText("Nobody is in this squad yet.");
  fireEvent.click(button("Add player"));
  const dialog = within(screen.getByRole("dialog", { name: "Add player" }));
  type("Name", "Ayo");
  type("Gamertag", "Used");
  fireEvent.click(dialog.getByRole("button", { name: "Add player" }));
  await screen.findByText("Another player has it");
  expect(
    screen
      .getByRole("textbox", { name: "Gamertag" })
      .getAttribute("aria-invalid"),
  ).toBe("true");

  type("Gamertag", "Free");
  fireEvent.click(dialog.getByRole("button", { name: "Add player" }));
  expect(await screen.findByText("Ayo joined the squad.")).toBeTruthy();
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(sent.at(-2)).toBe(
    'POST /players {"display_name":"Ayo","gamertag":"Free","bio":""}',
  );
  expect(sent.at(-1)).toBe('POST /squads/s/members {"player_id":"1"}');
});

test("trying again after only joining failed does not create the player twice", async () => {
  const sent = open("/squads/s/players", [], [], {
    "POST /players": [{ status: 201, body: person("1", "Ayo", tag("A")) }],
    "POST /squads/s/members": [
      {
        status: 500,
        body: { type: "internal", title: "Server trouble", errors: [] },
      },
      { status: 201, body: {} },
    ],
  });
  // Another tab is open, and adding somebody moves to the roster.
  fireEvent.click(await screen.findByRole("button", { name: "Add player" }));
  const add = () =>
    fireEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", {
        name: "Add player",
      }),
    );
  add();
  await screen.findByText("Server trouble");
  add();
  await screen.findByText("Ayo joined the squad.");
  expect(
    screen.getByRole("link", { name: "Roster" }).getAttribute("aria-current"),
  ).toBe("page");
  expect(sent.filter((s) => s.startsWith("POST /players"))).toHaveLength(1);
});

test("editing sends the gamertag only when it changed, and shows former ones", async () => {
  const ayo = person("1", "Ayo", tag("Now"), tag("Before", false));
  const sent = open("/squads/s/players?view=roster", [ayo], ["1"], {
    "POST /players/1/gamertags": [{ status: 200, body: ayo }],
    "PATCH /players/1": [
      { status: 200, body: ayo },
      { status: 200, body: ayo },
    ],
  });
  fireEvent.click(await screen.findByRole("button", { name: "Edit: Ayo" }));
  expect(screen.getByText("Former gamertags: Before")).toBeTruthy();
  type("Name", "Ayo B");
  fireEvent.click(button("Save changes"));
  await screen.findByText("Changes saved.");
  expect(sent).toEqual(['PATCH /players/1 {"display_name":"Ayo B","bio":""}']);

  fireEvent.click(button("Edit: Ayo"));
  type("Gamertag", "Next");
  fireEvent.click(button("Save changes"));
  await waitFor(() => expect(sent).toHaveLength(3));
  expect(sent[1]).toBe('POST /players/1/gamertags {"gamertag":"Next"}');
});

test("players can leave, rejoin, be archived and be restored", async () => {
  const gone = { ...person("3", "Cruz", tag("C")), archived_at: "2026-01-01" };
  const sent = open(
    "/squads/s/players?view=roster&archived=true",
    [person("1", "Ayo", tag("A")), person("2", "Bex", tag("B")), gone],
    ["1"],
    {
      "DELETE /squads/s/members/1": [{ status: 204 }],
      "POST /squads/s/members": [
        {
          status: 409,
          body: { type: "invalid_state", title: "Already in", errors: [] },
        },
      ],
      "PATCH /players/2": [{ status: 200, body: {} }],
      "PATCH /players/3": [{ status: 200, body: {} }],
    },
  );
  fireEvent.click(
    await screen.findByRole("button", { name: "Remove from squad: Ayo" }),
  );
  await screen.findByText("Ayo left the squad. Their games are kept.");
  fireEvent.click(button("Add to squad: Bex"));
  expect((await screen.findByRole("alert")).textContent).toBe("Already in");
  fireEvent.click(button("Archive: Bex"));
  await screen.findByText("Bex was archived.");
  expect(screen.queryByRole("alert")).toBeNull();
  fireEvent.click(button("Restore: Cruz"));
  await screen.findByText("Cruz was restored.");
  expect(sent).toEqual([
    "DELETE /squads/s/members/1",
    'POST /squads/s/members {"player_id":"2"}',
    'PATCH /players/2 {"archived":true}',
    'PATCH /players/3 {"archived":false}',
  ]);

  fireEvent.change(screen.getByRole("combobox", { name: "Show" }), {
    target: { value: "" },
  });
  expect(screen.queryByText("Cruz")).toBeNull();
});
