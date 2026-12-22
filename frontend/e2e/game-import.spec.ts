import { expect, test, type Locator } from "@playwright/test";

import { look, tabTo } from "./look";

test("a game is added from a screenshot", async ({ page }) => {
  test.setTimeout(90_000);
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
  const ids: string[] = [];
  for (const [gamertag, position] of people) {
    const player = await post("/players", {
      display_name: gamertag,
      gamertag: gamertag === "Guard_Two" ? "Former_Two" : gamertag, // its row stays unknown
    });
    ids.push(player.id);
    await post(`/squads/${squad.id}/members`, { player_id: player.id });
    await post(`/players/${player.id}/builds`, {
      edition: "nba2k27",
      nickname: `Main ${position}`,
      position,
      attributes: {},
    });
    if (position === "PG")
      await post(`/players/${player.id}/builds`, {
        edition: "nba2k27",
        nickname: "Other PG",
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
  // From here to the confirmation everything happens with the keyboard.
  const chooser = page.waitForEvent("filechooser");
  await tabTo(page, page.getByLabel("Screenshots of one game"));
  await page.keyboard.press("Enter");
  await (await chooser).setFiles(image);
  await tabTo(page, page.getByRole("button", { name: "Upload" }));
  await page.keyboard.press("Enter");

  const points = page.getByLabel("Points, Guard_One");
  await expect(points).toHaveValue("20");
  await expect(page.getByLabel("Blocks, Guard_One")).toHaveValue("0");
  const add = page.getByRole("button", { name: "Add game" });
  await expect(add).toBeDisabled();
  const pick = async (select: Locator, label: string) => {
    await tabTo(page, select);
    await page.keyboard.type(label);
    await expect(select.locator("option:checked")).toHaveText(label);
  };
  const unknown = page.getByLabel("Player, Guard_Two", { exact: true });
  await expect(unknown).toHaveValue(""); // only an exact gamertag proves who it is
  await pick(unknown, "Guard_Two");
  for (const [gamertag, position] of people) {
    const build = page.getByLabel(`Build, ${gamertag}`);
    await expect(build).toHaveValue(""); // position alone proves nothing
    await pick(build, `Main ${position} (${position})`);
  }
  await expect(add).toBeEnabled();

  await look(page, "game-review");

  await tabTo(page, add);
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/games\/[0-9a-f-]{36}$/);

  const game = page.url();
  await expect(page.getByText("The game was added.")).toBeVisible();
  await look(page, "game");

  // Worked out by hand from the box score: 8 of 14 shots with 3 threes, 20 points, 9 assists, 2 turnovers.
  const home = `/squads/${squad.id}`;
  const figure = (label: string) =>
    page
      .locator("dl > div")
      .filter({ has: page.getByRole("link", { name: label, exact: true }) })
      .locator("dd")
      .first();
  await page.goto(`${home}/players/${ids[0]}`);
  await expect(figure("Points")).toContainText("20.0");
  await expect(figure("Assists")).toContainText("9.0");
  await expect(figure("Effective field goals")).toContainText("67.9%"); // (8 + 3 / 2) / 14
  await page.goto(`${home}/lineups?size=4`);
  await page
    .getByRole("region", { name: "Ranked lineups" })
    .getByRole("link")
    .first()
    .click();
  await expect(page.getByText(/^Won 1 of 1 game/)).toBeVisible();
  await expect(figure("Scoring margin")).toContainText("+7.0"); // 68 - 61
  await page.goto(game);

  // A correction, then voiding and restoring.
  await page.getByRole("link", { name: "Correct" }).click();
  await page.getByLabel("Assists, Guard_One").fill("");
  await page.getByLabel("Field goals attempted, Guard_One").fill("16");
  await page.getByLabel("Reason").fill("Hard to read");
  await page.getByRole("button", { name: "Save correction" }).click();
  await expect(page.getByText("The rows add up to 51")).toBeVisible(); // the team's total still says 49
  await page.getByLabel(/I checked these/).check();
  await page.getByRole("button", { name: "Save correction" }).click();
  await expect(page.getByText("The correction was saved.")).toBeVisible();
  await expect(
    page.getByText("Assists, Guard_One: 9 → not recorded"),
  ).toBeVisible();
  await page.goto(`${home}/players/${ids[0]}`);
  await expect(figure("Points")).toContainText("20.0");
  await expect(figure("Assists")).not.toContainText("9.0");
  await expect(figure("Effective field goals")).toContainText("59.4%"); // (8 + 3 / 2) / 16
  await page.goto(game);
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
  await page.goto(`${home}/players/${ids[0]}`);
  await expect(page.getByText(/No games yet/)).toBeVisible();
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
  const games = await page.request.get(
    `/api/v1/squads/${squad.id}/games?include_voided=true`,
  );
  expect(await games.json()).toMatchObject({ total: 1 });
});
