import type { WinRecord } from "../api/analytics";
import { show } from "./MetricValue";

export const gamesLabel = (n: number) => `${n} ${n === 1 ? "game" : "games"}`;

export const wins = (r: WinRecord) => `${r.wins}–${r.losses}`;

/** A record in words. It also says how many games the numbers below it rest on. */
export function RecordLine({ record }: { record: WinRecord }) {
  const { value } = record.win_rate;
  if (value === null) return <p className="text-quiet">No games yet.</p>;
  return (
    <p className="text-title font-bold [font-stretch:78%]">
      Won {record.wins} of {gamesLabel(record.games)}{" "}
      <span className="text-section font-normal text-quiet">
        {show(value, "percent")}
      </span>
    </p>
  );
}

export const orderNote =
  "In order of win rate, where a short record counts for less. 5 games are needed for a rank.";
