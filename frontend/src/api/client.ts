import { answer } from "../published/answers";
import { readOnly } from "../published/mode";

export type FieldError = { field: string; code: string; message: string };

export type List<T> = {
  items: T[];
  total: number;
  limit: number;
  offset: number;
};

export type Metric = {
  value: number | null;
  sample_size: number;
  reliability: "insufficient" | "low" | "moderate" | "high";
  estimate: boolean;
  unavailable_reason: string | null;
};

export type Squad = {
  id: string;
  name: string;
  created_at: string;
  updated_at: string;
};

export type Build = {
  id: string;
  player_id: string;
  edition: string;
  nickname: string;
  position: string;
  height_in: number | null;
  weight_lb: number | null;
  wingspan_in: number | null;
  overall: number | null;
  attributes: Record<string, number | null>;
  ingestion_id?: string | null;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
};

export type Attribute = {
  key: string;
  label: string;
  category: string;
  min: number;
  max: number;
};

/** Every failed request, in the problem shape from docs/api-contracts.md. The type "unreachable" is added here. */
export class ApiError extends Error {
  override name = "ApiError";
  constructor(
    readonly type: string,
    message: string,
    readonly fields: FieldError[] = [],
    readonly requestId?: string,
  ) {
    super(message);
  }
}

type Problem = {
  type: string;
  title: string;
  request_id: string;
  errors: FieldError[];
};

export async function api<T>(
  path: string,
  options: { method?: string; body?: unknown; signal?: AbortSignal } = {},
): Promise<T> {
  const { method = "GET", body, signal } = options;
  if (readOnly) return answer(path, method, body) as T;
  const form = body instanceof FormData; // the browser sets its content type
  let response: Response;
  try {
    response = await fetch(`/api/v1${path}`, {
      method,
      signal: signal ?? null,
      ...(form && { body }),
      ...(body !== undefined &&
        !form && {
          body: JSON.stringify(body),
          headers: { "Content-Type": "application/json" },
        }),
    });
  } catch (error) {
    if (signal?.aborted) throw error;
    throw unreachable();
  }
  if (response.status === 204) return undefined as T;
  const type = response.headers.get("Content-Type") ?? "";
  if (type.startsWith("application/problem+json")) {
    const p = (await response.json()) as Problem;
    throw new ApiError(p.type, p.title, p.errors, p.request_id);
  }
  // The dev proxy answers with a plain error page when the API is not running.
  if (!response.ok || !type.startsWith("application/json")) throw unreachable();
  return (await response.json()) as T;
}

function unreachable() {
  return new ApiError(
    "unreachable",
    "The app can't reach its server. Check that the API is running (make api), then try again.",
  );
}

export type Gamertag = {
  gamertag: string;
  is_current: boolean;
  created_at: string;
};

export type Player = {
  id: string;
  display_name: string;
  bio: string | null;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
  gamertags: Gamertag[];
};

export type Member = {
  player_id: string;
  display_name: string;
  joined_at: string;
};

export type Extracted<T> = {
  value: T | null;
  confidence: "high" | "medium" | "low";
};

export type BuildPayload = {
  gamertag: Extracted<string>;
  name: Extracted<string>;
  position: Extracted<string>;
  height_in: Extracted<number>;
  weight_lb: Extracted<number>;
  wingspan_in: Extracted<number>;
  overall: Extracted<number>;
  attributes: Record<string, Extracted<number>>;
  notes?: string[];
};

export type BuildDraft = {
  player_id: string | null;
  nickname: string | null;
  position: string | null;
  height_in: number | null;
  weight_lb: number | null;
  wingspan_in: number | null;
  overall: number | null;
  attributes: Record<string, number | null> | null;
};

export type Finding = FieldError & { severity: "blocking" | "warning" };

export type IngestionStatus =
  | "extracting"
  | "extraction_failed"
  | "needs_review"
  | "confirmed"
  | "discarded";

export type Ingestion<Payload = BuildPayload, Draft = BuildDraft> = {
  id: string;
  edition: string;
  status: IngestionStatus;
  revision: number;
  upload_ids: string[];
  extraction: { payload: Payload | null; error: string | null };
  draft: Draft | null;
  findings: Finding[] | null;
  build_id?: string | null;
  game_id?: string | null;
  /** Set when an upload found this earlier ingestion instead of making one. */
  repeated?: boolean;
};

export type IngestionSummary = {
  id: string;
  kind: "build" | "game";
  status: IngestionStatus;
  upload_ids: string[];
  created_at: string;
};

export type Stats = Record<
  | "pts"
  | "reb"
  | "ast"
  | "stl"
  | "blk"
  | "pf"
  | "tov"
  | "fgm"
  | "fga"
  | "tpm"
  | "tpa"
  | "ftm"
  | "fta",
  number | null
>;

export type Side = "ours" | "opponent";

/** Why a player left before the end. */
export type LeftEarly = "graded_out" | "fouled_out";

export type Participant = {
  side: Side;
  slot: number;
  gamertag: string | null;
  is_ai: boolean;
  player_id: string | null;
  build_id: string | null;
  position_played: string | null;
  left_early: LeftEarly | null;
  grade: string | null;
  stats: Stats;
};

/** What a person can enter about a game. Null means not recorded. */
export type GameDraft = {
  our_score: number | null;
  opponent_score: number | null;
  result: string | null;
  ended_early: boolean;
  opponent_name: string | null;
  quarters: Record<Side, (number | null)[] | null>;
  participants: Participant[];
  team_stats: Record<Side, Stats>;
};

export type Suggestion = {
  match: {
    status: string;
    player_id: string | null;
    reason: string;
    candidates: { player_id: string; display_name: string; gamertag: string }[];
  };
  build: {
    build_id: string | null;
    confidence: "medium" | "low";
    reasons: string[];
    options: {
      build_id: string;
      nickname: string;
      position: string;
      height_in: number | null;
      overall: number | null;
      games: number;
    }[];
  } | null;
};

export type GameIngestion = Ingestion<{ notes?: string[] }, GameDraft> & {
  suggestions: Suggestion[] | null;
  changes: { field: string; before: unknown; after: unknown }[] | null;
  duplicates: { game_id: string; created_at: string; exact: boolean }[] | null;
  /** Fields that the reader was not sure about. */
  unsure: string[] | null;
};

export type GamePlayer = Participant & {
  id: string;
  player_name: string | null;
  build_nickname: string | null;
};

export type Game = Omit<GameDraft, "participants"> & {
  id: string;
  edition: string;
  revision: number;
  participants: GamePlayer[];
  upload_ids: string[];
  /** From the screenshot's name; null when it has none. */
  played_at: string | null;
  voided_at: string | null;
  created_at: string;
  updated_at: string;
};

export type GameEvent = {
  action: "confirmed" | "imported" | "corrected" | "voided" | "restored";
  reason: string | null;
  changes: { field: string; before: unknown; after: unknown }[];
  created_at: string;
};

export type Defender = {
  participant_id: string;
  classification: "confirmed" | "assumed" | "unavailable";
  reason: string;
  opponent_ids: string[] | null;
  /** Whom the arrows on the screenshot point at. A hint, not a record. */
  marked_opponent_id: string | null;
};

export type Assignments = { game_revision: number; defenders: Defender[] };
