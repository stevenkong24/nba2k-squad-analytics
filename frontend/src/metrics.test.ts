import { expect, test } from "vitest";

import { buildMetrics, grouped, mainMetrics, playerMetrics } from "./metrics";

test.each([
  ["player", playerMetrics],
  ["build", buildMetrics],
])("every %s metric is shown exactly once", (_, keys) => {
  const shown = [...mainMetrics, ...grouped(keys).flatMap((g) => g.keys)];
  expect(shown.toSorted()).toEqual(keys.toSorted());
});

test("plus/minus is never listed under defence", () => {
  const group = grouped(playerMetrics).find((g) =>
    g.keys.includes("matchup_plus_minus"),
  );
  expect(group?.title).toBe("Role and matchup");
});
