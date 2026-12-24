import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { extname, join } from "node:path";

import { expect, test } from "@playwright/test";

import { recommendKey, unseal } from "../src/published/bundle.ts";
import { look } from "./look";
import { people, season } from "./season";

const site = "test-results/published";
const password = "only for this test";
const types: Record<string, string> = {
  ".js": "text/javascript",
  ".css": "text/css",
  ".html": "text/html",
};

// The publisher is in New York. The first game was on 30 November there, and already on 1 December in UTC and Tokyo.
const months: Record<string, [from: string, to: string]> = {
  "from=2026-11-01&to=2026-11-30": [
    "2026-11-01T00:00:00-04:00",
    "2026-12-01T00:00:00-05:00",
  ],
  "from=2026-12-01&to=2026-12-31": [
    "2026-12-01T00:00:00-05:00",
    "2027-01-01T00:00:00-05:00",
  ],
};

test("the published copy has the API's numbers for each month, in any time zone", async ({
  page,
  browser,
}) => {
  test.setTimeout(150_000);
  const { squad, players, builds } = await season(page, 6, (i) =>
    i === 0 ? "2026_12_01-03_00_00" : `2026_12_20-0${i}_00_00`,
  );
  const run = (command: string, args: string[], env = {}) =>
    execFileSync(command, args, { env: { ...process.env, ...env } });
  const build = ["vite", "build", "--emptyOutDir", "--logLevel", "warn"];
  run("npx", [...build, "--mode", "published", "--outDir", site]);
  run("npx", [
    ...build,
    ...["--ssr", "publish/export.ts", "--outDir", `${site}-export`],
  ]);
  run("node", [`${site}-export/export.js`], {
    TZ: "America/New_York",
    API: "http://127.0.0.1:8081",
    SITE_PASSWORD: password,
    OUT: join(site, "data.bin"),
  });

  const file = new Uint8Array(readFileSync(join(site, "data.bin")));
  const bundle = await unseal(file.buffer, password);
  // Season Wrapped stays out until the season is over.
  expect(
    Object.keys(bundle?.reports ?? {}).some((key) => key.endsWith("/wrapped")),
  ).toBe(Date.now() >= Date.parse("2027-01-15T16:00:00Z"));
  const found = Object.entries(bundle?.reports ?? {}).filter(
    ([key]) => key.includes(squad) && key.includes("from="),
  );
  let compared = 0;
  for (const [days, [from, to]] of Object.entries(months)) {
    const [start = "", end = ""] = days.split("&");
    const kept = found.filter(([key]) => key.includes(start));
    expect(kept.length).toBeGreaterThan(100);
    await Promise.all(
      kept.map(async ([key, { data }]) => {
        const url = new URL(`/api/v1${key}`, "http://127.0.0.1:8081");
        expect(`to=${url.searchParams.get("to")}`).toBe(end);
        url.searchParams.set("from", from);
        url.searchParams.set("to", to);
        if (key.includes("bucket=week"))
          url.searchParams.set("tz", "America/New_York");
        const answer = (await (await page.request.get(url.href)).json()) as {
          data: unknown;
        };
        expect(data, key).toEqual(answer.data);
        compared++;
      }),
    );
  }
  expect(compared).toBe(found.length);

  for (const preset of ["balanced", "offence", "defence"])
    for (const order of [players, players.toReversed()]) {
      const answer = await page.request.post(
        `/api/v1/squads/${squad}/optimiser/recommend`,
        {
          data: { preset, members: order.map((player_id) => ({ player_id })) },
        },
      );
      const { data } = (await answer.json()) as { data: object };
      expect(data).toMatchObject({ historical_total: 1 });
      const key = recommendKey(`/squads/${squad}`, preset, order);
      expect(bundle?.reports[key]?.data, preset).toEqual(data);
    }

  const context = await browser.newContext({ timezoneId: "Asia/Tokyo" });
  const reader = await context.newPage();
  const origin = "http://localhost:5999"; // nothing listens here; localhost is allowed to decrypt
  await reader.route(`${origin}/**`, (route) => {
    const path = new URL(route.request().url()).pathname;
    const asset = extname(path) ? path : "/index.html";
    return route.fulfill({
      body: readFileSync(join(site, asset)),
      contentType: types[extname(asset)] ?? "application/octet-stream",
    });
  });
  const visit = async (path: string) => {
    await reader.goto(`${origin}/squads/${squad}/${path}`);
    await reader.getByLabel("Password").fill(password);
    await reader.keyboard.press("Enter");
  };

  await visit("");
  await expect(
    reader.getByRole("region", { name: "Players by Game Score" }),
  ).toBeVisible();
  await expect(reader.getByText(/^Loading/)).toHaveCount(0);
  await expect(reader.getByRole("alert")).toHaveCount(0);
  await expect(reader.getByText("The line didn't load.")).toHaveCount(0);
  await reader.getByRole("link", { name: "Points scored" }).click();
  await expect(
    reader.getByRole("slider", { name: "Points scored over time" }),
  ).toBeVisible();

  await visit(`players/${players[0]}`);
  await expect(reader.getByText("Won 4 of 6 games")).toBeVisible();
  const month = reader.getByLabel("Games played in");
  await expect(month.locator("option")).toHaveText([
    "All games",
    "December 2026 (5 games)",
    "November 2026 (1 game)",
  ]);
  await month.focus();
  await reader.keyboard.press("ArrowDown");
  await expect(reader).toHaveURL(/from=2026-12-01&to=2026-12-31/);
  await expect(reader.getByText("Won 3 of 5 games")).toBeVisible();
  await expect(
    reader.getByText("Only games played from 12/1/2026 to 12/31/2026"),
  ).toBeVisible();
  await expect(reader.getByRole("slider")).toBeVisible();
  await expect(reader.getByRole("button", { name: /^Add game/ })).toHaveCount(
    0,
  );
  await look(reader, "published-player");
  await month.selectOption("November 2026 (1 game)");
  await expect(reader.getByText(/^Won 1 of 1 game/)).toBeVisible();

  await visit(`builds/${builds[0]}?from=2026-12-01&to=2026-12-31`);
  await expect(reader.getByText("Won 3 of 5 games")).toBeVisible();
  await reader.getByRole("link", { name: "Game log" }).click();
  await expect(
    reader.getByRole("region", { name: "Game log" }).getByRole("row"),
  ).toHaveCount(6);
  await expect(reader.getByRole("alert")).toHaveCount(0);
  await visit("defence?from=2026-12-01&to=2026-12-31");
  await expect(reader.getByText(/^Of 20 matchups/)).toBeVisible();
  await expect(reader.getByRole("alert")).toHaveCount(0);

  await visit("builds");
  await expect(reader.getByRole("region", { name: /^Builds of/ })).toHaveCount(
    4,
  );
  await expect(reader.getByText("The line didn't load.")).toHaveCount(0);
  await visit("players?view=trends");
  await expect(
    reader.getByRole("slider", { name: "Game Score of each player over time" }),
  ).toBeVisible();
  await expect(reader.getByRole("alert")).toHaveCount(0);
  await visit("records");
  await expect(
    reader.getByRole("list", { name: "Next milestones" }).getByRole("listitem"),
  ).toHaveCount(4);
  await expect(reader.getByRole("alert")).toHaveCount(0);

  await visit("optimiser");
  for (const [i, [name]] of people.entries()) {
    await reader
      .getByRole("combobox", { name: `Player ${i + 1}`, exact: true })
      .focus();
    await reader.keyboard.type(name);
    await expect(reader).toHaveURL(new RegExp(`p${i + 1}=${players[i]}`));
  }
  await reader.getByLabel("What matters").focus();
  await reader.keyboard.type("Defence");
  await expect(reader).toHaveURL(/preset=defence/);
  await reader.keyboard.press("Tab");
  await reader.keyboard.press("Enter");
  await expect(
    reader.getByText(/Of 120 possible lineups, 119 have/),
  ).toBeVisible();
  await expect(reader.getByRole("alert")).toHaveCount(0);
  await look(reader, "published-optimiser");

  for (const path of [
    `players/${players[0]}?from=2026-12-02&to=2026-12-31`,
    `players/${players[0]}?from=2026-10-01&to=2026-10-31`,
    "results?from=2026-12-01&to=2026-12-31", // has no months
  ]) {
    await visit(path);
    await expect(
      reader.getByRole("heading", { name: /^These dates aren't/ }),
    ).toBeVisible();
    await expect(reader.getByText(/ of 6 games/)).toHaveCount(0);
  }
  await look(reader, "published-other-dates");
  await reader.getByRole("button", { name: "Show all games" }).click();
  await expect(reader.getByRole("heading", { name: "Results" })).toBeVisible();
  await context.close();
});
