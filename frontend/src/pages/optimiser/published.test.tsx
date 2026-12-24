import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Outlet, Route, Routes } from "react-router";
import { expect, test, vi } from "vitest";

import { load } from "../../published/answers";
import { recommendKey } from "../../published/bundle";
import { OptimiserPage } from "./OptimiserPage";

vi.mock("../../published/mode", () => ({ readOnly: true }));

const ids = ["1", "2", "3", "4"];
const nobody = {
  weights: {},
  games: 3,
  opponents: null,
  candidates: 120,
  historical: [],
  historical_total: 0,
  projections: [],
  projection_total: 0,
  insufficient_total: 120,
  reason: "None of the 120 possible lineups has enough evidence.",
};

function open(query: string) {
  load({
    published_at: "2026-12-24T00:00:00Z",
    months: {},
    pool: [{ players: {}, builds: {} }],
    reports: {
      [recommendKey("/squads/s", "balanced", ids)]: { names: 0, data: nobody },
    },
    answers: {
      "/squads/s/members": {
        items: ids.map((id) => ({ player_id: id, display_name: `P${id}` })),
      },
      ...Object.fromEntries(
        ids.map((id) => [
          `/players/${id}/builds?include_archived=true`,
          { items: [] },
        ]),
      ),
      "/optimiser/setup": { components: [], presets: {} },
    },
  });
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <MemoryRouter initialEntries={[`/${query}`]}>
        <Routes>
          <Route element={<Outlet context={{ id: "s", name: "Squad" }} />}>
            <Route path="/" element={<OptimiserPage />} />
          </Route>
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

test("the published page offers four players and a preset only", async () => {
  open("?p1=4&p2=3&p3=2&p4=1");
  fireEvent.click(
    await screen.findByRole("button", { name: "Find the best lineups" }),
  );
  expect(await screen.findByText(nobody.reason)).toBeTruthy();
  expect(screen.getByText(/need the app itself/)).toBeTruthy();
  expect(screen.queryByRole("checkbox")).toBeNull();
  expect(screen.queryByLabelText("Against a")).toBeNull();
  expect(screen.queryByRole("option", { name: "Your own weights" })).toBeNull();
  expect(screen.queryByRole("button", { name: /^Rate/ })).toBeNull();
});

test("limits in a link from the app are not applied, because the page cannot show them", async () => {
  open("?p1=1&p2=2&p3=3&p4=4&s1=PG&b2=x&vs=C&weights=1,2&run=recommend");
  expect(await screen.findByText(nobody.reason)).toBeTruthy();
  expect(screen.getByLabelText<HTMLSelectElement>("What matters").value).toBe(
    "balanced",
  );
});

test("a group that was not published says so", async () => {
  open("?p1=1&p2=2&p3=3&p4=4&preset=offence&run=recommend");
  expect((await screen.findByRole("alert")).textContent).toContain(
    "these four",
  );
});
