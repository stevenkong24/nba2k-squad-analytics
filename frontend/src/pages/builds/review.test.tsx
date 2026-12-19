import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { App } from "../../App";
import type { BuildDraft, Ingestion } from "../../api/client";

afterEach(() => vi.unstubAllGlobals());

const draft: BuildDraft = {
  player_id: null,
  nickname: "Floor General",
  position: "PG",
  height_in: 75,
  weight_lb: 190,
  wingspan_in: null,
  overall: 90,
  attributes: { charm: 83, aura: 70 },
};
const high = { confidence: "high" as const };
const ingestion: Ingestion = {
  id: "i",
  edition: "nba2k27",
  status: "needs_review",
  revision: 0,
  upload_ids: ["u"],
  extraction: {
    error: null,
    payload: {
      gamertag: { value: "Guard_One", ...high },
      name: { value: "Floor General", ...high },
      position: { value: "PG", ...high },
      height_in: { value: 75, ...high },
      weight_lb: { value: 190, ...high },
      wingspan_in: { value: null, confidence: "low" },
      overall: { value: 90, ...high },
      attributes: {
        charm: { value: 83, confidence: "low" },
        aura: { value: 70, ...high },
      },
    },
  },
  draft,
  findings: [
    {
      field: "player_id",
      code: "required",
      message: "Choose a player",
      severity: "blocking",
    },
    {
      field: "wingspan_in",
      code: "missing",
      message: "No value",
      severity: "warning",
    },
  ],
};

type Sent = { request: string; body: unknown };

/** Opens the review of an ingestion on a server that keeps the draft. */
function open(start: Ingestion, refuse?: object) {
  let now = start;
  const sent: Sent[] = [];
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    const path = url.replace("/api/v1", "").replace(/\?.*/, "");
    const request = `${init.method ?? "GET"} ${path}`;
    const body: unknown =
      typeof init.body === "string" ? JSON.parse(init.body) : init.body;
    if (init.method !== "GET") sent.push({ request, body });
    if (request === "PUT /squads/s/ingestions/i/draft") {
      if (refuse)
        return Promise.resolve(
          new Response(JSON.stringify(refuse), {
            status: 409,
            headers: { "Content-Type": "application/problem+json" },
          }),
        );
      const saved = (body as { draft: BuildDraft }).draft;
      now = {
        ...now,
        status: "needs_review",
        revision: now.revision + 1,
        draft: saved,
        findings: (ingestion.findings ?? []).filter(
          (f) => saved[f.field as "player_id" | "wingspan_in"] === null,
        ),
      };
    }
    const found: Record<string, object> = {
      "GET /squads": { items: [{ id: "s", name: "Squad" }] },
      "GET /squads/s/members": {
        items: [{ player_id: "1", display_name: "Ayo" }],
      },
      "GET /players/1/builds": { items: [] },
      "GET /editions/nba2k27/attributes": {
        items: ["charm", "aura"].map((key) => ({
          key,
          label: key,
          category: "style",
          min: 25,
          max: 99,
        })),
      },
      "POST /squads/s/ingestions/i/confirm": { nickname: "Floor General" },
    };
    return Promise.resolve(Response.json(found[request] ?? now));
  });
  render(
    <MemoryRouter initialEntries={["/squads/s/builds/import/i"]}>
      <App />
    </MemoryRouter>,
  );
  return sent;
}
const box = (name: string) =>
  screen.findByRole<HTMLInputElement>("textbox", { name });
const hint = async (name: string) =>
  document.getElementById(
    (await box(name)).getAttribute("aria-describedby")?.split(" ")[0] ?? "",
  )?.textContent;
const add = () =>
  screen.getByRole<HTMLButtonElement>("button", { name: "Add build" });

test("doubtful, missing and edited values say so in words", async () => {
  const sent = open(ingestion);
  expect(await hint("charm")).toBe("Check: unsure");
  expect(await hint("Wingspan (feet and inches)")).toBe("Check: not readable");
  expect(await hint("aura")).toBeUndefined();
  fireEvent.change(await box("aura"), { target: { value: "75" } });
  expect(await hint("aura")).toBe("Edited. Read as 70");
  await waitFor(() => expect(sent).toHaveLength(1)); // before the next test's server takes over
});

test("adding waits for the player and for accepting the warnings", async () => {
  const sent = open(ingestion);
  await box("charm");
  expect(add().disabled).toBe(true);
  fireEvent.change(screen.getByRole("combobox", { name: "Player" }), {
    target: { value: "1" },
  });
  await waitFor(() => expect(screen.queryByText(/Needed before/)).toBeNull());
  expect(add().disabled).toBe(true);
  fireEvent.click(screen.getByRole("checkbox"));
  expect(add().disabled).toBe(false);

  // The last change is sent even when the button is pressed at once.
  fireEvent.change(await box("charm"), { target: { value: "85" } });
  fireEvent.click(add());
  expect(await screen.findByText("Floor General was added.")).toBeTruthy();
  expect(sent.map((s) => s.request)).toEqual([
    "PUT /squads/s/ingestions/i/draft",
    "PUT /squads/s/ingestions/i/draft",
    "POST /squads/s/ingestions/i/confirm",
  ]);
  expect(sent[1]?.body).toMatchObject({
    revision: 1,
    draft: { player_id: "1", attributes: { charm: 85, aura: 70 } },
  });
  expect(sent[2]?.body).toEqual({
    revision: 2,
    acknowledged_warnings: ["wingspan_in:missing"],
  });
});

test("text that is not a number is not sent and blocks adding", async () => {
  const sent = open(ingestion);
  fireEvent.change(await box("charm"), { target: { value: "8O" } });
  expect(await screen.findByText("charm: Must be a whole number")).toBeTruthy();
  expect(sent).toEqual([]);
  fireEvent.change(await box("charm"), { target: { value: "80" } });
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(screen.queryByText(/whole number/)).toBeNull();
});

test("somebody else's newer draft is never replaced silently", async () => {
  open(ingestion, {
    type: "revision_conflict",
    title: "Someone saved a newer draft.",
    errors: [],
  });
  fireEvent.change(await box("charm"), { target: { value: "84" } });
  expect((await screen.findByRole("alert")).textContent).toContain("Not saved");
  expect((await box("charm")).value).toBe("84");
  fireEvent.click(screen.getByRole("button", { name: /Load the newer draft/ }));
  await waitFor(async () => expect((await box("charm")).value).toBe("83"));
});

test("a failed reading can be continued by hand", async () => {
  open({
    ...ingestion,
    status: "extraction_failed",
    draft: null,
    findings: null,
    extraction: { payload: null, error: "This is a box score" },
  });
  expect(await screen.findByText("This is a box score")).toBeTruthy();
  fireEvent.click(
    screen.getByRole("button", { name: "Enter the values by hand" }),
  );
  expect((await box("charm")).value).toBe("");
});
