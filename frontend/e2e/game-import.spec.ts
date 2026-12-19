import { expect, test } from "@playwright/test";

test("a game is added from a screenshot", async ({ page }) => {
  const post = async (path: string, data: object) => {
    const response = await page.request.post(`/api/v1${path}`, { data });
    expect(response.ok()).toBe(true);
    return (await response.json()) as { id: string };
  };
  const squad = await post("/squads", { name: "Gamers" });
  const people = [
    ["Guard_One", "PG"],
    ["Guard_Two", "SG"],
    ["Wing_Three", "PF"],
    ["Big_Four", "C"],
  ] as const;
  for (const [gamertag, position] of people) {
    const player = await post("/players", { display_name: gamertag, gamertag });
    await post(`/squads/${squad.id}/members`, { player_id: player.id });
    await post(`/players/${player.id}/builds`, {
      edition: "nba2k27",
      nickname: `Main ${position}`,
      position,
      attributes: {},
    });
  }

  await page.goto(`/squads/${squad.id}/import`);
  const image = {
    name: "box.png",
    mimeType: "image/png",
    buffer: await page.screenshot(), // any image: the test server uses the fake reader
  };
  await page.getByLabel("Screenshots of one game").setInputFiles(image);
  await page.getByRole("button", { name: "Upload" }).click();

  const points = page.getByLabel("Points, Guard_One");
  await expect(points).toHaveValue("20");
  await expect(page.getByLabel("Blocks, Guard_One")).toHaveValue("0");
  await expect(
    page.getByLabel("Player, Guard_Two", { exact: true }),
  ).not.toHaveValue("");
  const add = page.getByRole("button", { name: "Add game" });
  await expect(add).toBeDisabled();
  for (const [gamertag, position] of people) {
    const build = page.getByLabel(`Build, ${gamertag}`);
    await expect(build).toHaveValue(""); // position alone proves nothing
    await build.selectOption({ label: `Main ${position} (${position})` });
  }
  await expect(add).toBeEnabled();

  await page.setViewportSize({ width: 1440, height: 900 });
  await page.screenshot({
    path: "test-results/game-review.png",
    fullPage: true,
  });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({
    path: "test-results/game-review-phone.png",
    fullPage: true,
  });
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);

  await add.click();
  await expect(page).toHaveURL(/\/games\/[0-9a-f-]{36}$/);

  const game = page.url();
  await expect(page.getByText("The game was added.")).toBeVisible();
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  await page.setViewportSize({ width: 1440, height: 900 });

  // A correction, then voiding and restoring.
  await page.getByRole("link", { name: "Correct" }).click();
  await page.getByLabel("Assists, Guard_One").fill("");
  await page.getByLabel("Reason").fill("Hard to read");
  await page.getByRole("button", { name: "Save correction" }).click();
  await expect(page.getByText("The correction was saved.")).toBeVisible();
  await expect(
    page.getByText("Assists, Guard_One: 9 → not recorded"),
  ).toBeVisible();
  await page.getByRole("button", { name: "Void" }).click();
  await page.getByLabel("Reason").fill("Test");
  await page.getByRole("dialog").getByRole("button", { name: "Void" }).click();
  await expect(page.getByText("The game was voided.")).toBeVisible();
  await page.screenshot({ path: "test-results/game.png", fullPage: true });
  await page.getByRole("link", { name: "Games", exact: true }).click();
  await expect(page.getByText(/No games yet/)).toBeVisible();
  await page.getByLabel("Show").selectOption("Voided games too");
  await expect(page.getByText("Voided, doesn't count")).toBeVisible();
  await page.screenshot({ path: "test-results/games.png", fullPage: true });
  await page.goto(game);
  await page.getByRole("button", { name: "Restore" }).click();
  await page.getByLabel("Reason").fill("It was ours");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Restore" })
    .click();
  await expect(page.getByText("The game counts again.")).toBeVisible();

  // The same image leads to the recorded game.
  await page.goto(`/squads/${squad.id}/import`);
  await page.getByLabel("Screenshots of one game").setInputFiles(image);
  await page.getByRole("button", { name: "Upload" }).click();
  await expect(page.getByText(/uploaded one of these images/)).toBeVisible();
  await expect(page.getByRole("link", { name: "Open the game" })).toBeVisible();
});
