import { expect, test } from "@playwright/test";

test("a build is added from a screenshot", async ({ page }) => {
  const post = async (path: string, data: object) => {
    const response = await page.request.post(`/api/v1${path}`, { data });
    expect(response.ok()).toBe(true);
    return (await response.json()) as { id: string };
  };
  const squad = await post("/squads", { name: "Importers" });
  const player = await post("/players", {
    display_name: "Kit",
    gamertag: "Kit_tag",
  });
  await post(`/squads/${squad.id}/members`, { player_id: player.id });

  await page.goto(`/squads/${squad.id}/builds`);
  const image = await page.screenshot(); // any image: the test server uses the fake reader
  await page.getByRole("link", { name: "Add from screenshot" }).click();
  const files = page.getByLabel("Screenshots of one build");
  await files.setInputFiles({
    name: "a.png",
    mimeType: "image/png",
    buffer: Buffer.from("not an image"),
  });
  await page.getByRole("button", { name: "Upload" }).click();
  await expect(page.getByRole("alert")).toContainText(
    "a.png: The file must be a complete PNG",
  );
  await page.getByRole("button", { name: "Remove: a.png" }).click();
  await files.setInputFiles({
    name: "a.png",
    mimeType: "image/png",
    buffer: image,
  });
  await page.getByRole("button", { name: "Upload" }).click();

  await expect(page.getByLabel("Steal")).toHaveValue("83");
  await expect(page.getByLabel("Height")).toHaveValue("6'3");
  await expect(page.getByRole("button", { name: "Add build" })).toBeDisabled();
  await page.getByLabel("Player").selectOption("Kit");
  await expect(page.getByRole("button", { name: "Add build" })).toBeEnabled();
  const saved = page.waitForResponse((r) => r.url().endsWith("/draft"));
  await page.getByLabel("Steal").fill("84");
  await expect(page.getByText("Edited. Read as 83")).toBeVisible();
  await saved;

  // Leaving and returning keeps the draft.
  await page.reload();
  await expect(page.getByLabel("Steal")).toHaveValue("84");
  await page.screenshot({
    path: "test-results/build-review.png",
    fullPage: true,
  });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({ path: "test-results/build-review-phone.png" });
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);

  await page.getByRole("button", { name: "Add build" }).click();
  await expect(page.getByText("Floor General was added.")).toBeVisible();
  await page.goBack();
  await expect(page.getByText("This build was already added")).toBeVisible();
});
