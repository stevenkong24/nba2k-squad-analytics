import { expect, test } from "@playwright/test";

import { look, tabTo } from "./look";
import { season } from "./season";

test("the season is told card by card, for the squad and for a player", async ({
  page,
}) => {
  test.setTimeout(120_000);
  const { squad } = await season(page, 7);
  await page.clock.setFixedTime("2027-01-15T15:59:59Z");
  const read = page.waitForResponse(/analytics\/wrapped/);
  await page.goto(`/squads/${squad}`);
  await read;
  await expect(page.getByText("Won 5 of 7 games").first()).toBeVisible();
  await expect(page.getByRole("link", { name: "Season Wrapped" })).toHaveCount(
    0,
  );
  await page.goto(`/squads/${squad}/wrapped`);
  await expect(page.getByText(/opens when the season ends/)).toBeVisible();
  await page.clock.setFixedTime("2027-01-15T16:00:00Z");
  await page.goto(`/squads/${squad}`);
  await page.getByRole("link", { name: "Season Wrapped" }).click();
  const tell = async (who: string, cards: number) => {
    for (let i = 1; i <= cards; i++) {
      await expect(page.getByText(`Card ${i} of ${cards}`)).toBeAttached();
      await look(page, `wrapped-${who}-${i}`);
      if (i < cards) await page.keyboard.press("ArrowRight");
    }
  };
  await tell("squad", 8);
  await tabTo(page, page.getByRole("link", { name: /^Ayo, / }));
  await page.keyboard.press("Enter");
  await tell("player", 6);
  await page.getByRole("button", { name: "Start again" }).click();
  await expect(page.getByText("Card 1 of 6")).toBeAttached();
});
