import { expect, test, type APIResponse, type Page } from "@playwright/test";

import { look } from "./look";

type Named = { id: string };
type Row = { build_id: string | null; stats: Record<string, number | null> };
type Draft = {
  our_score: number;
  opponent_score: number;
  result: string;
  quarters: unknown;
  team_stats: unknown;
  participants: Row[];
};
type Ingestion = Named & { status: string; revision: number; draft: Draft };

const people = [
  ["Ayo", "PG"],
  ["Bex", "SG"],
  ["Cruz", "PF"],
  ["Dev", "C"],
] as const;

async function json<T>(response: APIResponse) {
  expect(response.ok(), await response.text()).toBe(true);
  return (await response.json()) as T;
}

/** Adds games through the API, the way the import page does. */
async function season(page: Page, games: number) {
  const post = async <T = Named>(path: string, data: object) =>
    json<T>(await page.request.post(`/api/v1${path}`, { data }));
  const squad = await post("/squads", { name: "Night Shift" });
  const players: string[] = [];
  const builds: string[] = [];
  for (const [name, position] of people) {
    const player = await post("/players", {
      display_name: name,
      gamertag: `Tag_${name}`,
    });
    players.push(player.id);
    await post(`/squads/${squad.id}/members`, { player_id: player.id });
    const build = await post(`/players/${player.id}/builds`, {
      edition: "nba2k27",
      nickname: `Main ${position}`,
      position,
      attributes: {},
    });
    builds.push(build.id);
  }
  await page.goto("/");
  for (let i = 0; i < games; i++) {
    const path = `/api/v1/squads/${squad.id}/ingestions`;
    const buffer = await page.screenshot({
      clip: { x: 0, y: 0, width: 400 + i, height: 400 },
    });
    let now = await json<Ingestion>(
      await page.request.post(path, {
        multipart: {
          kind: "game",
          edition: "nba2k27",
          images: {
            name: `2026_12_20-0${i}_00_00.png`,
            mimeType: "image/png",
            buffer,
          },
        },
      }),
    );
    await expect
      .poll(async () => {
        now = await json<Ingestion>(
          await page.request.get(`${path}/${now.id}`),
        );
        return now.status;
      })
      .toBe("needs_review");
    const margin = [12, -5, 7, 3, -9, 15, 2][i % 7] ?? 1;
    const draft: Draft = {
      ...now.draft,
      our_score: 60 + margin,
      opponent_score: 60,
      result: margin > 0 ? "win" : "loss",
      quarters: {
        ours: [20, 15, 10, 15 + margin],
        opponent: [15, 15, 15, 15],
      },
      participants: now.draft.participants.map((p, n) => ({
        ...p,
        ...(n < 4 && { gamertag: `Tag_${people[n]?.[0]}`, is_ai: false }),
        ...(n === 4 && { gamertag: "AI Player", is_ai: true }),
        player_id: players[n] ?? null,
        build_id: builds[n] ?? null,
        ...(n < 4 && { position_played: people[n]?.[1] }),
        stats: i === 2 && n === 0 ? { ...p.stats, pts: null } : p.stats,
      })),
    };
    const saved = await json<
      Ingestion & {
        findings: { field: string; code: string; severity: string }[];
      }
    >(
      await page.request.put(`${path}/${now.id}/draft`, {
        data: { revision: now.revision, draft },
      }),
    );
    await json(
      await page.request.post(`${path}/${now.id}/confirm`, {
        data: {
          revision: saved.revision,
          acknowledged_warnings: saved.findings.map(
            (f) => `${f.field}:${f.code}`,
          ),
        },
      }),
    );
  }
  return { squad: squad.id, players, builds };
}

