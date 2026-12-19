import { expect, test } from "@playwright/test";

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
