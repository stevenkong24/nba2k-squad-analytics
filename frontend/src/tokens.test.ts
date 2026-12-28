import { readFileSync } from "node:fs";
import { expect, test } from "vitest";

const css = readFileSync("src/index.css", "utf8");

function luminance(token: string): number {
  const hex = new RegExp(`--color-${token}: #([0-9a-f]{6});`).exec(css)?.[1];
  if (!hex) throw new Error(`no colour token ${token}`);
  const [r = 0, g = 0, b = 0] = [0, 2, 4].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [low = 0, high = 0] = [luminance(a), luminance(b)].sort(
    (x, y) => x - y,
  );
  return (high + 0.05) / (low + 0.05);
}

const surfaces = ["ground", "panel", "raised"];
const text = ["ink", "quiet", "accent", "prize", "win", "loss", "danger"];
// WCAG AA asks 3:1 for control borders and chart marks.
const marks = ["control", "series-1", "series-2", "series-3", "series-4"];

test.each(surfaces.flatMap((s) => text.map((t) => [t, s] as const)))(
  "%s text on %s meets WCAG AA",
  (t, s) => {
    expect(contrast(t, s)).toBeGreaterThanOrEqual(4.5);
  },
);

test.each(surfaces.flatMap((s) => marks.map((m) => [m, s] as const)))(
  "%s marks on %s are visible",
  (m, s) => {
    expect(contrast(m, s)).toBeGreaterThanOrEqual(3);
  },
);

test.each([
  ["ink", "fill"],
  ["ink", "floor"],
  ["quiet", "floor"],
  ["on-mark", "win"],
])("%s text on %s meets WCAG AA", (t, s) => {
  expect(contrast(t, s)).toBeGreaterThanOrEqual(4.5);
});

test("the main button and the current section stand out from the page", () => {
  expect(contrast("fill", "ground")).toBeGreaterThanOrEqual(3);
  expect(contrast("accent", "panel")).toBeGreaterThanOrEqual(3);
});
