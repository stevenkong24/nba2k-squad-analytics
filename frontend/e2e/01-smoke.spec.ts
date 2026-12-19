import { expect, test } from "@playwright/test";

test("a new user creates a squad and registers four players with the keyboard", async ({
  page,
}) => {
  const health = await page.request.get("/api/v1/health");
  expect(await health.json()).toEqual({ status: "ok" });
  // A second run must not see this squad.
  const squads = await page.request.get("/api/v1/squads");
  expect(await squads.json()).toMatchObject({ total: 0 });

  await page.goto("/");
  await page.getByLabel("Squad name").focus();
  await page.keyboard.press("Enter");
  await expect(page.getByText("Required")).toBeVisible();
  await page.keyboard.type("Test Squad");
  await page.keyboard.press("Enter");
  await expect(
    page.getByRole("heading", { level: 1, name: "Players" }),
  ).toBeVisible();

  const add = page.getByRole("button", { name: "Add player" });
  const squad = page.getByRole("region", { name: "Squad players" });
  for (const [i, name] of ["Ayo", "Bex", "Cruz", "Dev"].entries()) {
    await add.focus();
    await page.keyboard.press("Enter");
    await page.keyboard.type(name);
    await page.keyboard.press("Tab");
    if (name === "Bex") {
      await page.keyboard.type("AYO_tag");
      await page.keyboard.press("Enter");
      await expect(page.getByLabel("Gamertag")).toHaveAccessibleDescription(
        /Another player has or had this gamertag/,
      );
      await expect(page.getByLabel("Gamertag")).toBeFocused();
      await page.keyboard.press("ControlOrMeta+a");
    }
    await page.keyboard.type(`${name}_tag`);
    await page.keyboard.press("Enter");
    await expect(page.getByText(`${name} joined the squad.`)).toBeVisible();
    await expect(squad.getByRole("row")).toHaveCount(i + 2);
    await expect(add).toBeFocused();
  }

  await page.getByRole("button", { name: "Edit: Dev" }).click();
  await page.screenshot({ path: "test-results/edit.png" });
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toBeHidden();
  await expect(page.getByRole("button", { name: "Edit: Dev" })).toBeFocused();

  await page.getByRole("button", { name: "Edit: Dev" }).click();
  await page.getByLabel("Gamertag").fill("Dev_new");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(
    page.getByRole("row", { name: /Dev Dev_new Dev_tag/ }),
  ).toBeVisible();

  await page.getByRole("button", { name: "Remove from squad: Cruz" }).click();
  await expect(squad.getByRole("row")).toHaveCount(4);
  await expect(page.locator("#content")).toBeFocused();
  await page.screenshot({ path: "test-results/roster.png", fullPage: true });
  await page.getByRole("button", { name: "Add to squad: Cruz" }).click();
  await expect(squad.getByRole("row")).toHaveCount(5);

  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({ path: "test-results/roster-phone.png" });
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
});
