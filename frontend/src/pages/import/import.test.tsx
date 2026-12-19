import {
  createEvent,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { App } from "../../App";
import type { GameDraft, GameIngestion } from "../../api/client";
import { emptyGame, swapSides, toDraft, toTexts } from "./gameDraft";

afterEach(() => vi.unstubAllGlobals());

const problem = (status: number, body: object) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/problem+json" },
  });

/** Opens a page on a server that gives these answers and remembers what was sent to it. */
function open(path: string, answers: Record<string, () => unknown>) {
  const sent: { request: string; body: unknown }[] = [];
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    const request = `${init.method ?? "GET"} ${url.replace("/api/v1", "").replace(/\?.*/, "")}`;
    const body: unknown =
      typeof init.body === "string" ? JSON.parse(init.body) : init.body;
    sent.push({ request, body });
    const standard: Record<string, () => unknown> = {
      "GET /squads": () => ({ items: [{ id: "s", name: "Squad" }] }),
      "GET /squads/s/members": () => ({
        items: [
          { player_id: "1", display_name: "Ayo" },
          { player_id: "2", display_name: "Bea" },
        ],
      }),
      "GET /squads/s/ingestions": () => ({ items: [], total: 0 }),
    };
    const answer = (answers[request] ?? standard[request])?.();
    return Promise.resolve(
      answer instanceof Response ? answer : Response.json(answer ?? {}),
    );
  });
  render(
    <MemoryRouter initialEntries={[`/squads/s${path}`]}>
      <App />
    </MemoryRouter>,
  );
  return sent;
}

const file = (name: string, type = "image/png") =>
  new File(["x"], name, { type });
const names = () =>
  within(screen.getByRole("list", { name: "Chosen images" }))
    .getAllByRole("listitem")
    .map((li) => li.firstChild?.textContent);

test("images are chosen, dropped, pasted, ordered and removed", async () => {
  const sent = open("/import", {
    "POST /squads/s/ingestions": () =>
      problem(415, {
        type: "unsupported_image",
        title: "Not an image",
        errors: [{ field: "images[0]", code: "x", message: "c.png: broken" }],
      }),
  });
  const input = await screen.findByLabelText("Screenshots of one game");
  fireEvent.change(input, {
    target: { files: [file("a.png"), file("notes.txt", "text/plain")] },
  });
  expect(screen.getByRole("alert").textContent).toBe(
    "notes.txt: not a PNG, JPEG or WebP image",
  );
  fireEvent.drop(input, { dataTransfer: { files: [file("b.png")] } });
  const paste = createEvent.paste(input);
  Object.defineProperty(paste, "clipboardData", {
    value: { files: [file("c.png")] },
  });
  fireEvent(input, paste);
  await waitFor(() =>
    expect(names()).toEqual(["1. a.png", "2. b.png", "3. c.png"]),
  );

  fireEvent.click(screen.getByRole("button", { name: "Move up: c.png" }));
  fireEvent.click(screen.getByRole("button", { name: "Remove: a.png" }));
  expect(names()).toEqual(["1. c.png", "2. b.png"]);
  fireEvent.click(screen.getByRole("button", { name: "Upload" }));
  expect((await screen.findByRole("alert")).textContent).toBe("c.png: broken");
  const form = sent.find((s) => s.request.startsWith("POST"))?.body as FormData;
  expect(form.get("kind")).toBe("game");
  expect(form.getAll("images").map((f) => (f as File).name)).toEqual([
    "c.png",
    "b.png",
  ]);
  expect(names()).toHaveLength(2); // a refusal keeps the choice
});

test("a repeated image opens the earlier game and says so", async () => {
  const earlier = {
    id: "i",
    status: "confirmed",
    game_id: "g",
    upload_ids: [],
    extraction: {},
  };
  open("/import", {
    "POST /squads/s/ingestions": () => ({ ...earlier, repeated: true }),
    "GET /squads/s/ingestions/i": () => earlier,
  });
  fireEvent.change(await screen.findByLabelText("Screenshots of one game"), {
    target: { files: [file("a.png")] },
  });
  fireEvent.click(screen.getByRole("button", { name: "Upload" }));
  expect(await screen.findByText(/uploaded one of these images/)).toBeTruthy();
  const link = await screen.findByRole("link", { name: "Open the game" });
  expect(link.getAttribute("href")).toBe("/squads/s/games/g");
});

