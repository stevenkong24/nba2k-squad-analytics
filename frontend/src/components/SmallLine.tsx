import { drawn } from "./TrendChart";

/**
 * A line without axes beside the number it belongs to, so a screen reader skips it. It always includes zero, and a missing
 * value interrupts it. The dot is the latest value.
 */
export function SmallLine({
  values,
  within = values,
}: {
  values: (number | null)[];
  /** Every value of the lines that share this scale. */
  within?: (number | null)[];
}) {
  const known = within.filter((v) => v !== null);
  const low = Math.min(0, ...known);
  const high = Math.max(0, ...known);
  const x = (i: number) =>
    values.length === 1 ? 50 : (i / (values.length - 1)) * 100;
  const y = (v: number) => (1 - (v - low) / (high - low || 1)) * 100;
  const path = drawn(values, x, y).replace(/M[\d.]+ [\d.]+/g, "$&h0"); // a lone value becomes a dot
  if (path === "") return null;
  const latest = values.at(-1) ?? null;
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 100 100"
      preserveAspectRatio="none"
      className="block h-8 w-full overflow-visible"
      fill="none"
    >
      <path
        d={`M0 ${y(0)}H100`}
        vectorEffect="non-scaling-stroke"
        stroke="var(--color-line)"
      />
      <path
        data-testid="small-line"
        d={path}
        vectorEffect="non-scaling-stroke"
        stroke="var(--color-series-1)"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      {latest !== null && (
        <path
          d={`M${x(values.length - 1)} ${y(latest)}h0`}
          vectorEffect="non-scaling-stroke"
          stroke="var(--color-ink)"
          strokeWidth="6"
          strokeLinecap="round"
        />
      )}
    </svg>
  );
}
