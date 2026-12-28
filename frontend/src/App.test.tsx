import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { App } from "./App";
import { open as serve, problem } from "./test-server";

afterEach(() => vi.unstubAllGlobals());

const squad = (id: string, name: string) => ({ id, name });

function open(path: string, ...squads: { id: string; name: string }[]) {
  vi.stubGlobal("fetch", () =>
    Promise.resolve(Response.json({ items: squads, total: squads.length })),
  );
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
}

const heading = async (name: string) =>
  expect(await screen.findByRole("heading", { level: 1, name })).toBeTruthy();

test("opens the first squad and moves between sections", async () => {
  open("/", squad("a", "Alpha"));
  await heading("Overview");
  expect(
    screen
      .getAllByRole("link", { name: "Overview" })
      .every((l) => l.getAttribute("aria-current") === "page"),
  ).toBe(true);
  const [settings] = screen.getAllByRole("link", { name: "Settings" });
  if (!settings) throw new Error("no link to Settings");
  fireEvent.click(settings);
  await heading("Settings");
  expect(
    screen
      .getAllByRole("link", { name: "Settings" })
      .every((l) => l.getAttribute("aria-current") === "page"),
  ).toBe(true);
});

test("an address that ends in a slash also shows Overview as current", async () => {
  open("/squads/a/", squad("a", "Alpha"));
  await heading("Overview");
  expect(
    screen
      .getAllByRole("link", { name: "Overview" })
      .every((l) => l.getAttribute("aria-current") === "page"),
  ).toBe(true);
});

test("a squad is renamed, and another one is added", async () => {
  const sent = serve("/settings", {
    "PATCH /squads/s": () => ({}),
    "POST /squads": () =>
      problem(422, {
        errors: [{ field: "name", code: "required", message: "Required" }],
      }),
  });
  const name = await screen.findByLabelText<HTMLInputElement>("Squad name");
  fireEvent.change(name, { target: { value: "Renamed" } });
  fireEvent.click(screen.getByRole("button", { name: "Save name" }));
  expect(await screen.findByText("The name was saved.")).toBeTruthy();
  expect(sent).toContainEqual({
    request: "PATCH /squads/s",
    body: { name: "Renamed" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Add a squad" }));
  fireEvent.click(screen.getByRole("button", { name: "Create squad" }));
  expect(await screen.findByText("Required")).toBeTruthy();
  expect(
    screen.getByLabelText("Name of the new squad").getAttribute("aria-invalid"),
  ).toBe("true");
});

test("a link to one squad opens that squad, and another can be chosen", async () => {
  open("/squads/b/games", squad("a", "Alpha"), squad("b", "Beta"));
  await heading("Games");
  const picker = screen.getByRole<HTMLSelectElement>("combobox", {
    name: "Squad",
  });
  expect(picker.value).toBe("b");
  fireEvent.change(picker, { target: { value: "a" } });
  await heading("Overview");
  expect(
    screen.getByRole<HTMLSelectElement>("combobox", { name: "Squad" }).value,
  ).toBe("a");
});

test("unknown pages and squads say so", async () => {
  open("/squads/a/nowhere", squad("a", "Alpha"));
  await heading("Page not found");
  cleanup();
  open("/squads/zzz", squad("a", "Alpha"));
  await heading("Squad not found");
});

test("having no squad is not an error", async () => {
  open("/");
  await heading("Create your squad");
});

test("an unreachable API is explained and can be retried", async () => {
  let up = false;
  vi.stubGlobal("fetch", () =>
    up
      ? Promise.resolve(Response.json({ items: [squad("a", "Alpha")] }))
      : Promise.reject(new TypeError("refused")),
  );
  render(
    <MemoryRouter>
      <App />
    </MemoryRouter>,
  );
  expect((await screen.findByRole("alert")).textContent).toContain(
    "can't reach its server",
  );
  up = true;
  fireEvent.click(screen.getByRole("button", { name: "Try again" }));
  await heading("Overview");
});