test("waiting screenshots are listed with their status", async () => {
  open("/import", {
    "GET /squads/s/ingestions": () => ({
      total: 2,
      items: [
        ["1", "game", "needs_review"],
        ["2", "build", "extraction_failed"],
      ].map(([id, kind, status]) => ({
        id,
        kind,
        status,
        upload_ids: ["u"],
        created_at: "2027-01-01T10:00:00Z",
      })),
    }),
  });
  expect(await screen.findByText("Ready to check")).toBeTruthy();
  expect(screen.getByText("Could not be read")).toBeTruthy();
  expect(
    screen
      .getAllByRole("link", { name: /^Open: / })
      .map((a) => a.getAttribute("href")),
  ).toEqual(["/squads/s/import/1", "/squads/s/builds/import/2"]);
});

test("a failed reading can be tried again, and asking stops when it ends", async () => {
  let status = "extraction_failed";
  let reads = 0;
  const sent = open("/import/i", {
    "GET /squads/s/ingestions/i": () => {
      reads++;
      if (status === "extracting" && reads > 2) status = "discarded";
      return { id: "i", status, extraction: { error: "Too dark" } };
    },
    "POST /squads/s/ingestions/i/extractions": () => {
      status = "extracting";
      return {};
    },
  });
  expect(await screen.findByText("Too dark")).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Read it again" }));
  expect(await screen.findByText(/Reading the screenshot/)).toBeTruthy();
  await screen.findByText(/was discarded/, undefined, { timeout: 3000 });
  const seen = sent.length;
  await new Promise((r) => setTimeout(r, 1200));
  expect(sent).toHaveLength(seen);
});

const build = (id: string, position: string) => ({
  build_id: id,
  nickname: `Build ${id}`,
  position,
  height_in: 79,
  overall: 99,
  games: 0,
});
const match = {
  status: "unknown",
  player_id: null,
  reason: "",
  candidates: [],
};

function review(answers: Record<string, () => unknown> = {}) {
  const draft = structuredClone(emptyGame);
  const [first, second] = draft.participants;
  if (!first || !second) throw new Error("no rows");
  Object.assign(first, { gamertag: "Guard_One", player_id: "1" });
  first.stats.pts = 0;
  second.gamertag = "Bea_O";
  let now: GameIngestion = {
    id: "i",
    edition: "nba2k27",
    status: "needs_review",
    revision: 0,
    upload_ids: ["u"],
    extraction: { payload: {}, error: null },
    draft,
    findings: [
      {
        field: "participants[0].build_id",
        code: "required",
        message: "Choose the build",
        severity: "blocking",
      },
      {
        field: "participants[1].player_id",
        code: "no_player",
        message: "Nobody is chosen",
        severity: "warning",
      },
    ],
    suggestions: draft.participants.map((_, i) => ({
      match:
        i === 1
          ? {
              ...match,
              status: "similar",
              reason: "Similar",
              candidates: [
                { player_id: "2", display_name: "Bea", gamertag: "Bea_0" },
              ],
            }
          : match,
      build:
        i === 0
          ? {
              build_id: null,
              confidence: "low",
              reasons: ["2 builds have the position PG"],
              options: [build("a", "PG"), build("b", "PG")],
            }
          : null,
    })),
    changes: [{ field: "our_score", before: 70, after: null }],
    duplicates: [],
    unsure: ["participants[0].gamertag"],
  };
  const sent = open("/import/i", {
    "GET /squads/s/ingestions/i": () => now,
    "PUT /squads/s/ingestions/i/draft": () => {
      const body = sent.at(-1)?.body as { draft: GameDraft };
      now = {
        ...now,
        revision: now.revision + 1,
        draft: body.draft,
        findings: (now.findings ?? []).filter(
          (f) =>
            f.severity === "warning" || !body.draft.participants[0]?.build_id,
        ),
      };
      return now;
    },
    "POST /squads/s/ingestions/i/confirm": () => ({ id: "g" }),
    ...answers,
  });
  return sent;
}
const box = (name: string) =>
  screen.findByRole<HTMLInputElement>("textbox", { name });
