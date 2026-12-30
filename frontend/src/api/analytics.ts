import { useQueries, useQuery } from "@tanstack/react-query";
import { useOutletContext, useSearchParams } from "react-router";

import { rangeQuery } from "../components/DateRange";

import {
  api,
  type LeftEarly,
  type Metric,
  type Squad,
  type Stats,
} from "./client";

export type WinRecord = {
  games: number;
  wins: number;
  losses: number;
  win_rate: Metric;
  adjusted_win_rate: number | null;
  interval: { low: number; high: number } | null;
};

export type Metrics = Record<string, Metric>;
export type Summary = { record: WinRecord; metrics: Metrics };
export type Entry = Summary & { id: string; rank: number | null };
export type Ranked<T = Entry> = { items: T[]; total: number; metric: string };

export type GameResult = {
  game_id: string;
  added_at: string;
  played_at: string | null;
  won: boolean;
  scored: number;
  conceded: number;
  margin: number;
  ended_early: boolean;
};

/** One game of a build or player, newest first. */
export type LogEntry = GameResult & {
  build_id: string;
  position_played: string;
  left_early: LeftEarly | null;
  line: Stats;
  game_score: number | null;
  two_pm: number | null;
  two_pa: number | null;
  two_pct: number | null;
  three_pct: number | null;
  ft_pct: number | null;
  matchup: "confirmed" | "assumed" | "unavailable";
  opponent_position: string | null;
  opponent: Stats | null;
  matchup_plus_minus: number | null;
};

/** One player's game, among every line of the squad. */
export type GameLine = LogEntry & {
  player_id: string;
  milestones: Milestone[];
};
export type Milestone =
  "triple_double" | "double_double" | "40_points" | "30_points";

export type Lines = {
  items: GameLine[];
  records: {
    key: string;
    kind: "fame" | "shame";
    entries: {
      place: number;
      game_id: string;
      player_id: string;
      build_id: string;
      value: number;
    }[];
  }[];
  milestones: {
    player_id: string;
    double_doubles: number;
    triple_doubles: number;
    thirty_point_games: number;
    forty_point_games: number;
  }[];
  /** Who left early most often, by reason; no holders when it never happened. */
  exits: {
    reason: LeftEarly;
    holders: {
      place: number;
      player_id: string;
      count: number;
      game_ids: string[];
    }[];
  }[];
};

export type Overview = Summary & {
  /** The last 5 games minus all before them. A metric with fewer than 5 games on either side is left out. */
  recent_change: Record<string, number>;
  form: GameResult[];
  streak: { won: boolean; games: number } | null;
  guest_games: number;
  ended_early_games: number;
  conflict_game_ids: string[];
};

/** How much one statistic differs from game to game. The last four are null with fewer than 5 games. */
export type Spread = {
  sample_size: number;
  reliability: Metric["reliability"];
  low: number | null;
  median: number | null;
  high: number | null;
  lower_quartile: number | null;
  upper_quartile: number | null;
  big_games: number | null;
  poor_games: number | null;
};
export type Consistency = {
  items: { player_id: string; points: Spread; game_score: Spread }[];
};

/** The squad's wins beside its losses. */
export type Outcomes = {
  won: Summary;
  lost: Summary;
  difference: Record<string, number>;
  guest_games: number;
  ended_early_games: number;
};

/** When games are won and lost. */
export type Quarters = {
  games: number;
  quarters: {
    quarter: number;
    scored: Metric;
    conceded: Metric;
    margin: Metric;
    won: number;
    tied: number;
    lost: number;
  }[];
  checkpoints: {
    after: number;
    leading: WinRecord;
    tied: WinRecord;
    trailing: WinRecord;
    comebacks: GameResult[];
    lost_leads: GameResult[];
  }[];
  overtime: WinRecord;
  ended_early_games: number;
  conflict_games: number;
  not_recorded_games: number;
};

