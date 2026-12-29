import { render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { AppRouter } from "./AppRouter";
import { useUrlState } from "./urlState";

function Page() {
  const [params, set] = useUrlState();
  const ids = params.get("ids")?.split(",") ?? [];
  return (
    <>
      <button onClick={() => set({ position: "PG" })}>Position</button>
      <button onClick={() => set({ result: "won" })}>Result</button>
      <button onClick={() => set({ ids: [...ids, "1"].join(",") })}>One</button>
      <button onClick={() => set({ ids: [...ids, "2"].join(",") })}>Two</button>
      <output>{params.toString()}</output>
    </>
  );
}

// Testing Library's act() finishes every render before the next event, which hides what a browser does.
beforeEach(() => vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", false));
afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

/** Clicks one after the other, with no more time between them than two events in a browser have. */
async function click(...names: string[]) {
  for (const name of names) {
    screen.getByRole("button", { name }).click();
    await Promise.resolve();
  }
}

const address = () => Object.fromEntries(new URLSearchParams(location.search));

async function open(query: string) {
  window.history.replaceState(null, "", `/${query}`);
  render(<Page />, { wrapper: AppRouter });
  await screen.findByRole("button", { name: "Two" });
}

test("quick changes are all kept, and return to the first page", async () => {
  await open("?offset=25&sort=points");
  await click("Position", "Result");
  expect(address()).toEqual({ sort: "points", position: "PG", result: "won" });
});

test("quick additions to one list are all kept", async () => {
  await open("");
  await click("One", "Two");
  expect(address()).toEqual({ ids: "1,2" });
});

test("the back button undoes one change at a time", async () => {
  await open("?sort=points");
  await click("Position", "Result");
  window.history.back();
  await waitFor(() =>
    expect(screen.getByRole("status").textContent).toBe(
      "sort=points&position=PG",
    ),
  );
});
