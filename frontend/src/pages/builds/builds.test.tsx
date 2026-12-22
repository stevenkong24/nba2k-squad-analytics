import { fireEvent, render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { App } from "../../App";
import { noReport } from "../../test-server";
import { ApiError } from "../../api/client";
import { feet, toBuild } from "./convert";

afterEach(() => vi.unstubAllGlobals());

test.each([
  ["6'7", 79],
  ["6'7\"", 79],
  [" 6’ 11” ", 83],
  ["6 7", 79],
  ["6'", 72],
  ["7'0''", 84],
  ["", null],
])("height %j is %j inches", (text, inches) => {
  expect(toBuild({ height_in: text }).height_in).toBe(inches);
  if (inches !== null)
    expect(toBuild({ height_in: feet(inches) }).height_in).toBe(inches);
});

test.each(["6'12", "67", "tall", "6.7", "-6'7"])(
  "height %j is refused",
  (text) => {
    expect(() => toBuild({ height_in: text })).toThrow(ApiError);
  },
);

test("empty numbers become null, zero stays zero, and all mistakes are reported", () => {
  expect(
    toBuild({
      overall: "0",
      weight_lb: " ",
      "attributes.a": "",
      "attributes.b": " 90 ",
    }),
  ).toMatchObject({
    overall: 0,
    weight_lb: null,
    attributes: { a: null, b: 90 },
  });
  try {
    toBuild({ overall: "9O", wingspan_in: "x", "attributes.a": "-1" });
    expect.unreachable();
  } catch (error) {
    expect((error as ApiError).fields.map((f) => f.field).sort()).toEqual([
      "attributes.a",
      "overall",
      "wingspan_in",
    ]);
  }
});

const build = {
  id: "b",
  player_id: "1",
  edition: "nba2k27",
  nickname: "Sniper",
  position: "SG",
  height_in: 79,
  weight_lb: null,
  wingspan_in: null,
  overall: 99,
  attributes: { charm: 80, aura: null } as Record<string, number | null>,
  archived_at: null as string | null,
};
type Reply = { status: number; body: object };

/** An API whose edition has two invented attributes. Replies, such as "PATCH /builds/b", answer once each. */
function open(
  path: string,
  builds: (typeof build)[] = [build],
  replies: Record<string, Reply[]> = {},
  members = [{ player_id: "1", display_name: "Ayo" }],
) {
  const sent: { request: string; body: unknown }[] = [];
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    const request = `${init.method ?? "GET"} ${url.replace("/api/v1", "").replace(/\?.*/, "")}`;
    if (typeof init.body === "string")
      sent.push({ request, body: JSON.parse(init.body) });
    const reply = replies[request]?.shift();
    if (reply)
      return Promise.resolve(
        new Response(JSON.stringify(reply.body), {
          status: reply.status,
          headers: {
            "Content-Type": `application/${reply.status >= 400 ? "problem+json" : "json"}`,
          },
        }),
      );
    const found: Record<string, object> = {
      "GET /squads": { items: [{ id: "s", name: "Squad" }] },
      "GET /squads/s/members": { items: members },
      "GET /players/1/builds": { items: builds },
      "GET /builds/b": build,
      "GET /squads/s/analytics/builds": noReport,
      "GET /squads/s/analytics/ratings": noReport,
      "GET /editions/nba2k27/attributes": {
        items: [
          { key: "charm", label: "Charm", category: "style", min: 25, max: 99 },
          {
            key: "aura",
            label: "Aura",
            category: "presence",
            min: 25,
            max: 99,
          },
        ],
      },
    };
    const body = found[request];
    if (!body) throw new Error(`unexpected ${request}`);
    return Promise.resolve(Response.json(body));
  });
  render(
    <MemoryRouter initialEntries={[`/squads/s/${path}`]}>
      <App />
    </MemoryRouter>,
  );
  return sent;
}
const box = (name: string) =>
  screen.findByRole<HTMLInputElement>("textbox", { name });
const type = async (name: string, value: string) =>
  fireEvent.change(await box(name), { target: { value } });
const click = (name: string) =>
  fireEvent.click(screen.getByRole("button", { name }));

test("the form comes from the edition, and range errors appear beside their fields", async () => {
  const sent = open("builds/new?player=1", [], {
    "POST /players/1/builds": [
      {
        status: 422,
        body: {
          type: "validation_failed",
          title: "Not valid",
          errors: [
            {
              field: "attributes.charm",
              code: "out_of_range",
              message: "Must be from 25 to 99",
            },
          ],
        },
      },
      { status: 201, body: build },
    ],
  });
  await type("Build name", "Sniper");
  fireEvent.change(screen.getByRole("combobox", { name: "Build position" }), {
    target: { value: "SG" },
  });
  await type("Height (feet and inches)", "6'7");
  await type("Charm", "12");
  expect(screen.getByRole("group", { name: "presence" })).toBeTruthy();
  click("Add build");
  const error = await screen.findByText("Must be from 25 to 99");
  const charm = await box("Charm");
  expect(charm.getAttribute("aria-describedby")).toBe(error.id);
  expect(document.activeElement).toBe(charm);
  expect(sent[0]).toEqual({
    request: "POST /players/1/builds",
    body: {
      edition: "nba2k27",
      nickname: "Sniper",
      position: "SG",
      height_in: 79,
      weight_lb: null,
      wingspan_in: null,
      overall: null,
      attributes: { charm: 12, aura: null },
    },
  });
  await type("Charm", "90");
  click("Add build");
  expect(await screen.findByText("Sniper was added.")).toBeTruthy();
});

