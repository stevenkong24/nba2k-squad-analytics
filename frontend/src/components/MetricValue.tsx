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

const tiers: Record<Metric["reliability"], [label: string, filled: number]> = {
  insufficient: ["Too few games", 0],
  low: ["Low", 1],
  moderate: ["Moderate", 2],
  high: ["High", 3],
};

/** How far a number can be trusted, in words. The bars only repeat it. */
export function Reliability({ tier }: { tier: Metric["reliability"] }) {
  const [label, filled] = tiers[tier];
  return (
    <span className="whitespace-nowrap">
      <span aria-hidden="true" className="mr-1.5 inline-flex gap-0.5">
        {[0, 1, 2].map((i) => (
          <span
            key={i}
            className={`h-2.5 w-1.5 rounded-mark border ${i < filled ? "border-ink bg-ink" : "border-control"}`}
          />
        ))}
      </span>
      <span className="sr-only">Reliability: </span>
      {label}
    </span>
  );
}

/** One number from the API with its evidence. It takes the whole metric, so the sample size cannot be left out. */
export function MetricValue({
  metric,
  format,
}: {
  metric: Metric;
  format: keyof typeof formats;
}) {
  const games = `${metric.sample_size} ${metric.sample_size === 1 ? "game" : "games"}`;
  if (metric.value === null)
    return (
      <span className="text-quiet">
        {reasons[metric.unavailable_reason ?? ""] ?? "Not available"}
        {metric.sample_size > 0 && ` in ${games}`}
      </span>
    );
  return (
    <span className="inline-block">
      <span className="text-section font-semibold tabular-nums">
        {show(metric.value, format)}
      </span>
      {metric.estimate && <span className="text-note text-quiet"> (est.)</span>}
      <span className="block text-note text-quiet">
        {games}, <Reliability tier={metric.reliability} />
      </span>
    </span>
  );
}
