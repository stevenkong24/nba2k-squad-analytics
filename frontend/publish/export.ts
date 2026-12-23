// Asks a running API everything the published pages can ask, and writes the encrypted answers to one file.
// Run by scripts/publish.sh with API, SITE_PASSWORD and OUT set.
import { writeFile } from "node:fs/promises";

import {
  buildMetrics,
  defenceMetrics,
  playerMetrics,
  teamMetrics,
} from "../src/metrics.ts";
import {
  canon,
  seal,
  type Bundle,
  type PublishedMonth,
} from "../src/published/bundle.ts";

const { API, SITE_PASSWORD, OUT } = process.env;
if (!API || !SITE_PASSWORD || !OUT)
  throw new Error("API, SITE_PASSWORD and OUT must be set");

type Items = { items: Record<string, unknown>[]; total: number };
type Report = {
  names: unknown;
  data: Record<string, unknown> & Partial<Items>;
};

const bundle: Bundle = {
  published_at: new Date().toISOString(),
  months: {},
  pool: [],
  reports: {},
  answers: {},
};

const places = new Map<string, number>();
function pooled(value: unknown) {
  const text = JSON.stringify(value);
  let place = places.get(text);
  if (place === undefined) {
    place = bundle.pool.push(value) - 1;
    places.set(text, place);
  }
  return place;
}

async function get<T>(path: string): Promise<T> {
  const response = await fetch(`${API}/api/v1${path}`);
  if (!response.ok)
    throw new Error(`${path}: ${response.status} ${await response.text()}`);
  return (await response.json()) as T;
}

/** Every page of a list, put together. */
async function whole<T>(path: string, list: (answer: T) => Partial<Items>) {
  const at = (offset: number) =>
    get<T>(
      `${path}${path.includes("?") ? "&" : "?"}limit=100&offset=${offset}`,
    );
  const answer = await at(0);
  const { items, total = 0 } = list(answer);
  while (items && items.length < total) {
    const more = list(await at(items.length)).items ?? [];
    if (more.length === 0) throw new Error(`${path} changed while reading`);
    items.push(...more);
  }
  return answer;
}

async function keep<T = unknown>(path: string) {
  return (bundle.answers[canon(path)] = await get<T>(path)) as T;
}

async function keepList(path: string, key = path) {
  const list = await whole<Items>(path, (a) => a);
  bundle.answers[canon(key)] = list;
  return list;
}

/** Local midnight at the start of a YYYY-MM-DD day, plus some days, in the time zone of whoever publishes. */
function midnight(day: string, plus = 0) {
  const [y = 0, m = 1, d = 1] = day.split("-").map(Number);
  return new Date(y, m - 1, d + plus).toISOString();
}

/** With a month, the API is asked for its moments and the answer is stored under its days. */
async function keepReport(
  path: string,
  { paged = false, month }: { paged?: boolean; month?: PublishedMonth } = {},
) {
  const within = (from: string, to: string) =>
    `${path}${path.includes("?") ? "&" : "?"}from=${from}&to=${to}`;
  const ask = month
    ? within(midnight(month.from), midnight(month.to, 1))
    : path;
  const { names, data } = paged
    ? await whole<Report>(ask, (a) => a.data)
    : await get<Report>(ask);
  const { items, ...rest } = data;
  bundle.reports[canon(month ? within(month.from, month.to) : path)] = {
    names: pooled(names),
    ...(paged && items
      ? {
          data: rest,
          ranked: items.map(({ rank, ...row }) => [
            pooled(row),
            rank as number | null,
          ]),
        }
      : { data }),
  };
  return data;
}

const ids = ({ items = [] }: Partial<Items>, key = "id") =>
  items.map((i) => i[key] as string);

const players = ids(await keepList("/players?include_archived=true"));
const editions = new Set(["nba2k27"]); // the edition of the pages
const builds: string[] = [];
for (const player of players)
  for (const b of (
    await keepList(`/players/${player}/builds?include_archived=true`)
  ).items) {
    builds.push(b.id as string);
    editions.add(b.edition as string);
  }
for (const id of builds) await keep(`/builds/${id}`);
for (const edition of editions) await keep(`/editions/${edition}/attributes`);

