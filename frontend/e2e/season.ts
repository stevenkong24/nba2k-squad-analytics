import { expect, type APIResponse, type Page } from "@playwright/test";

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

export const people = [
  ["Ayo", "PG"],
  ["Bex", "SG"],
  ["Cruz", "PF"],
  ["Dev", "C"],
] as const;

async function json<T>(response: APIResponse) {
  expect(response.ok(), await response.text()).toBe(true);
  return (await response.json()) as T;
}

/** Adds games through the API, the way the import page does. The date is in the screenshot's name, in UTC. */
export async function season(
  page: Page,
  games: number,
  date = (i: number) => `2026_12_20-0${i}_00_00`,
) {
  const post = async <T = Named>(path: string, data: object) =>
    json<T>(await page.request.post(`/api/v1${path}`, { data }));
  const squad = await post("/squads", { name: "Night Shift" });
  const tag = (name = "") => `${name}_${squad.id.slice(-12)}`; // the tests share one database
  const players: string[] = [];
  const builds: string[] = [];
  for (const [name, position] of people) {
    const player = await post("/players", {
      display_name: name,
      gamertag: tag(name),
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
            name: `${date(i)}.png`,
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
        ...(n < 4 && { gamertag: tag(people[n]?.[0]), is_ai: false }),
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
