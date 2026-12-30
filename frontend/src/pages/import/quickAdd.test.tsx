import {
  createEvent,
  fireEvent,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";

import type { Finding, GameDraft, GameIngestion } from "../../api/client";
import { open, problem } from "../../test-server";
import { counts, emptyGame, toTexts } from "./gameDraft";
import { needsFullReview, valuesToCheck } from "./QuickAdd";

afterEach(() => vi.unstubAllGlobals());

const row = "participants[0]";
const finding = (
  field: string,
  severity: Finding["severity"] = "blocking",
): Finding => ({ field, code: "x", message: `Look at ${field}`, severity });

/** A clean reading: one of our players, four AI teammates and five opponents. */
function reading(change: (now: GameIngestion, draft: GameDraft) => void) {
  const draft = structuredClone(emptyGame);
  Object.assign(draft, { our_score: 72, opponent_score: 61, result: "win" });
  draft.quarters = { ours: [18, 18, 18, 18], opponent: [15, 15, 15, 16] };
  draft.participants.forEach((p, i) => {
    p.gamertag = i === 0 ? "Guard_One" : i < 5 ? "AI Player" : `Rival_${i}`;
    p.is_ai = i > 0 && i < 5;
    if (i === 0) Object.assign(p, { player_id: "1", build_id: "a" });
    for (const { key } of counts) p.stats[key] = 1;
  });
  const now: GameIngestion = {
    id: "i",
    edition: "nba2k27",
    status: "needs_review",
    revision: 0,
    upload_ids: ["u"],
    extraction: { payload: {}, error: null },
    draft,
    findings: [],
    suggestions: draft.participants.map((_, i) => ({
      match: {
        status: i === 0 ? "matched" : "opponent",
        player_id: i === 0 ? "1" : null,
        reason: "",
        candidates: [],
      },
      build:
        i === 0
          ? {
              build_id: "a",
              confidence: "medium",
              reasons: ["Used at PG before"],
              options: ["a", "b"].map((id) => ({
                build_id: id,
                nickname: `Build ${id}`,
                position: "PG",
                height_in: null,
                overall: null,
                games: 1,
              })),
            }
          : null,
    })),
    changes: [],
    duplicates: [],
    unsure: [],
  };
  change(now, draft);
  return now;
}

const values = (change: Parameters<typeof reading>[0]) => {
  const now = reading(change);
  return valuesToCheck(now, toTexts(now.draft ?? emptyGame));
};

test("only doubtful and blank values, and those with a finding, are asked for", () => {
  expect(values(() => {})).toEqual([]);
  expect(
    values((now, draft) => {
      const [first] = draft.participants;
      if (first) first.stats.fga = null;
      draft.quarters.opponent = [15, null, 15, 16];
      draft.opponent_name = null; // rarely known, so not asked for
      now.unsure = [`${row}.stats.pts`, `${row}.gamertag`];
      now.findings = [
        finding("team_stats.ours.tov", "warning"),
        finding(`${row}.build_id`), // has its own control
      ];
    }),
  ).toEqual([
    "quarters.opponent[1]",
    `${row}.gamertag`,
    `${row}.stats.pts`,
    `${row}.stats.fga`,
    "team_stats.ours.tov",
  ]);
  expect(
    values((_, draft) =>
      Object.assign(draft, { our_score: null, result: null }),
    ),
  ).toEqual(["our_score", "result"]);
});

test.each<[string, Parameters<typeof reading>[0], RegExp | undefined]>([
  ["a clean reading", () => {}, undefined],
  [
    "a missing build, which the panel asks for",
    (now) => (now.findings = [finding(`${row}.build_id`)]),
    undefined,
  ],
  [
    "values entered by hand",
    (now) => (now.extraction.payload = null),
    /couldn't be read/,
  ],
  [
    "unknown sides",
    (now) =>
      (now.findings = [
        { ...finding("participants", "warning"), code: "side_unread" },
      ]),
    /which team/,
  ],
  ["a missing row", (_, draft) => draft.participants.pop(), /five rows/],
  [
    "a possible duplicate",
    (now) =>
      (now.duplicates = [{ game_id: "g", created_at: "", exact: false }]),
    /already be recorded/,
  ],
  [
    "an unknown player",
    (now) => {
      const match = now.suggestions?.[0]?.match;
      if (match) match.player_id = null;
    },
    /Guard_One isn't recognised/,
  ],
  [
    "somebody chosen without an exact gamertag",
    (_, draft) => {
      const [first] = draft.participants;
      if (first) first.player_id = "2";
    },
    /Guard_One isn't recognised/,
  ],
  [
    "a problem without a box",
    (now) => (now.findings = [finding(`${row}.player_id`)]),
    /Look at/,
  ],
])("the full review takes over for %s", (_, change, expected) => {
  const reason = needsFullReview(reading(change));
  if (expected) expect(reason).toMatch(expected);
  else expect(reason).toBeUndefined();
});

const image = (name = "NBA 2K27-2026_12_20-05_36_01.png", type = "image/png") =>
  new File(["x"], name, { type });
const press = (name: string | RegExp) =>
  fireEvent.click(screen.getByRole("button", { name }));
const uploads = (sent: { request: string }[]) =>
  sent.filter((s) => s.request === "POST /squads/s/ingestions").length;

/** Opens the panel on a server that reads every image as this. */
async function panel(
  now: GameIngestion,
  answers: Record<string, () => unknown> = {},
) {
  let current = now;
  const sent = open("/nowhere", {
    "POST /squads/s/ingestions": () => ({ id: "i" }),
    "GET /squads/s/ingestions/i": () => current,
    "PUT /squads/s/ingestions/i/draft": () => {
      const body = sent.at(-1)?.body as { draft: GameDraft };
      current = {
        ...current,
        revision: current.revision + 1,
        draft: body.draft,
      };
      return current;
    },
    "POST /squads/s/ingestions/i/confirm": () => ({
      id: "g",
      result: "win",
      our_score: 72,
      opponent_score: 61,
    }),
    "GET /squads/s/analytics/overview": () => ({
      data: { record: { games: 11, wins: 6, losses: 5 } },
    }),
    ...answers,
  });
  fireEvent.click(await screen.findByRole("button", { name: /^Add game/ }));
  return sent;
}
const paste = (...files: File[]) => {
  const event = createEvent.paste(document.body);
  Object.defineProperty(event, "clipboardData", { value: { files } });
  fireEvent(document.body, event);
};

test("a pasted game is checked, added and followed by the next", async () => {
  const sent = await panel(
    reading((now, draft) => {
      const [first] = draft.participants;
      if (first) first.stats.fga = null;
      now.findings = [finding("team_stats.ours.tov", "warning")];
    }),
  );
  paste(image());
  const missing = await screen.findByLabelText<HTMLInputElement>(
    "Field goals attempted, Guard_One",
  );
  expect(screen.getByRole("heading", { name: "Win, 72–61" })).toBeTruthy();
  expect(screen.getByText("2 values to check")).toBeTruthy();
  expect(screen.getByText(/^2 still blank/)).toBeTruthy();
  const dialog = within(screen.getByRole("dialog"));
  const add = dialog.getByRole<HTMLButtonElement>("button", {
    name: "Add game",
  });
  expect(add.disabled).toBe(true); // the warning is not accepted yet

  fireEvent.change(missing, { target: { value: "O" } });
  expect(missing.value).toBe("");
  fireEvent.change(missing, { target: { value: "9" } });
  expect(missing.isConnected).toBe(true); // a filled box stays
  fireEvent.change(screen.getByLabelText("Build, Guard_One"), {
    target: { value: "b" },
  });
  // Only our own player has the choice, not the AI players or opponents.
  const [left, ...others] =
    screen.getAllByLabelText<HTMLSelectElement>(/^Left early/);
  expect(others).toHaveLength(0);
  expect(left?.value).toBe("");
  fireEvent.change(left as HTMLElement, { target: { value: "graded_out" } });
  fireEvent.click(screen.getByRole("checkbox", { name: /I checked these/ }));
  expect(add.disabled).toBe(false);
  fireEvent.click(add);
  fireEvent.click(add);

  expect(await screen.findByText("You're now 6–5.")).toBeTruthy();
  expect(screen.getByRole("heading", { name: "Added: win, 72–61" })).toBe(
    document.activeElement,
  );
  const confirms = sent.filter((s) => s.request.endsWith("/confirm"));
  expect(confirms.map((s) => s.body)).toEqual([
    { revision: 1, acknowledged_warnings: ["team_stats.ours.tov:x"] },
  ]);
  const saved = sent.find((s) => s.request.startsWith("PUT"))?.body as {
    draft: GameDraft;
  };
  expect(saved.draft.participants[0]).toMatchObject({
    build_id: "b",
    left_early: "graded_out",
  });
  expect(saved.draft.participants[1]?.left_early).toBeNull();
  expect(saved.draft.participants[0]?.stats.fga).toBe(9);
  expect(saved.draft.team_stats.ours.tov).toBeNull(); // blank is never 0

  press("Add the next game");
  expect(screen.getByLabelText(/^Paste, drop or choose/)).toBeTruthy();
});

test("a name without a date is pointed out before anything is sent", async () => {
  const sent = await panel(reading(() => {}));
  paste(image("notes.txt", "text/plain"));
  expect((await screen.findByRole("alert")).textContent).toContain("notes.txt");
  paste(...Array.from({ length: 5 }, () => image()));
  await screen.findByText(/At most 4 images/);
  paste(image("image.png"));
  await screen.findByText(/doesn't say when the game was played/);
  expect(uploads(sent)).toBe(0);
  press("Add without a date");
  expect(await screen.findByText("Every value was read clearly")).toBeTruthy();
  expect(uploads(sent)).toBe(1);
});

test("a refused upload says why, and another image can follow", async () => {
  await panel(
    reading(() => {}),
    {
      "POST /squads/s/ingestions": () =>
        problem(415, {
          type: "unsupported_image",
          title: "Not an image",
          errors: [{ field: "images[0]", code: "x", message: "It is broken" }],
        }),
    },
  );
  paste(image());
  expect(await screen.findByText("It is broken")).toBeTruthy();
  expect(screen.getByLabelText(/^Paste, drop or choose/)).toBeTruthy();
});

test("a draft that can't be saved keeps the panel open and blocks adding", async () => {
  await panel(
    reading((now) => (now.unsure = [`${row}.stats.pts`])),
    {
      "PUT /squads/s/ingestions/i/draft": () =>
        problem(500, { type: "internal", title: "Out of order", errors: [] }),
    },
  );
  paste(image());
  const points =
    await screen.findByLabelText<HTMLInputElement>("Points, Guard_One");
  fireEvent.change(points, { target: { value: "9" } });
  press("See every value");
  expect(await screen.findByText("Not saved. Out of order")).toBeTruthy();
  press("Finish later");
  await waitFor(() => expect(points.value).toBe("9"));
  expect(
    within(screen.getByRole("dialog")).getByRole<HTMLButtonElement>("button", {
      name: "Add game",
    }).disabled,
  ).toBe(true);
});

test("the full review opens with what was typed", async () => {
  await panel(reading((now) => (now.unsure = [`${row}.stats.pts`])));
  paste(image());
  fireEvent.change(await screen.findByLabelText("Points, Guard_One"), {
    target: { value: "33" },
  });
  press("See every value");
  await screen.findByRole("heading", { level: 1, name: "Check game" });
  expect(
    screen.getByLabelText<HTMLInputElement>("Points, Guard_One").value,
  ).toBe("33");
  expect(screen.queryByRole("dialog")).toBeNull();
});

test("waiting screenshots are counted on the button", async () => {
  await panel(
    reading(() => {}),
    {
      "GET /squads/s/ingestions": () => ({ items: [], total: 2 }),
    },
  );
  const link = await screen.findByRole("link", {
    name: "2 screenshots waiting",
  });
  expect(link.getAttribute("href")).toBe("/squads/s/import");
});