export type CloseSplit = {
  close: Summary;
  other: Summary;
  difference: Record<string, number>;
};
/** Games decided by a few points beside the others. */
export type Closeness = {
  limit: number;
  team: CloseSplit;
  players: (CloseSplit & { player_id: string })[];
  ended_early_games: number;
};

/** Games by their place in the session. Place 4 is the fourth and later. */
export type SessionOrder = {
  items: {
    place: number;
    team: Summary;
    players: (Summary & { player_id: string })[];
  }[];
  undated_games: number;
};

/** Games in which one player carried the scoring beside the others. */
export type Balance = {
  limit: number;
  balanced: Summary;
  top_heavy: Summary;
  left_out_games: number;
};

export type Goal = {
  id: string;
  metric: string;
  direction: "at_most" | "at_least";
  /** A percentage is a fraction. */
  target: number;
};
/** How often each goal was met. Games without a value count neither way. */
export type Goals = {
  items: (Goal & {
    /** Worked out from wins and losses, not set by a person. */
    automatic: boolean;
    met: Metric;
    when_met: WinRecord;
    when_missed: WinRecord;
    missing_games: number;
    last: (GameResult & { value: number | null; met: boolean | null })[];
  })[];
  /** Automatic goals need this many wins and as many losses. */
  needed: number;
  wins: number;
  losses: number;
  guest_games: number;
  ended_early_games: number;
};

export type Careers = {
  items: {
    player_id: string;
    games: number;
    totals: {
      key: string;
      total: number | null;
      missing_games: number;
      next: number;
      remaining: number;
    }[];
  }[];
};

export type Session = {
  id: string;
  start: string;
  end: string;
  games: number;
  wins: number;
  losses: number;
};
export type Sessions = { items: Session[]; undated_games: number };

export type Award = {
  key: "player" | "scorer" | "matchup" | "improved";
  winners: {
    player_id: string;
    value: number;
    games: number;
    assumed_games: number;
  }[];
};
export type Awards = {
  items: { month: string; games: number; awards: Award[] }[];
};

type Entrant = Lines["records"][number]["entries"][number];
/** The recap of one evening. */
export type SessionDetail = Session & {
  results: GameResult[];
  players: {
    player_id: string;
    games: number;
    totals: Stats;
    metrics: Metrics;
  }[];
  lines: GameLine[];
  best: Entrant[];
  worst: Entrant[];
  awards: Award[];
  records: (Entrant & { key: string; kind: "fame" | "shame" })[];
  lineups: { id: string; members: Place[]; games: number; wins: number }[];
};

/** The season as a story. Lists hold more than one entry only when it is shared. */
export type Wrapped = {
  end: string;
  undated_games: number;
  squad: {
    games: number;
    wins: number;
    losses: number;
    sessions: number;
    biggest_win: GameResult[];
    heaviest_loss: GameResult[];
    points: { player_id: string; total: number; missing_games: number }[];
    total_points: number | null;
    best_sessions: Session[];
    comebacks: (GameResult & { deficit: number; after: number })[];
    lineups: SessionDetail["lineups"];
    awards: Award[];
    titles: Title[];
  };
  players: {
    player_id: string;
    games: number;
    wins: number;
    losses: number;
    totals: Careers["items"][number]["totals"];
    best: GameLine[];
    worst: GameLine[];
    builds: { build_id: string; games: number; wins: number }[];
    /** Only those with 5 games. */
    averages: Metrics;
    records: { key: string; value: number; shared: boolean }[];
    title: Title | null;
  }[];
};
export type Title = {
  player_id: string;
  /** A metric, or glue. */
  key: string;
  value: number;
  average: number;
};

/** How one game went, in words. */
export type Story = {
  sentences: string[];
  best: { player_id: string; game_score: number; line: Stats }[];
};

export type Coverage = {
  confirmed: number;
  assumed: number;
  unavailable: number;
  several_opponents: number;
};

