import AxeBuilder from "@axe-core/playwright";
import { expect, type Locator, type Page } from "@playwright/test";

/** Takes screenshots, and checks accessibility and that nothing scrolls sideways from a phone to a large screen. */
export async function look(page: Page, name: string) {
  const before = page.viewportSize();
  for (const [width, height] of [
    [1920, 1080],
    [1280, 800],
    [768, 1024],
    [360, 800],
  ] as const) {
    await page.setViewportSize({ width, height });
    await page.screenshot({
      path: `test-results/${name}-${width}.png`,
      fullPage: true,
    });
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
      `${name} is wider than ${width}`,
    ).toBeLessThanOrEqual(width);
    if (width !== 1280 && width !== 360) continue; // the layouts that differ most
    const { violations } = await new AxeBuilder({ page }).analyze();
    expect(
      violations
        .filter((v) => v.impact === "serious" || v.impact === "critical")
        .map(
          (v) =>
            `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`,
        ),
      `${name} at ${width}`,
    ).toEqual([]);
  }
  if (before) await page.setViewportSize(before);
}

/** Presses Tab until the element has focus, which proves that the keyboard reaches it. */
export async function tabTo(page: Page, target: Locator) {
  await expect(target).toBeVisible();
  for (let i = 0; i < 600; i++) {
    if (await target.evaluate((e) => e === document.activeElement)) return;
    await page.keyboard.press("Tab");
  }
  throw new Error("the keyboard does not reach this element");
}
