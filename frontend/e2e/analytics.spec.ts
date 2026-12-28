import { expect, test } from "@playwright/test";

import { look, tabTo } from "./look";
import { people, season } from "./season";

test("every analytics page works on real games, on a desktop and a phone", async ({
  page,
}) => {
  test.setTimeout(240_000); // about 145 seconds on a slow computer
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const { squad, players, builds } = await season(page, 7);
  const home = `/squads/${squad}`;

  await page.goto(home);
  await expect(page.getByText("5–2", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("Won 5 of 7 games")).toBeVisible();
  await expect(page.getByRole("list", { name: /on the court/ })).toContainText(
    "AI Player",
  );
  await expect(
    page.getByRole("region", { name: "Players by Game Score" }),
  ).toBeVisible();
  await expect(page.getByRole("region", { name: "Best builds" })).toBeVisible();
  await expect(page.getByText(/^Loading/)).toHaveCount(0);
  await look(page, "overview");
  await tabTo(page, page.getByRole("link", { name: "Points scored" }));
  await page.keyboard.press("Enter");
  await expect(
    page.getByRole("slider", { name: "Points scored over time" }),
  ).toBeVisible();
  await look(page, "results-averages");
  await page.goto(home);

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
  const tab = async (name: string, shows: string) => {
    await page.getByRole("link", { name, exact: true }).click();
    await expect(page.getByRole("region", { name: shows })).toBeVisible();
    await expect(page.getByText(/^Loading/)).toHaveCount(0);
  };
  await tab("Builds and positions", "Positions played");
  await look(page, "player-builds");
  await tab("Teammates", "Teammates");
  await look(page, "player-teammates");
  await tab("Latest games", "Latest games");
  await look(page, "player-games");

  await page.goto(`${home}/builds/${builds[0]}`);
  await expect(page.getByRole("slider")).toBeVisible();
  await look(page, "build");
  await tab("Game log", "Game log");
  await look(page, "build-games");
  await tab("Matchups", "Positions played");
  await look(page, "build-matchups");
  await tab("Teammates", "Teammates' builds");
  await page.getByRole("link", { name: "Attributes" }).click();
  await expect(
    page.getByRole("heading", { name: "Body and attributes" }),
  ).toBeVisible();
  await look(page, "build-attributes");

  await page.goto(`${home}/players`);
  await expect(
    page.getByRole("region", { name: "Ranked players" }),
  ).toBeVisible();
  await look(page, "players");
  await page.getByRole("link", { name: "Trends" }).click();
  const everybody = page.getByRole("slider", {
    name: "Game Score of each player over time",
  });
  await expect(everybody).toHaveAttribute("aria-valuetext", /Ayo .*Dev /);
  const newest = await everybody.inputValue();
  await everybody.focus();
  await page.keyboard.press("ArrowLeft");
  expect(Number(await everybody.inputValue())).toBe(Number(newest) - 1);
  await look(page, "players-trends");
  await page.getByLabel("Statistic").selectOption("Points");
  await page.getByLabel("One point for each").selectOption("Week");
  await expect(
    page.getByRole("slider", { name: "Points of each player over time" }),
  ).toBeVisible();
  await tab("Consistency", "Consistency of Points");
  await look(page, "players-consistency");
  await tab("Roster", "Squad players");
  await page.goto(`${home}/builds`);
  await expect(page.getByRole("region", { name: /^Builds of/ })).toHaveCount(4);
  await look(page, "builds");
  await page.goto(`${home}/builds?position=PG`);
  await expect(page.getByRole("region", { name: /^Builds of/ })).toHaveCount(1);
  await tab("Rating", "Rated builds");
  await look(page, "builds-rating");
  await tab("Performance", "Ranked builds");
  await tab("Shooting", "Shooting by build");
  await tab("All builds", "Squad builds");
  await expect(page).toHaveURL(/position=PG/); // the filter stays
  await look(page, "builds-list");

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
  await look(page, "defence");
  await tab("By position", "Position against position");
  await look(page, "defence-positions");
  await page.getByRole("link", { name: "Trend", exact: true }).click();
  await expect(page.getByRole("slider")).toBeVisible();
  await expect(page).toHaveURL(new RegExp(`player_id=${players[0]}`));
  await look(page, "defence-trend");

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
  await page.getByRole("button", { name: "Post to Discord" }).click();
  await expect(page.getByLabel("Message")).toContainText("5–2");
  await expect(page.getByText(/No channel is set up yet/)).toBeVisible();
  await look(page, "session-discord");
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);

  await page.goto(`${home}/records`);
  await expect(
    page.getByRole("region", { name: "Hall of fame", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("list", { name: "Next milestones" }).getByRole("listitem"),
  ).toHaveCount(4);
  await look(page, "records");
  await page.getByText("Show the top three").first().focus();
  await page.keyboard.press("Enter");
  await expect(
    page.getByRole("region", { name: "Hall of fame, top three" }),
  ).toBeVisible();
  await look(page, "records-top-three");
  await tab("Milestones", "Running totals");
  await expect(
    page.getByRole("region", { name: "Running totals" }),
  ).toContainText("short of 250");
  await look(page, "records-milestones");
  await tab("Awards", "Awards by month");
  await expect(
    page.getByRole("heading", { name: "December 2026" }),
  ).toBeVisible();
  await look(page, "records-awards");
  await tab("Every game line", "Every game line");
  await look(page, "records-lines");

  await page.goto(`${home}/results`);
  await expect(page.getByText("2 losses, number on the right")).toBeVisible();
  await page.getByText("Show all statistics as a table").click();
  await expect(
    page.getByRole("region", { name: "All statistics in wins and losses" }),
  ).toContainText("In losses (2 games)");
  await expect(
    page.getByRole("region", { name: "Results by scoring balance" }),
  ).toBeVisible();
  await page.getByText("Show all statistics as a table").click();
  await look(page, "results");
  await page.getByRole("link", { name: "Game flow" }).click();
  await expect(
    page.getByRole("row", { name: /Leading at half-time/ }),
  ).toContainText("5–2");
  await expect(
    page.getByRole("region", { name: "Players in close games" }),
  ).toContainText("20.0");
  await expect(
    page.getByRole("region", { name: "Players by game of the session" }),
  ).toContainText("Fourth and later");
  await look(page, "results-flow");
  await page.getByRole("link", { name: "Goals" }).click();
  await page.getByRole("button", { name: "Add goal" }).click();
  await page.getByLabel("Statistic").selectOption("Points scored");
  await page.getByLabel("Aim for").selectOption("At least");
  await page.getByLabel("Number").fill("60");
  await page.keyboard.press("Enter");
  await expect(page.getByText("The goal was added.")).toBeVisible();
  await expect(
    page.getByRole("row", { name: /Points scored: at least 60/ }),
  ).toContainText("5–0"); // every win, and the two losses were below it
  await look(page, "results-goals");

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
