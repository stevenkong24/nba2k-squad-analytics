import type { WinRecord } from "../api/analytics";
import { Reliability, show } from "./MetricValue";

const enough = 5; // docs/analytics.md: fewer games are never ranked

export const gamesLabel = (n: number) => `${n} ${n === 1 ? "game" : "games"}`;

export const wins = (r: WinRecord) => `${r.wins}–${r.losses}`;

/** The scale above a column of ranges. */
export function WinScale() {
  return (
    <span
      aria-hidden="true"
      className="flex justify-between text-note font-normal text-quiet tabular-nums"
    >
      <span>0%</span>
      <span>50%</span>
      <span>100%</span>
    </span>
  );
}

/** The likely range of a win rate on a 0–100 scale, so a small sample looks as uncertain as it is. */
export function WinRange({ record }: { record: WinRecord }) {
  const { interval, adjusted_win_rate: adjusted, games } = record;
  if (!interval) return null;
  const ranked = games >= enough;
  return (
    <span aria-hidden="true" className="relative block h-4 min-w-32">
      <span className="absolute inset-x-0 top-1/2 h-px bg-control" />
      <span className="absolute left-1/2 h-full w-px bg-control" />
      <span
        className={`absolute top-1 h-2 rounded-mark ${ranked ? "bg-win" : "border border-dashed border-ink bg-raised"}`}
        style={{
          left: `${interval.low * 100}%`,
          width: `${(interval.high - interval.low) * 100}%`,
        }}
      />
      {ranked && adjusted !== null && (
        <span
          className="absolute h-4 w-1.5 -translate-x-1/2 rounded-mark border border-ground bg-ink"
          style={{ left: `${adjusted * 100}%` }}
        />
      )}
    </span>
  );
}

/** A record in words: the same evidence as the range, for reading. */
export function Evidence({ record }: { record: WinRecord }) {
  const { games, interval, adjusted_win_rate: adjusted } = record;
  if (!interval || record.win_rate.value === null)
    return <p className="text-quiet">No games yet.</p>;
  const missing = enough - games;
  return (
    <div>
      <p className="text-title font-bold [font-stretch:78%]">
        {missing > 0
          ? `Only ${gamesLabel(games)}, so not ranked`
          : `Won ${record.wins} of ${games} games`}
      </p>
      <p className="max-w-prose text-quiet">
        {missing > 0 && `Won ${record.wins} of them. `}
        The true win rate is probably between {show(
          interval.low,
          "percent",
        )}{" "}
        and {show(interval.high, "percent")}.
        {missing > 0
          ? ` ${missing} more ${missing === 1 ? "game is" : "games are"} needed for a ranking.`
          : ` Adjusted for the number of games it is ${show(adjusted ?? 0, "percent")}.`}{" "}
        <Reliability tier={record.win_rate.reliability} />
      </p>
      <div className="mt-2 max-w-xl">
        <WinScale />
        <WinRange record={record} />
      </div>
    </div>
  );
}

export const adjustedNote =
  "The adjusted win rate pulls a short record towards the squad's average, so a few lucky games don't top the list. The bar is the likely range of the true win rate, and the white mark is the adjusted rate. With fewer than 5 games nothing is ranked.";

/** The adjusted rate, or why there is none. */
export const Adjusted = ({ record }: { record: WinRecord }) =>
  record.games >= enough && record.adjusted_win_rate !== null ? (
    show(record.adjusted_win_rate, "percent")
  ) : (
    <span className="text-quiet">Not ranked</span>
  );
