import type { Metric } from "../api/client";

export const formats = {
  number: (v: number) => v.toFixed(1),
  percent: (v: number) => `${(v * 100).toFixed(1)}%`,
  signed: (v: number) => (v > 0 ? "+" : "") + v.toFixed(1),
  /** The difference between two percentages. */
  points: (v: number) => `${v > 0 ? "+" : ""}${(v * 100).toFixed(1)} points`,
};

export const show = (value: number, format: keyof typeof formats) =>
  formats[format](value).replace("-", "−");

const reasons: Record<string, string> = {
  no_games: "No games yet",
  not_recorded: "Not recorded",
  no_attempts: "No attempts",
};

/** One number from the API. It names its own number of games only when some of the games lack the value. */
export function MetricValue({
  metric,
  format,
  games,
  large = false,
}: {
  metric: Metric;
  format: keyof typeof formats;
  /** How many games the record beside it has. Null where the place already says which games are meant. */
  games: number | null;
  /** For the few numbers that a page is about. */
  large?: boolean;
}) {
  if (metric.value === null)
    return (
      <span className="text-quiet">
        {reasons[metric.unavailable_reason ?? ""] ?? "Not available"}
      </span>
    );
  return (
    <span className="inline-block">
      <span
        className={
          large ? "figure text-title" : "data text-value font-semibold"
        }
      >
        {show(metric.value, format)}
      </span>
      {metric.estimate && <span className="text-note text-quiet"> (est.)</span>}
      {games !== null && metric.sample_size !== games && (
        <span className="block text-note text-quiet">
          in {metric.sample_size} of {games} games
        </span>
      )}
    </span>
  );
}
