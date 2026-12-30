import {
  ApiError,
  type FieldError,
  type GameDraft,
  type Side,
  type Stats,
} from "../../api/client";

/** The numbers of a box score, in the order of the screen. */
export const counts: { key: keyof Stats; short: string; label: string }[] = [
  { key: "pts", short: "PTS", label: "Points" },
  { key: "reb", short: "REB", label: "Rebounds" },
  { key: "ast", short: "AST", label: "Assists" },
  { key: "stl", short: "STL", label: "Steals" },
  { key: "blk", short: "BLK", label: "Blocks" },
  { key: "pf", short: "FLS", label: "Fouls" },
  { key: "tov", short: "TO", label: "Turnovers" },
  { key: "fgm", short: "FGM", label: "Field goals made" },
  { key: "fga", short: "FGA", label: "Field goals attempted" },
  { key: "tpm", short: "3PM", label: "Three-pointers made" },
  { key: "tpa", short: "3PA", label: "Three-pointers attempted" },
  { key: "ftm", short: "FTM", label: "Free throws made" },
  { key: "fta", short: "FTA", label: "Free throws attempted" },
];

export const positions = ["PG", "SG", "SF", "PF", "C"];
export const sides: { side: Side; label: string }[] = [
  { side: "ours", label: "Your team" },
  { side: "opponent", label: "Opponent" },
];

const noStats = () =>
  Object.fromEntries(counts.map((c) => [c.key, null])) as Stats;

/** Ten empty rows, for entering a game by hand. */
export const emptyGame: GameDraft = {
  our_score: null,
  opponent_score: null,
  result: null,
  ended_early: false,
  opponent_name: null,
  quarters: { ours: [], opponent: [] },
  participants: sides.flatMap(({ side }) =>
    positions.map((position, i) => ({
      side,
      slot: i + 1,
      gamertag: null,
      is_ai: false,
      player_id: null,
      build_id: null,
      position_played: position,
      left_early: null,
      grade: null,
      stats: noStats(),
    })),
  ),
  team_stats: { ours: noStats(), opponent: noStats() },
};

type Leaf = string | number | boolean | null;

/** Copies plain data, replacing every single value. The path looks like participants[2].stats.fgm. */
function mapLeaves(
  value: unknown,
  path: string,
  leaf: (path: string, value: Leaf) => Leaf,
): unknown {
  if (Array.isArray(value))
    return value.map((v, i) => mapLeaves(v, `${path}[${i}]`, leaf));
  if (typeof value === "object" && value !== null)
    return Object.fromEntries(
      Object.entries(value).map(([key, v]) => [
        key,
        mapLeaves(v, path ? `${path}.${key}` : key, leaf),
      ]),
    );
  return leaf(path, value as Leaf);
}

/** Gives both teams at least four quarters, so each has a box. */
export function withQuarters(draft: GameDraft): GameDraft {
  const { ours, opponent } = draft.quarters;
  const length = Math.max(4, ours?.length ?? 0, opponent?.length ?? 0);
  const fill = (side: (number | null)[] | null) =>
    Array.from({ length }, (_, i) => side?.[i] ?? null);
  return {
    ...draft,
    quarters: { ours: fill(ours), opponent: fill(opponent) },
  };
}

/** What the form shows, by path. Not recorded is empty. */
export function toTexts(draft: GameDraft) {
  const texts: Record<string, string> = {};
  mapLeaves(draft, "", (path, value) => {
    texts[path] = value === null || value === false ? "" : String(value);
    return value;
  });
  return texts;
}

export const isNumber =
  /^(our_score|opponent_score|quarters|team_stats)|\.stats\./;

/** The reverse of toTexts. Empty becomes null and never zero. */
export function toDraft(shape: GameDraft, texts: Record<string, string>) {
  const bad: FieldError[] = [];
  const draft = mapLeaves(shape, "", (field, value) => {
    if (field.endsWith(".slot")) return value;
    const text = (texts[field] ?? "").trim();
    if (typeof value === "boolean") return text !== "";
    if (text === "" || !isNumber.test(field)) return text || null;
    if (/^\d{1,4}$/.test(text)) return Number(text);
    bad.push({
      field,
      code: "not_a_number",
      message: "Must be a whole number",
    });
    return null;
  }) as GameDraft;
  if (bad.length > 0)
    throw new ApiError("validation_failed", "Some values are not valid", bad);
  return draft;
}

/** Exchanges the two teams. Players, builds and who left early are cleared, because they belong to our side only. */
export function swapSides(texts: Record<string, string>) {
  const other = { ours: "opponent", opponent: "ours" } as const;
  return Object.fromEntries(
    Object.entries(texts).map(([field, text]) => {
      if (field === "our_score") return ["opponent_score", text];
      if (field === "opponent_score") return ["our_score", text];
      if (field === "result")
        return [field, { win: "loss", loss: "win" }[text] ?? ""];
      if (field.endsWith(".side")) return [field, other[text as Side]];
      if (/\.(player_id|build_id|left_early)$/.test(field)) return [field, ""];
      return [
        field.replace(
          /^(quarters|team_stats)\.(ours|opponent)/,
          (_, group: string, side: Side) => `${group}.${other[side]}`,
        ),
        text,
      ];
    }),
  );
}
