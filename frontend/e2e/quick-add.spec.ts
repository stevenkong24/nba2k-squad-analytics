import { expect, test } from "@playwright/test";

import { look, tabTo } from "./look";

test("a game is added from any page with the keyboard, and the page behind follows", async ({
  page,
}) => {
  test.setTimeout(90_000);
  const post = async (path: string, data: object) => {
    const response = await page.request.post(`/api/v1${path}`, { data });
    expect(response.ok()).toBe(true);
    return (await response.json()) as { id: string };
  };
  const squad = await post("/squads", { name: "Quick" });
  const members = (await (
    await page.request.get("/api/v1/players?limit=100")
  ).json()) as {
    items: { id: string; gamertags: { gamertag: string }[] }[];
  };
  for (const [gamertag, position] of [
    ["Guard_One", "PG"],
    ["Guard_Two", "SG"],
    ["Wing_Three", "PF"],
    ["Big_Four", "C"],
  ] as const) {
    // A gamertag belongs to one player, and another test may have made them already.
    const known = members.items.find((p) =>
      p.gamertags.some((g) => g.gamertag === gamertag),
    );
    const player =
      known ?? (await post("/players", { display_name: gamertag, gamertag }));
    await post(`/squads/${squad.id}/members`, { player_id: player.id });
    await post(`/players/${player.id}/builds`, {
      edition: "nba2k27",
      nickname: `Quick ${position}`,
      position,
      attributes: {},
    });
  }

  await page.goto(`/squads/${squad.id}`);
  const open = page.getByRole("button", { name: /^Add game/ });
  const image = {
    name: "NBA 2K27 (XBOX Series X_S)-2026_12_20-05_36_01.png",
    mimeType: "image/png",
    buffer: await page.screenshot(), // any image: the test server uses the fake reader
  };
  await tabTo(page, open);
  await page.keyboard.press("Enter");
  await look(page, "quick-add-choose");
  const chooser = page.waitForEvent("filechooser");
  await tabTo(page, page.getByLabel(/^Paste, drop or choose/));
  await page.keyboard.press("Enter");
  await (await chooser).setFiles(image);

  const dialog = page.getByRole("dialog");
  const add = dialog.getByRole("button", { name: "Add game" });
  await expect(add).toBeDisabled();
  for (const [gamertag, position] of [
    ["Guard_One", "PG"],
    ["Guard_Two", "SG"],
    ["Wing_Three", "PF"],
  ] as const) {
    const build = dialog.getByLabel(`Build, ${gamertag}`);
    await expect(build).toHaveValue(""); // position alone proves nothing
    await tabTo(page, build);
    await page.keyboard.type(`Quick ${position}`);
  }

  // Close half-way and continue in the full review.
  await tabTo(page, dialog.getByRole("button", { name: "Finish later" }));
  await page.keyboard.press("Enter");
  await expect(dialog).toBeHidden();
  await page.getByRole("button", { name: "Add game, 1 waiting" }).click();
  await dialog.getByRole("link", { name: "1 screenshot waiting" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Import a game" }),
  ).toBeVisible();
  await expect(open).toHaveCount(0); // the import pages have their own
  await page.goBack();

  // The same image continues where it was left.
  await open.click();
  await page.getByLabel(/^Paste, drop or choose/).setInputFiles(image);
  await expect(
    dialog.getByLabel("Build, Wing_Three").locator("option:checked"),
  ).toContainText("Quick PF");
  await dialog.getByLabel("Build, Big_Four").selectOption({ index: 1 });
  await look(page, "quick-add-check");
  await expect(add).toBeEnabled();
  await tabTo(page, add);
  await page.keyboard.press("Enter");
  await expect(dialog.getByText("You're now 1–0.")).toBeVisible();
  await look(page, "quick-add-done");
  await dialog.getByRole("button", { name: "Close" }).click();
  await expect(page.getByText(/^Won 1 of 1 game/).first()).toBeVisible();

  // The fake reader sees the same game in every image, so the next one may be a duplicate.
  await open.click();
  await page
    .getByLabel(/^Paste, drop or choose/)
    .setInputFiles({ ...image, buffer: await page.screenshot() });
  await expect(
    dialog.getByText("This game may already be recorded."),
  ).toBeVisible();
  await dialog.getByRole("link", { name: "Open the full review" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Check game" }),
  ).toBeVisible();
});
