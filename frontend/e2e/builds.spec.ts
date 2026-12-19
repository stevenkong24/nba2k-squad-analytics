import { expect, test } from "@playwright/test";

test("a build is entered, corrected, edited and archived", async ({ page }) => {
  const post = async (path: string, data: object) => {
    const response = await page.request.post(`/api/v1${path}`, { data });
    expect(response.ok()).toBe(true);
    return (await response.json()) as { id: string };
  };
  const squad = await post("/squads", { name: "Builders" });
  const player = await post("/players", {
    display_name: "Eli",
    gamertag: "Eli_tag",
  });
  await post(`/squads/${squad.id}/members`, { player_id: player.id });

  await page.goto(`/squads/${squad.id}/builds`);
  await page.getByRole("link", { name: "Add build" }).click();
  await page.getByLabel("Player").selectOption("Eli");
  await page.getByLabel("Build name").fill("Sniper");
  await page.getByLabel("Build position").selectOption("SG");
  await page.getByLabel("Height").fill("6'7");
  await page.getByLabel("Overall").focus();
  await page.keyboard.type("99");

  // All ratings can be typed in the game's order with Tab alone.
  await page.getByLabel("Close Shot").focus();
  for (let i = 0; i < 20; i++) {
    await page.keyboard.type(String(i === 13 ? 20 : 70 + i));
    await page.keyboard.press("Tab");
  }
  await expect(page.getByLabel("Vertical")).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByLabel("Steal")).toBeFocused();
  await expect(page.getByLabel("Steal")).toHaveAccessibleDescription(
    "Must be from 25 to 99",
  );
  await page.screenshot({
    path: "test-results/build-form.png",
    fullPage: true,
  });
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.type("93");
  await page.keyboard.press("Enter");
  await expect(page.getByText("Sniper was added.")).toBeVisible();
  await expect(
    page.getByRole("row", { name: /Sniper Eli SG 99 6'7 Not recorded/ }),
  ).toBeVisible();

  await page.getByRole("link", { name: "Edit: Sniper, Eli" }).click();
  await expect(page.getByLabel("Steal")).toHaveValue("93");
  await expect(page.getByLabel("Vertical")).toHaveValue("");
  await page.getByLabel("Weight").fill("180");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("row", { name: /180 lb/ })).toBeVisible();
  await page.screenshot({ path: "test-results/builds.png" });

  await page.setViewportSize({ width: 390, height: 844 });
  await page.getByRole("link", { name: "Edit: Sniper, Eli" }).click();
  await expect(page.getByLabel("Weight")).toHaveValue("180");
  await page.screenshot({ path: "test-results/build-phone.png" });
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  await page.getByRole("button", { name: "Cancel" }).click();

  await page.getByRole("button", { name: "Archive: Sniper, Eli" }).click();
  await expect(page.getByText("Only archived builds.")).toBeVisible();
});
