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
  recommendKey,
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

let free = 8; // requests at once; 12 were no faster (#153)
const queue: (() => void)[] = [];

async function get<T>(path: string, question?: object): Promise<T> {
  if (free > 0) free--;
  else await new Promise<void>((start) => queue.push(start));
  try {
    const response = await fetch(
      `${API}/api/v1${path}`,
      question && {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(question),
      },
    );
    if (!response.ok)
      throw new Error(`${path}: ${response.status} ${await response.text()}`);
    return (await response.json()) as T;
  } finally {
    const next = queue.shift();
    if (next) next();
    else free++;
  }
}

/** Does something for every item at the same time. `get` limits the requests. */
const each = <T, R>(items: Iterable<T>, act: (item: T) => Promise<R>) =>
  Promise.all([...items].map(act));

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
await each(players, async (player) => {
  const list = await keepList(
    `/players/${player}/builds?include_archived=true`,
  );
  for (const b of list.items) {
    builds.push(b.id as string);
    editions.add(b.edition as string);
  }
});
await each(builds, (id) => keep(`/builds/${id}`));
await each(editions, (edition) => keep(`/editions/${edition}/attributes`));

const { presets } = await keep<{ presets: object }>("/optimiser/setup");

const fours = (all: string[]) =>
  all.flatMap((a, i) =>
    all
      .slice(i + 1)
      .flatMap((b, j) =>
        all
          .slice(i + j + 2)
          .flatMap((c, k) => all.slice(i + j + k + 3).map((d) => [a, b, c, d])),
      ),
  );

/** What the optimiser recommends to four members who are willing to play everything. */
async function keepRecommended(squad: string, preset: string, four: string[]) {
  const question = { preset, members: four.map((id) => ({ player_id: id })) };
  try {
    const { names, data } = await get<Report>(
      `${squad}/optimiser/recommend`,
      question,
    );
    bundle.reports[recommendKey(squad, preset, four)] = {
      names: pooled(names),
      data,
    };
  } catch (error) {
    // The page says that these four are not published. Anything else stops publishing.
    if (!/"(too_many_candidates|no_builds)"/.test(String(error))) throw error;
    console.log(`Not published: ${preset} lineups of ${four.join(", ")}`);
  }
}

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
    await each(metrics, (metric) =>
      each(["game", `week&tz=${zone}`], (bucket) =>
        keepReport(
          `${reports}/trends?subject=${subject}&id=${id}&metric=${metric}&bucket=${bucket}${more}`,
          month && { month },
        ),
      ),
    );
  };

  const members = ids(await keepList(`${home}/members`), "player_id");
  await each(Object.keys(presets), (preset) =>
    each(fours(members), (four) => keepRecommended(home, preset, four)),
  );
  // The published copy says nothing about screenshots that wait.
  bundle.answers[`${home}/ingestions?status=open`] = { items: [], total: 0 };
  const games = await keepList(
    `${home}/games?include_voided=true`,
    `${home}/games`,
  );
  await each(games.items, async (game) => {
    const id = game.id as string;
    await each(["", "/history", "/assignments"], (part) =>
      keep(`${home}/games/${id}${part}`),
    );
    if (game.voided_at === null)
      await keepReport(`${reports}/games/${id}/story`);
  });

  await each(ids(await keepReport(`${reports}/sessions`)), (id) =>
    keepReport(`${reports}/sessions/${id}`),
  );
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
  // Season Wrapped is a surprise until the season is over.
  const wrapped = await get<Report>(`${reports}/wrapped`);
  if (Date.now() >= Date.parse(wrapped.data.end as string))
    await keepReport(`${reports}/wrapped`);
  await each(
    [
      "overview",
      "ratings",
      "lines",
      "quarters",
      "outcomes",
      "consistency",
      "careers",
      "goals",
      "balance",
      "session_order",
      "closeness",
    ],
    (name) => keepReport(`${reports}/${name}`),
  );
  await trends("squad", "", teamMetrics);

  const people = await each(["player", "build"], async (kind) => {
    const lists = await each(["win_rate", ...playerMetrics], (metric) =>
      keepReport(`${reports}/${kind}s?metric=${metric}`, { paged: true }),
    );
    return { kind, found: ids(lists[0] ?? {}) };
  });

  const lists = [2, 3, 4].flatMap((size) =>
    [
      "lineups?",
      "lineups?group=players&",
      "combinations?by=build&",
      "combinations?by=position&",
    ].flatMap((group) =>
      ["win_rate", ...teamMetrics].flatMap((metric) =>
        ["", "5", "10", "20"].map((least) => ({ size, group, metric, least })),
      ),
    ),
  );
  await each(lists, async ({ size, group, metric, least }) => {
    const found = await keepReport(
      `${reports}/${group}size=${size}&metric=${metric}&min_games=${least}`,
      { paged: true },
    );
    if (group !== "lineups?" || metric !== "win_rate" || least) return;
    await each(ids(found), async (id) => {
      await keepReport(`${reports}/lineups/${id}`);
      await trends("lineup", id, teamMetrics);
    });
  });

  // The pages that offer months: a player, a build and Defence.
  await each([undefined, ...months], async (month) => {
    const within = month && { month };
    const one = async (kind: string, id: string) => {
      const { record } = await keepReport(`${reports}/${kind}s/${id}`, within);
      if (month && (record as { games: number }).games === 0) return; // the page asks nothing else
      await each(["player", "build"], (by) =>
        keepReport(`${reports}/${kind}s/${id}/teammates?by=${by}`, within),
      );
      await trends(
        kind,
        id,
        kind === "build" ? buildMetrics : playerMetrics,
        within,
      );
      if (kind === "build") {
        await keepReport(`${reports}/matchups?by=build&build_id=${id}`, within);
        await keepReport(`${reports}/builds/${id}/games`, within);
      }
    };
    await each(people, ({ kind, found }) => each(found, (id) => one(kind, id)));
    await each(["", "&classification=confirmed"], async (more) => {
      await keepReport(`${reports}/matchups?by=position${more}`, within);
      const defenders = await keepReport(`${reports}/matchups?${more}`, within);
      await each(ids(defenders, "player_id"), (id) =>
        trends("defender", id, defenceMetrics, { more, ...within }),
      );
    });
  });
}

const file = await seal(bundle, SITE_PASSWORD);
await writeFile(OUT, file);
console.log(
  `Saved ${Object.keys(bundle.answers).length + Object.keys(bundle.reports).length} answers in ${Math.ceil(file.length / 1024)} KB`,
);
