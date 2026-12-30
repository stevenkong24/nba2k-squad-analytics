import { useQuery } from "@tanstack/react-query";
import { useOutletContext, useParams } from "react-router";

import { api, type Game, type GamePlayer, type Squad } from "../../api/client";
import { isLeftEarly, leftEarlyLabels } from "../../components/LeftEarly";
import { counts } from "../import/gameDraft";

export function useGame() {
  const squad = useOutletContext<Squad>();
  const { gameId = "" } = useParams();
  const path = `/squads/${squad.id}/games/${gameId}`;
  const game = useQuery({
    queryKey: ["games", squad.id, "one", gameId],
    queryFn: ({ signal }) => api<Game>(path, { signal }),
  });
  return { path, game };
}

/** The result in words; the colour only repeats it. */
export function Result({ game }: { game: Game }) {
  const won = game.result === "win";
  return (
    <span className="tabular-nums">
      <span className="whitespace-nowrap">
        <strong className={won ? "text-win" : "text-loss"}>
          {won ? "Win" : "Loss"}
        </strong>{" "}
        {game.our_score}–{game.opponent_score}
      </span>
      {game.ended_early && (
        <span className="text-note text-quiet"> ended early</span>
      )}
    </span>
  );
}

/** Whether a game counts and whether it was changed after it was added. */
export const status = (game: Game) =>
  game.voided_at
    ? "Voided, doesn't count"
    : game.revision > 1
      ? "Changed since added"
      : "As added";

/** Who a row is, for somebody who does not know the gamertags. */
export const who = (p: GamePlayer) =>
  p.is_ai
    ? "AI player"
    : p.player_name !== null
      ? [p.player_name, p.build_nickname, p.position_played]
          .filter(Boolean)
          .join(", ")
      : p.side === "ours"
        ? "Not one of your players"
        : p.position_played;

const names: Record<string, string> = {
  our_score: "Your score",
  opponent_score: "Opponent's score",
  result: "Result",
  ended_early: "Ended early",
  opponent_name: "Opponent's name",
  voided: "Voided",
  gamertag: "Gamertag",
  is_ai: "AI player",
  player_name: "Player",
  build_nickname: "Build",
  position_played: "Position played",
  left_early: "Left early",
  grade: "Grade",
  ...Object.fromEntries(counts.map((c) => [c.key, c.label])),
};

/** Names a field of the history, such as ours[1].stats.pts, without technical terms. */
export function changedField(field: string, game: Game) {
  const last = field.split(".").at(-1) ?? field;
  const quarter = /^quarters\.(ours|opponent)(?:\[(\d+)\])?/.exec(field);
  if (quarter)
    return `Quarter${quarter[2] ? ` ${Number(quarter[2]) + 1}` : "s"}, ${quarter[1] === "ours" ? "your team" : "opponent"}`;
  const total = /^team_stats\.(ours|opponent)/.exec(field);
  if (total)
    return `${names[last] ?? last}, ${total[1] === "ours" ? "your" : "opponent's"} total`;
  const row = /^(ours|opponent)\[(\d)\]/.exec(field);
  if (row) {
    const player = game.participants.find(
      (p) => p.side === row[1] && p.slot === Number(row[2]),
    );
    const place = `${row[1] === "ours" ? "your" : "opponent's"} row ${row[2]}`;
    return `${names[last] ?? last}, ${player?.gamertag ?? place}`;
  }
  return names[last] ?? last;
}

export const shown = (value: unknown, field = "") =>
  value === null || value === undefined || value === ""
    ? field.endsWith(".left_early")
      ? "no"
      : "not recorded"
    : isLeftEarly(value) && field.endsWith(".left_early")
      ? leftEarlyLabels[value].toLowerCase()
      : typeof value === "boolean"
        ? value
          ? "yes"
          : "no"
        : String(value);
