import type { LineupEntry, Names, Ranked, Report } from "../api/analytics";
import { ApiError, type Game, type List } from "../api/client";
import { canon, recommendKey, type Bundle } from "./bundle";

type Stored<T> = Pick<Report<T>, "names" | "data">;

let bundle: Bundle | undefined;

export const load = (opened: Bundle) => {
  bundle = opened;
};

export const publishedAt = () => bundle?.published_at;

export const monthsOf = (squadId: string) => bundle?.months[squadId] ?? [];

const absent = () =>
  new ApiError(
    "not_published",
    "This isn't in the published copy. Remove a filter, or look it up in the app itself.",
  );

/** Answers a request the way the API does, from the bundle. */
export function answer(path: string, method: string, body?: unknown): unknown {
  if (path.endsWith("/optimiser/recommend"))
    return recommend(path.replace("/optimiser/recommend", ""), body as Asked);
  if (method !== "GET")
    throw new ApiError("read_only", "Nothing can be changed here.");
  if (!bundle) throw absent();
  const url = new URL(path, "http://x");
  const query = url.searchParams;
  if (/^\/squads\/[^/]+\/games$/.test(url.pathname))
    return page(games(bundle, url.pathname, query), query);
  if (url.pathname.endsWith("/analytics/compare"))
    return compare(bundle, url.pathname, query);
  const key = canon(path);
  if (key in bundle.answers)
    return page(bundle.answers[key] as List<unknown>, query);
  const stored =
    report(bundle, key) ??
    (/\/analytics\/(lineups|combinations)$/.test(url.pathname)
      ? lineups(bundle, url, query)
      : undefined);
  if (!stored) throw absent();
  return { ...stored, data: page(stored.data as List<unknown>, query) };
}

type Asked = { preset: string; members: { player_id: string }[] };

function recommend(squad: string, { preset, members }: Asked) {
  const ids = members.map((m) => m.player_id);
  const found = bundle && report(bundle, recommendKey(squad, preset, ids));
  if (!found)
    throw new ApiError(
      "not_published",
      "There is no published answer for these four: somebody has no active build, or they have too many possible lineups. Use the app itself.",
    );
  return found;
}

function report(bundle: Bundle, key: string): Stored<unknown> | undefined {
  const packed = bundle.reports[key];
  return (
    packed && {
      names: bundle.pool[packed.names] as Names,
      data: {
        ...packed.data,
        ...(packed.ranked && {
          items: packed.ranked.map(([row, rank]) => ({
            ...(bundle.pool[row] as object),
            rank,
          })),
        }),
      },
    }
  );
}

/** Applies limit and offset. Answers without a list stay as they are. */
function page<T extends { items?: unknown[] }>(
  list: T,
  query: URLSearchParams,
) {
  const limit = Number(query.get("limit"));
  if (!limit || !Array.isArray(list.items)) return list;
  const from = Number(query.get("offset"));
  return { ...list, items: list.items.slice(from, from + limit) };
}

function games(
  bundle: Bundle,
  path: string,
  query: URLSearchParams,
): List<Game> {
  const all = bundle.answers[path] as List<Game> | undefined;
  if (!all) throw absent();
  const fits = (name: string, value: string | null) =>
    !query.get(name) || query.get(name) === value;
  const items = all.items.filter(
    (g) =>
      (query.get("include_voided") === "true" || g.voided_at === null) &&
      fits("result", g.result) &&
      (!["player_id", "build_id", "position"].some((f) => query.get(f)) ||
        g.participants.some(
          (p) =>
            p.side === "ours" &&
            p.player_id !== null &&
            fits("player_id", p.player_id) &&
            fits("build_id", p.build_id) &&
            fits("position", p.position_played),
        )),
  );
  return { ...all, items, total: items.length };
}

function compare(bundle: Bundle, path: string, query: URLSearchParams) {
  const list = path.replace(/compare$/, `${query.get("type")}s`);
  const sources = (
    query.get("type") === "lineup" ? ["", "?size=2", "?size=3"] : [""]
  ).flatMap((size) => report(bundle, list + size) ?? []) as Stored<Ranked>[];
  const items = (query.get("ids") ?? "").split(",").map((id) => {
    const found = sources.flatMap((s) => s.data.items).find((i) => i.id === id);
    if (!found) throw absent();
    return found;
  });
  return { ...sources[0], data: { items } };
}

/** The filters that every lineup in such a group passes or fails together, so leaving groups out changes no number. */
const safe: Record<string, string[]> = {
  "": ["player_id", "build_id", "position"],
  players: ["player_id"],
  build: ["player_id", "build_id"],
  position: ["position"],
};

/** A filtered list is the whole list without the groups that do not fit; the order stays and ranks close up. */
function lineups(bundle: Bundle, url: URL, query: URLSearchParams) {
  const rest = new URL(url);
  const wanted = ["player_id", "build_id", "position"].filter((name) => {
    rest.searchParams.delete(name);
    return query.get(name);
  });
  const by = query.get("group") ?? query.get("by") ?? "";
  if (wanted.some((name) => !safe[by]?.includes(name))) return undefined;
  const whole = report(bundle, canon(rest.pathname + rest.search));
  if (!whole) return undefined;
  const { names, data } = whole as Stored<Ranked<LineupEntry>>;
  const owner = (build: string) => names.builds[build]?.player_id;
  let rank = 0;
  const items = data.items
    .filter((l) =>
      l.members.some(
        (m) =>
          (!query.get("player_id") ||
            (m.player_id || owner(m.build_id)) === query.get("player_id")) &&
          (!query.get("build_id") || m.build_id === query.get("build_id")) &&
          (!query.get("position") || m.position === query.get("position")),
      ),
    )
    .map((l) => ({ ...l, rank: l.rank === null ? null : ++rank }));
  return { names, data: { ...data, items, total: items.length } };
}
