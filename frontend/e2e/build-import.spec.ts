import { expect, test } from "@playwright/test";

import { look, tabTo } from "./look";

test("a build is added from a screenshot", async ({ page }, {
  repeatEachIndex: run,
}) => {
  test.setTimeout(60_000);
  const post = async (path: string, data: object) => {
    const response = await page.request.post(`/api/v1${path}`, { data });
    expect(response.ok()).toBe(true);
    return (await response.json()) as { id: string };
  };
  const squad = await post("/squads", { name: "Importers" });
  await page.goto(`/squads/${squad.id}/players`);
  await page.getByRole("button", { name: "Add player" }).click();
  await page.getByLabel("Name", { exact: true }).fill("Kit");
  await page.getByLabel("Gamertag").fill(`Kit_${run}`);
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Add player" })
    .click();
  await expect(page.getByText("Kit joined the squad.")).toBeVisible();

  await page.getByRole("link", { name: "Builds", exact: true }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Builds" }),
  ).toBeVisible();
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
    buffer: Buffer.concat([image, Buffer.from(`${run} fail once`)]),
  });
  await page.getByRole("button", { name: "Upload" }).click();
  await expect(
    page.getByRole("heading", { name: "The screenshot couldn't be read" }),
  ).toBeVisible();
  await look(page, "build-failed");
  await expect(page.getByRole("link", { name: /upload/i })).toHaveAttribute(
    "href",
    `/squads/${squad.id}/builds/import`,
  );
  await tabTo(page, page.getByRole("button", { name: "Read it again" }));
  await page.keyboard.press("Enter");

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
  await look(page, "build-review");

  // Nothing exists before it is confirmed.
  const builds = () =>
    page.request
      .get(`/api/v1/squads/${squad.id}/members`)
      .then(
        async (r) =>
          ((await r.json()) as { items: { player_id: string }[] }).items[0]
            ?.player_id,
      )
      .then((id) => page.request.get(`/api/v1/players/${id}/builds`))
      .then(
        async (r) =>
          (
            (await r.json()) as {
              items: {
                nickname: string;
                attributes: Record<string, number | null>;
              }[];
            }
          ).items,
      );
  expect(await builds()).toEqual([]);

  await page.getByLabel("Build name").fill("Night Shift PG");
  await page.getByRole("button", { name: "Add build" }).click();
  await expect(page.getByText("Night Shift PG was added.")).toBeVisible();
  await page.getByRole("link", { name: "Night Shift PG" }).first().click();
  await page.getByRole("link", { name: "Attributes" }).click();
  await expect(
    page.locator("dl > div").filter({ hasText: /^Steal84$/ }),
  ).toBeVisible();
  expect(await builds()).toHaveLength(1);
  await page.goBack();
  await page.goBack();
  await page.goBack();
  await expect(page.getByText("This build was already added")).toBeVisible();
});
