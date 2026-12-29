import type { formats } from "./components/MetricValue";

type Definition = {
  label: string;
  format: keyof typeof formats;
  /** Which direction is better. Left out where neither is. */
  better?: "higher" | "lower";
};

const higher = "higher" as const;
const lower = "lower" as const;

/** How the metrics of the API are named and written. docs/analytics.md has their formulas. */
export const metrics: Record<string, Definition> = {
  win_rate: { label: "Win rate", format: "percent", better: higher },
  margin: { label: "Scoring margin", format: "signed", better: higher },
  points: { label: "Points", format: "number", better: higher },
  points_scored: { label: "Points scored", format: "number", better: higher },
  points_conceded: {
    label: "Points conceded",
    format: "number",
    better: lower,
  },
  game_score: { label: "Game Score", format: "number", better: higher },
  rebounds: { label: "Rebounds", format: "number", better: higher },
  assists: { label: "Assists", format: "number", better: higher },
  steals: { label: "Steals", format: "number", better: higher },
  blocks: { label: "Blocks", format: "number", better: higher },
  turnovers: { label: "Turnovers", format: "number", better: lower },
  fouls: { label: "Fouls", format: "number", better: lower },
  fg_pct: { label: "Field goals", format: "percent", better: higher },
  three_pct: { label: "Three-pointers", format: "percent", better: higher },
  ft_pct: { label: "Free throws", format: "percent", better: higher },
  efg_pct: {
    label: "Effective field goals",
    format: "percent",
    better: higher,
  },
  two_pct: { label: "Two-pointers", format: "percent", better: higher },
  fgm: { label: "Field goals made", format: "number", better: higher },
  fga: { label: "Field goal attempts", format: "number" },
  three_made: {
    label: "Three-pointers made",
    format: "number",
    better: higher,
  },
  three_attempts: { label: "Three-point attempts", format: "number" },
  two_made: { label: "Two-pointers made", format: "number", better: higher },
  two_attempts: { label: "Two-point attempts", format: "number" },
  ftm: { label: "Free throws made", format: "number", better: higher },
  fta: { label: "Free throw attempts", format: "number" },
  ts_pct: { label: "True shooting", format: "percent", better: higher },
  ast_to: { label: "Assists per turnover", format: "number", better: higher },
  rebound_share: {
    label: "Share of all rebounds",
    format: "percent",
    better: higher,
  },
  usage_proxy: { label: "Share of our attempts", format: "percent" },
  scoring_share: { label: "Share of our points", format: "percent" },
  matchup_plus_minus: { label: "Matchup plus/minus", format: "signed" },
  rebound_margin: { label: "Rebound margin", format: "signed", better: higher },
  turnovers_forced: {
    label: "Opponent's turnovers",
    format: "number",
    better: higher,
  },
  opponent_points: {
    label: "Opponent's points",
    format: "number",
    better: lower,
  },
  opponent_assists: {
    label: "Opponent's assists",
    format: "number",
    better: lower,
  },
  opponent_rebounds: {
    label: "Opponent's rebounds",
    format: "number",
    better: lower,
  },
  opponent_fg_pct: {
    label: "Opponent's field goals",
    format: "percent",
    better: lower,
  },
  opponent_three_pct: {
    label: "Opponent's three-pointers",
    format: "percent",
    better: lower,
  },
  opponent_efg_pct: {
    label: "Opponent's effective field goals",
    format: "percent",
    better: lower,
  },
  opponent_ts_pct: {
    label: "Opponent's true shooting",
    format: "percent",
    better: lower,
  },
};

const shared = [
  "fg_pct",
  "three_pct",
  "ft_pct",
  "efg_pct",
  "ts_pct",
  "assists",
  "turnovers",
  "ast_to",
  "rebounds",
  "steals",
  "blocks",
  "fouls",
];

export const playerMetrics = [
  "points",
  "game_score",
  ...shared,
  "rebound_share",
  "usage_proxy",
  "scoring_share",
  "matchup_plus_minus",
];

/** A build's page: the player metrics with made and attempted beside each shooting percentage. */
export const buildMetrics = playerMetrics.flatMap((key) =>
  key === "three_pct"
    ? [
        "three_made",
        "three_attempts",
        "three_pct",
        "two_made",
        "two_attempts",
        "two_pct",
      ]
    : key === "ft_pct"
      ? ["ftm", "fta", "ft_pct"]
      : [key],
);

/** What a player or build page shows first and largest. */
export const mainMetrics = [
  "points",
  "rebounds",
  "assists",
  "game_score",
  "efg_pct",
];

/** Plus/minus is no measure of one defender, so it never stands under defence. */
const groups = [
  {
    title: "Passing and ball control",
    keys: ["ast_to", "turnovers"],
  },
  {
    title: "Rebounds and defence",
    keys: ["rebound_share", "steals", "blocks", "fouls"],
  },
  {
    title: "Role and matchup",
    keys: ["usage_proxy", "scoring_share", "matchup_plus_minus"],
  },
];

/** The metrics that aren't main ones, by what they are about. What no other group names is about shooting. */
export function grouped(keys: string[]) {
  const named = [...mainMetrics, ...groups.flatMap((g) => g.keys)];
  return [
    { title: "Shooting", keys: keys.filter((k) => !named.includes(k)) },
    ...groups.map((g) => ({
      ...g,
      keys: g.keys.filter((k) => keys.includes(k)),
    })),
  ];
}

export const teamMetrics = [
  "margin",
  "points_scored",
  "points_conceded",
  ...shared,
  "rebound_margin",
  "opponent_fg_pct",
  "opponent_three_pct",
  "opponent_efg_pct",
  "opponent_rebounds",
  "turnovers_forced",
];

export const defenceMetrics = [
  "opponent_points",
  "opponent_assists",
  "opponent_rebounds",
  "opponent_fg_pct",
  "opponent_three_pct",
  "opponent_efg_pct",
  "opponent_ts_pct",
  "turnovers_forced",
  "steals",
  "blocks",
  "margin",
  "matchup_plus_minus",
];

/** Basketball Reference's shooting columns: short label and metric. */
export const shootingColumns: [label: string, key: string][] = [
  ["FGM", "fgm"],
  ["FGA", "fga"],
  ["FG%", "fg_pct"],
  ["3PM", "three_made"],
  ["3PA", "three_attempts"],
  ["3P%", "three_pct"],
  ["2PM", "two_made"],
  ["2PA", "two_attempts"],
  ["2P%", "two_pct"],
  ["eFG%", "efg_pct"],
  ["FTM", "ftm"],
  ["FTA", "fta"],
  ["FT%", "ft_pct"],
];

export const metric = (key: string): Definition =>
  metrics[key] ?? { label: key, format: "number" };