export type Person = Summary & {
  positions: (Summary & { position: string; out_of_position_games: number })[];
  builds?: Entry[];
  matchups: Coverage;
  left_early: Record<LeftEarly, number>;
  compatibility?: {
    build_id: string;
    rank: number | null;
    record: WinRecord;
  }[];
};

export type Together = {
  id: string;
  with: Summary;
  without: Summary;
  difference: Record<string, number>;
};

export type Place = { player_id: string; build_id: string; position: string };

export type LineupEntry = Entry & {
  members: Place[];
  guest_games: number;
  ended_early_games: number;
};

export type LineupDetail = LineupEntry & {
  member_summaries: (Place & Summary)[];
  company: { player_ids: string[]; record: WinRecord }[];
  games: GameResult[];
};

export type Defence = {
  player_id: string | null;
  build_id: string | null;
  position: string | null;
  opponent_position: string | null;
  games: number;
  coverage: Coverage;
  metrics: Metrics;
};

export type MatchupReport = {
  note: string;
  coverage: Coverage;
  items: Defence[];
  open_games: GameResult[];
  open_total: number;
};

export type Point = {
  game_id: string | null;
  start: string;
  metric: Metric;
  rolling: Metric | null;
};

export type Names = {
  players: Record<string, string>;
  builds: Record<
    string,
    {
      player_id: string;
      nickname: string;
      position: string;
      archived: boolean;
    }
  >;
};

export type Report<T> = {
  data_revision: number;
  computed_at: string;
  names: Names;
  data: T;
};

export type Evidence = "historical" | "projection" | "insufficient_evidence";

export type Scores = {
  overall: number | null;
  available_weight: number;
  missing: string[];
  components: {
    key: string;
    value: number | null;
    games: number;
    average: number | null;
    adjusted: number | null;
    scale: number;
    inverted: boolean;
    score: number | null;
    weight: number;
  }[];
};

export type BuildRating = {
  id: string;
  position: string;
  rank: number | null;
  position_rank: number | null;
  position_total: number;
  record: WinRecord;
  matchups: Coverage;
  rating: Scores;
};

export type Evaluation = {
  members: Place[];
  evidence: Evidence;
  games: number;
  record: WinRecord;
  historical: Scores | null;
  projection: Scores | null;
  pairs: { members: [Place, Place]; games: number }[];
  strengths: { component: string; text: string }[];
  weaknesses: { component: string; text: string }[];
  explanation: string[];
};

type Basis = {
  weights: Record<string, number>;
  games: number;
  opponents: { positions: string[]; unknown_games: number } | null;
};

export type Evaluated = Basis & { evaluation: Evaluation };

export type Recommended = Basis & {
  candidates: number;
  historical: Evaluation[];
  historical_total: number;
  projections: Evaluation[];
  projection_total: number;
  insufficient_total: number;
  reason: string | null;
};

type Query = Record<string, string>;

function useRequest<T>() {
  const squad = useOutletContext<Squad>();
  const [address] = useSearchParams();
  return (path: string, query: Query) => {
    const params = new URLSearchParams(
      Object.entries({ ...query, ...rangeQuery(address) }).filter(
        ([, value]) => value !== "",
      ),
    );
    return {
      queryKey: ["analytics", squad.id, path, params.toString()],
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        api<Report<T>>(`/squads/${squad.id}/analytics/${path}?${params}`, {
          signal,
        }),
    };
  };
}

/** Loads a result from the analytics endpoints. Empty query values are left out. */
export function useReport<T>(path: string, query: Query = {}, enabled = true) {
  return useQuery({ ...useRequest<T>()(path, query), enabled });
}

/** The same result for several queries, in their order. */
export function useReports<T>(path: string, queries: Query[]) {
  const request = useRequest<T>();
  return useQueries({ queries: queries.map((q) => request(path, q)) });
}

export const playerName = (names: Names, id: string) =>
  names.players[id] ?? "Unknown player";
export const buildName = (names: Names, id: string) =>
  names.builds[id]?.nickname ?? "Unknown build";
