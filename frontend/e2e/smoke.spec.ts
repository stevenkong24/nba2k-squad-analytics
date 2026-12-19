import { expect, test } from "@playwright/test";

test("the app loads, the API is healthy and the database starts empty", async ({
  page,
}) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();

  const health = await page.request.get("/api/v1/health");
  expect(await health.json()).toEqual({ status: "ok" });

  const squads = await page.request.get("/api/v1/squads");
  expect(await squads.json()).toMatchObject({ total: 0 });

  // A second run must not see this squad.
  const created = await page.request.post("/api/v1/squads", {
    data: { name: "Smoke" },
  });
  expect(created.status()).toBe(201);
});