test("a build without a player is not sent", async () => {
  const sent = open("builds/new");
  await box("Build name");
  click("Add build");
  expect(await screen.findByText("Required")).toBeTruthy();
  expect(sent).toEqual([]);
});

test("adding a build needs a player in the squad", async () => {
  open("builds/new", [], {}, []);
  expect(await screen.findByText("Add your players first")).toBeTruthy();
});

test("editing starts from the saved values, and clearing one makes it unknown", async () => {
  const sent = open("builds/b/edit", [build], {
    "PATCH /builds/b": [{ status: 200, body: build }],
  });
  expect((await box("Height (feet and inches)")).value).toBe("6'7");
  expect((await box("Weight (pounds)")).value).toBe("");
  expect((await box("Charm")).value).toBe("80");
  await type("Charm", "");
  click("Save changes");
  await screen.findByText("Sniper was saved.");
  expect(sent[0]?.body).toMatchObject({
    height_in: 79,
    attributes: { charm: null, aura: null },
  });
});

test("the list shows unknown values, archives, and explains a refused restore", async () => {
  const old = {
    ...build,
    id: "old",
    nickname: "Old",
    archived_at: "2026-01-01",
  };
  open("builds?view=list&archived=true", [build, old], {
    "PATCH /builds/b": [{ status: 200, body: build }],
    "PATCH /builds/old": [
      {
        status: 409,
        body: { type: "nickname_taken", title: "Name in use", errors: [] },
      },
    ],
  });
  expect(
    await screen.findByRole("row", {
      name: /^Sniper Ayo SG 99 6'7 Not recorded Not recorded/,
    }),
  ).toBeTruthy();
  click("Archive: Sniper, Ayo");
  await screen.findByText("Sniper was archived.");
  click("Restore: Old, Ayo");
  expect((await screen.findByRole("alert")).textContent).toBe("Name in use");
  fireEvent.change(screen.getByRole("combobox", { name: "Show" }), {
    target: { value: "" },
  });
  expect(screen.queryByText("Old")).toBeNull();
});

test("a squad without builds says what to do, and a failed load can be retried", async () => {
  open("builds", [], {
    "GET /squads/s/members": [
      { status: 500, body: { type: "internal", title: "Trouble", errors: [] } },
    ],
  });
  expect(await screen.findByText("Trouble")).toBeTruthy();
  click("Try again");
  expect(await screen.findByText(/No builds yet/)).toBeTruthy();
});

test("the shooting table shows per-game shooting and how many games a value rests on", async () => {
  const m = (value: number | null, sample_size: number) => ({
    value,
    sample_size,
    reliability: "low",
    estimate: false,
    unavailable_reason: value === null ? "not_recorded" : null,
  });
  open("builds?view=shooting", [build], {
    "GET /squads/s/analytics/builds": [
      {
        status: 200,
        body: {
          names: {
            players: { "1": "Ayo" },
            builds: {
              b: {
                player_id: "1",
                nickname: "Sniper",
                position: "SG",
                archived: false,
              },
            },
          },
          data: {
            metric: "win_rate",
            total: 1,
            items: [
              {
                id: "b",
                rank: 1,
                record: {
                  games: 6,
                  wins: 4,
                  losses: 2,
                  win_rate: m(4 / 6, 6),
                  adjusted_win_rate: 0.6,
                  interval: { low: 0.3, high: 0.9 },
                },
                metrics: {
                  fgm: m(8.5, 6),
                  two_pct: m(0.5, 6),
                  three_made: m(2, 5),
                  ftm: m(null, 0),
                },
              },
            ],
          },
        },
      },
    ],
  });
  const table = await screen.findByRole("region", {
    name: "Shooting by build",
  });
  const row = (await within(table).findAllByRole("row"))[1];
  const cells = [...(row?.querySelectorAll("td") ?? [])].map(
    (c) => c.textContent,
  );
  // The build names the row; then G, FGM, FGA, FG%, 3PM, 3PA, 3P%, 2PM, 2PA, 2P%, eFG%, FTM, FTA, FT%.
  expect(within(row as HTMLElement).getByRole("rowheader").textContent).toMatch(
    /^Sniper/,
  );
  expect(cells).toEqual([
    "6",
    "8.5",
    "Not recorded",
    "Not recorded",
    "2.0 in 5",
    "Not recorded",
    "Not recorded",
    "Not recorded",
    "Not recorded",
    "50.0%",
    "Not recorded",
    "Not recorded",
    "Not recorded",
    "Not recorded",
  ]);
});