const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
for (const squad of ids(await keepList("/squads"))) {
  const home = `/squads/${squad}`;
  const reports = `${home}/analytics`;
  const trends = async (
    subject: string,
    id: string,
    metrics: string[],
    { more = "", month }: { more?: string; month?: PublishedMonth } = {},
  ) => {
    for (const metric of metrics)
      for (const bucket of ["game", `week&tz=${zone}`])
        await keepReport(
          `${reports}/trends?subject=${subject}&id=${id}&metric=${metric}&bucket=${bucket}${more}`,
          month && { month },
        );
  };

  await keepList(`${home}/members`);
  // The published copy says nothing about screenshots that wait.
  bundle.answers[`${home}/ingestions?status=open`] = { items: [], total: 0 };
  const games = await keepList(
    `${home}/games?include_voided=true`,
    `${home}/games`,
  );
  for (const game of games.items) {
    const id = game.id as string;
    for (const part of ["", "/history", "/assignments"])
      await keep(`${home}/games/${id}${part}`);
    if (game.voided_at === null)
      await keepReport(`${reports}/games/${id}/story`);
  }

  for (const id of ids(await keepReport(`${reports}/sessions`)))
    await keepReport(`${reports}/sessions/${id}`);
  const { items: monthly = [] } = await keepReport(
    `${reports}/awards?tz=${zone}`,
  );
  const months = monthly.map((m) => {
    const [y = 0, n = 1] = (m.month as string).split("-").map(Number);
    return {
      from: `${m.month}-01`,
      to: `${m.month}-${new Date(y, n, 0).getDate()}`,
      games: m.games as number,
    };
  });
  bundle.months[squad] = months;
  await keepReport(`${reports}/overview`);
  // Season Wrapped is a surprise until the season is over.
  const wrapped = await get<Report>(`${reports}/wrapped`);
  if (Date.now() >= Date.parse(wrapped.data.end as string))
    await keepReport(`${reports}/wrapped`);
  await keepReport(`${reports}/ratings`);
  await keepReport(`${reports}/lines`);
  await keepReport(`${reports}/quarters`);
  await keepReport(`${reports}/outcomes`);
  await keepReport(`${reports}/consistency`);
  await keepReport(`${reports}/careers`);
  await keepReport(`${reports}/goals`);
  await keepReport(`${reports}/balance`);
  await keepReport(`${reports}/session_order`);
  await keepReport(`${reports}/closeness`);
  await trends("squad", "", teamMetrics);

  const people = new Map<string, string[]>();
  for (const kind of ["player", "build"])
    for (const metric of ["win_rate", ...playerMetrics])
      people.set(
        kind,
        ids(
          await keepReport(`${reports}/${kind}s?metric=${metric}`, {
            paged: true,
          }),
        ),
      );

  for (const size of [2, 3, 4])
    for (const group of [
      "lineups?",
      "lineups?group=players&",
      "combinations?by=build&",
      "combinations?by=position&",
    ])
      for (const metric of ["win_rate", ...teamMetrics])
        for (const least of ["", "5", "10", "20"]) {
          const found = await keepReport(
            `${reports}/${group}size=${size}&metric=${metric}&min_games=${least}`,
            { paged: true },
          );
          if (group !== "lineups?" || metric !== "win_rate" || least) continue;
          for (const id of ids(found)) {
            await keepReport(`${reports}/lineups/${id}`);
            await trends("lineup", id, teamMetrics);
          }
        }

  // The pages that offer months: a player, a build and Defence.
  for (const month of [undefined, ...months]) {
    const within = month && { month };
    for (const [kind, found] of people)
      for (const id of found) {
        const { record } = await keepReport(
          `${reports}/${kind}s/${id}`,
          within,
        );
        if (month && (record as { games: number }).games === 0) continue; // the page asks nothing else
        for (const by of ["player", "build"])
          await keepReport(
            `${reports}/${kind}s/${id}/teammates?by=${by}`,
            within,
          );
        await trends(
          kind,
          id,
          kind === "build" ? buildMetrics : playerMetrics,
          within,
        );
        if (kind === "build") {
          await keepReport(
            `${reports}/matchups?by=build&build_id=${id}`,
            within,
          );
          await keepReport(`${reports}/builds/${id}/games`, within);
        }
      }
    for (const more of ["", "&classification=confirmed"]) {
      await keepReport(`${reports}/matchups?by=position${more}`, within);
      const defenders = await keepReport(`${reports}/matchups?${more}`, within);
      for (const id of ids(defenders, "player_id"))
        await trends("defender", id, defenceMetrics, { more, ...within });
    }
  }
}

const file = await seal(bundle, SITE_PASSWORD);
await writeFile(OUT, file);
console.log(
  `Saved ${Object.keys(bundle.answers).length + Object.keys(bundle.reports).length} answers in ${Math.ceil(file.length / 1024)} KB`,
);