test("every analytics page works on real games, on a desktop and a phone", async ({
  page,
}) => {
  test.setTimeout(150_000);
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const { squad, players, builds } = await season(page, 7);
  const home = `/squads/${squad}`;

  await page.goto(home);
  await expect(page.getByText("Won 5 of 7 games")).toHaveCount(2);
  await expect(page.getByRole("list", { name: /on the court/ })).toContainText(
    "AI Player",
  );
  await expect(page.getByRole("slider")).toBeVisible();
  await look(page, "overview");

  await page.getByRole("link", { name: "Open this lineup" }).click();
  await expect(
    page.getByText(/The fifth is usually the AI player/),
  ).toBeVisible();
  await expect(page.getByRole("slider")).toBeVisible();
  await look(page, "lineup");

  await page.goto(`${home}/players/${players[0]}`);
  const slider = page.getByRole("slider", { name: "Points over time" });
  await expect(slider).toHaveAttribute("aria-valuetext", /6 games/); // one game lacks points
  await slider.focus();
  for (let i = 0; i < 4; i++) await slider.press("ArrowLeft");
  await expect(slider).toHaveAttribute("aria-valuetext", /2 games/);
  await page.getByLabel("One point for each").selectOption("Week");
  await expect(page).toHaveURL(/bucket=week/);
  await expect(page.getByText("Week of").first()).toBeVisible();
  await look(page, "player");

  await page.goto(`${home}/builds/${builds[0]}`);
  await expect(page.getByText("Teammates' builds")).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Body and attributes" }),
  ).toBeVisible();
  await look(page, "build");

  await page.goto(`${home}/players`);
  await expect(
    page.getByRole("region", { name: "Ranked players" }),
  ).toBeVisible();
  await expect(
    page.getByRole("region", { name: "Consistency of Points" }),
  ).toContainText("7 games");
  await look(page, "players");
  await page.goto(`${home}/builds?position=PG`);
  await expect(
    page.getByRole("region", { name: "Ranked builds" }),
  ).toBeVisible();
  await expect(page.getByText("Build rating")).toBeVisible();
  await look(page, "builds");

  await page.goto(`${home}/lineups?size=3`);
  await expect(
    page.getByRole("region", { name: "Ranked lineups" }),
  ).toBeVisible();
  await page.getByRole("checkbox").nth(0).check();
  await page.getByRole("checkbox").nth(1).check();
  await look(page, "lineups");
  await page.getByRole("link", { name: "Compare 2 lineups" }).click();
  await expect(page.getByText("Not in every lineup").first()).toBeVisible();
  await look(page, "compare-lineups");
  await page.goto(
    `${home}/compare?type=player&ids=${players.slice(0, 3).join()}`,
  );
  await expect(page.getByRole("region", { name: "Comparison" })).toBeVisible();
  await look(page, "compare");

  // Recording a matchup moves it from assumed to confirmed.
  await page.goto(`${home}/defence`);
  await expect(page.getByText(/^Of 28 matchups, 0 confirmed/)).toBeVisible();
  await page.goto(`${home}/games`);
  await page
    .getByRole("region", { name: "Games" })
    .getByRole("link")
    .first()
    .click();
  await expect(page.getByText(/^Led 35–30 at half-time\./)).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Save matchups" }),
  ).toBeDisabled();
  const first = page
    .getByRole("group")
    .filter({ hasText: "Can't tell" })
    .first();
  await first.getByRole("checkbox").nth(4).focus();
  await page.keyboard.press("Space");
  await expect(page.getByText("1 unsaved change")).toBeVisible();
  await look(page, "matchups");
  await page.getByRole("button", { name: "Save matchups" }).click();
  await expect(
    page.getByRole("button", { name: "Save matchups" }),
  ).toBeDisabled();
  await page.goto(`${home}/defence?player_id=${players[0]}`);
  await expect(page.getByText(/^Of 28 matchups, 1 confirmed/)).toBeVisible();
  await expect(page.getByRole("slider")).toBeVisible();
  await look(page, "defence");

  await page.goto(`${home}/games`);
  await page.getByRole("link", { name: "Sessions" }).click();
  await look(page, "sessions");
  await page
    .getByRole("region", { name: "Sessions" })
    .getByRole("link")
    .click(); // seven games, an hour apart
  await expect(
    page.getByRole("region", { name: "Averages in this session" }),
  ).toBeVisible();
  await look(page, "session");

  await page.goto(`${home}/records`);
  await expect(
    page.getByRole("region", { name: "Running totals" }),
  ).toContainText("short of 250");
  await expect(
    page.getByRole("heading", { name: "December 2026" }),
  ).toBeVisible();
  await look(page, "records");

  await page.goto(`${home}/results`);
  await expect(
    page.getByRole("row", { name: /Leading at half-time/ }),
  ).toContainText("5–2");
  await expect(
    page.getByRole("region", { name: "Wins and losses" }),
  ).toContainText("In losses (2 games)");
  await expect(
    page.getByRole("region", { name: "Players in close games" }),
  ).toContainText("3 games");
  await expect(
    page.getByRole("region", { name: "Players by game of the session" }),
  ).toContainText("4 games"); // the fourth to the seventh
  await expect(
    page.getByRole("region", { name: "Results by scoring balance" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Add goal" }).click();
  await page.getByLabel("Statistic").selectOption("Points scored");
  await page.getByLabel("Aim for").selectOption("At least");
  await page.getByLabel("Number").fill("60");
  await page.keyboard.press("Enter");
  await expect(page.getByText("The goal was added.")).toBeVisible();
  await expect(
    page.getByRole("row", { name: /Points scored: at least 60/ }),
  ).toContainText("5–0"); // every win, and the two losses were below it
  await look(page, "results");

  await page.goto(`${home}/optimiser`);
  for (const [i, [name]] of people.entries())
    await page
      .getByRole("combobox", { name: `Player ${i + 1}`, exact: true })
      .selectOption(name);
  await page.getByRole("button", { name: "Find the best lineups" }).click();
  await expect(page.getByText("Scores 50.0")).toBeVisible(); // the only lineup is the average
  await expect(
    page.getByText(/Of 120 possible lineups, 119 have/),
  ).toBeVisible();
  await look(page, "optimiser");
  expect(errors).toEqual([]);
});