const add = () =>
  screen.getByRole<HTMLButtonElement>("button", { name: "Add game" });

test("empty differs from zero, and changed or unsure values say so", async () => {
  review();
  const zero = await box("Points, Guard_One");
  const empty = await box("Rebounds, Guard_One");
  expect([zero.value, empty.value, empty.placeholder]).toEqual(["0", "", "?"]);
  expect(empty.className).toContain("border-dashed");
  expect(zero.className).not.toContain("border-dashed");
  const note = async (name: string) =>
    document.getElementById(
      (await box(name)).getAttribute("aria-describedby") ?? "",
    )?.textContent;
  expect(await note("Final score, Your team")).toBe("was 70");
  expect(await note("Gamertag, Guard_One")).toBe("unsure");
});

test("doubtful players and builds need a choice before the game is added", async () => {
  const sent = review();
  await box("Points, Guard_One");
  const choice = (name: string) =>
    screen.getByRole<HTMLSelectElement>("combobox", { name });
  expect(choice("Player, Bea_O").value).toBe("");
  expect(choice("Build, Guard_One").value).toBe("");
  expect(add().disabled).toBe(true);

  fireEvent.click(screen.getByRole("button", { name: "It is Bea (Bea_0)" }));
  expect(choice("Player, Bea_O").value).toBe("2");
  fireEvent.change(choice("Build, Guard_One"), { target: { value: "b" } });
  fireEvent.click(screen.getByRole("checkbox", { name: /I checked these/ }));
  await waitFor(() => expect(add().disabled).toBe(false));
  fireEvent.click(add());
  await waitFor(() =>
    expect(sent.some((s) => s.request.endsWith("/confirm"))).toBe(true),
  );
  expect(sent.find((s) => s.request.endsWith("/confirm"))?.body).toEqual({
    revision: 1,
    acknowledged_warnings: ["participants[1].player_id:no_player"],
  });
  const saved = sent.find((s) => s.request.startsWith("PUT"))?.body as {
    draft: GameDraft;
  };
  expect(saved.draft.participants[0]).toMatchObject({
    build_id: "b",
    slot: 1,
    is_ai: false,
  });
  expect(saved.draft.participants[0]?.stats).toMatchObject({
    pts: 0,
    reb: null,
  });
});

test("somebody else's newer draft is never replaced silently", async () => {
  review({
    "PUT /squads/s/ingestions/i/draft": () =>
      problem(409, {
        type: "revision_conflict",
        title: "Someone saved a newer draft.",
        errors: [],
      }),
  });
  fireEvent.change(await box("Points, Guard_One"), { target: { value: "9" } });
  expect((await screen.findByRole("alert")).textContent).toContain("Not saved");
  expect((await box("Points, Guard_One")).value).toBe("9");
  expect(add().disabled).toBe(true);
});

test("the teams can be swapped without losing a number", () => {
  const draft = structuredClone(emptyGame);
  draft.our_score = 50;
  draft.result = "loss";
  draft.team_stats.ours.pts = 50;
  draft.quarters.opponent = [1];
  draft.quarters.ours = [2];
  const texts = toTexts(draft);
  const swapped = toDraft(draft, swapSides(texts));
  expect(swapped).toMatchObject({
    our_score: null,
    opponent_score: 50,
    result: "win",
    quarters: { ours: [1], opponent: [2] },
  });
  expect(swapped.team_stats.opponent.pts).toBe(50);
  expect(swapped.participants[0]?.side).toBe("opponent");
  expect(toDraft(draft, swapSides(swapSides(texts)))).toEqual(draft);
  expect(() => toDraft(draft, { ...texts, our_score: "5O" })).toThrow();
});
