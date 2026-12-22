import { expect, test } from "@playwright/test";

import { look } from "./look";

test("sections have real addresses, and the menu works on a phone and by keyboard", async ({
  page,
}) => {
  const created = await page.request.post("/api/v1/squads", {
    data: { name: "Navigation" },
  });
  const { id } = (await created.json()) as { id: string };
  const heading = (name: string) =>
    expect(page.getByRole("heading", { level: 1, name })).toBeVisible();

  await page.goto(`/squads/${id}`);
  await heading("Overview");
  await page.getByRole("link", { name: "Games" }).click();
  await heading("Games");
  await expect(page).toHaveURL(`/squads/${id}/games`);
  await page.reload();
  await heading("Games");
  await page.goBack();
  await heading("Overview");

  await page.setViewportSize({ width: 390, height: 844 });
  await page.getByText("Menu", { exact: true }).focus();
  await page.keyboard.press("Enter");
  await expect(
    page.getByRole("link", { name: "Players", exact: true }),
  ).toBeVisible();
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await heading("Players");
  await expect(
    page.getByRole("link", { name: "Players", exact: true }),
  ).toBeHidden();
  await page.screenshot({ path: "test-results/shell-phone.png" });
});

test("an empty squad has a usable page in every section, and settings rename it", async ({
  page,
}) => {
  test.setTimeout(90_000);
  const created = await page.request.post("/api/v1/squads", {
    data: { name: "Empty" },
  });
  const { id } = (await created.json()) as { id: string };
  for (const path of [
    "",
    "players",
    "builds",
    "builds/new",
    "builds/import",
    "games",
    "lineups",
    "defence",
    "results",
    "records",
    "sessions",
    "compare",
    "optimiser",
    "import",
    "settings",
  ]) {
    await page.goto(`/squads/${id}/${path}`);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expect(page.getByText(/^Loading/)).toHaveCount(0);
    await look(page, `empty-${path.replace("/", "-")}`);
  }
  await page.getByLabel("Squad name").fill("Full");
  await page.getByRole("button", { name: "Save name" }).click();
  await expect(page.getByText("The name was saved.")).toBeVisible();
  const squads = page.getByRole("combobox", { name: "Squad" });
  await expect(squads.locator("option:checked")).toHaveText("Full");
  await page.getByRole("button", { name: "Add a squad" }).click();
  await page.getByLabel("Name of the new squad").fill("Second");
  await page.getByRole("button", { name: "Create squad" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Players" }),
  ).toBeVisible();
  await expect(squads.locator("option:checked")).toHaveText("Second");
});
