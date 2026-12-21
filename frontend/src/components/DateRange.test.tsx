import { fireEvent, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";

import { noReport, open } from "../test-server";
import { rangeQuery, thisMonth, thisWeek } from "./DateRange";

afterEach(() => vi.unstubAllGlobals());

test("a range of days becomes local midnights, and the last day is included", () => {
  expect(
    rangeQuery(new URLSearchParams("from=2026-12-01&to=2026-12-07")),
  ).toEqual({
    from: new Date(2026, 11, 1).toISOString(),
    to: new Date(2026, 11, 8).toISOString(),
  });
  expect(rangeQuery(new URLSearchParams("to=2026-12-31"))).toEqual({
    to: new Date(2027, 0, 1).toISOString(),
  });
  for (const wrong of ["from=2026-02-30", "from=yesterday", "from="])
    expect(rangeQuery(new URLSearchParams(wrong))).toEqual({});
});

test("weeks start on Monday and months end on their last day", () => {
  const sunday = new Date(2026, 11, 20, 0, 36);
  expect(thisWeek(sunday)).toEqual({ from: "2026-12-14", to: "2026-12-20" });
  expect(thisWeek(new Date(2026, 11, 14))).toEqual({
    from: "2026-12-14",
    to: "2026-12-20",
  });
  expect(thisMonth(new Date(2027, 1, 10))).toEqual({
    from: "2027-02-01",
    to: "2027-02-28",
  });
});

test("a page sends its range with every report and says what it leaves out", async () => {
  const urls: string[] = [];
  open("/defence?from=2026-12-01&to=2026-12-07", {
    "GET /squads/s/analytics/matchups": () => noReport,
  });
  const served = globalThis.fetch;
  vi.stubGlobal("fetch", (u: string, i: RequestInit) => {
    urls.push(u);
    return served(u, i);
  });
  expect(
    await screen.findByText(/Games without a date are left out/),
  ).toBeTruthy();
  const from = encodeURIComponent(new Date(2026, 11, 1).toISOString());
  const to = encodeURIComponent(new Date(2026, 11, 8).toISOString());
  await vi.waitFor(() =>
    expect(urls.some((u) => u.includes(`from=${from}&to=${to}`))).toBe(true),
  );
  urls.length = 0;
  fireEvent.click(screen.getByRole("button", { name: "All games" }));
  expect(screen.queryByText(/Games without a date are left out/)).toBeNull();
  await vi.waitFor(() =>
    expect(
      urls.some(
        (u) => u.includes("/analytics/matchups") && !u.includes("from="),
      ),
    ).toBe(true),
  );
});
