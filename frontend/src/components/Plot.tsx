import type { ReactNode } from "react";

import type { formats } from "./MetricValue";

/** The horizontal place of one of some games, in percent. */
export const across = (i: number, count: number) =>
  count === 1 ? 50 : 1 + (i / (count - 1)) * 98;

/** The vertical place of a value between the first and the last tick, in percent from the top. */
export const down = (v: number, ticks: number[]) => {
  const bottom = ticks[0] ?? 0;
  return (1 - (v - bottom) / ((ticks.at(-1) ?? 1) - bottom)) * 100;
};

/** The mark of a point. The chosen one is a larger ring, so it doesn't rest on colour. */
export const markLook = (chosen: boolean) =>
  `absolute -translate-1/2 rounded-full transition-[width,height] duration-150 ${chosen ? "z-1 size-3.5 border-3 bg-ground" : "size-1.5 border-3"}`;

/** The axes of a chart over time, and the choice of one point by pointer, touch or arrow keys. */
export function Plot({
  label,
  spoken,
  format,
  ticks,
  count,
  index,
  onChoose,
  dates: [first, middle, last],
  lines,
  marks,
  ends,
}: {
  label: string;
  /** What a screen reader says for the chosen point. */
  spoken: string;
  format: keyof typeof formats;
  ticks: number[];
  /** How many points stand side by side, and which one is chosen. */
  count: number;
  index: number;
  onChoose: (index: number) => void;
  /** Under the start, the middle and the end. */
  dates: [ReactNode, ReactNode, ReactNode];
  /** SVG paths in a box of 100 by 100. */
  lines: ReactNode;
  /** Elements placed in percent. */
  marks: ReactNode;
  /** Names beside the ends of the lines, placed in percent from the top. */
  ends?: ReactNode;
}) {
  const move = (e: React.PointerEvent<HTMLDivElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    const part = ((e.clientX - box.left) / box.width) * 100;
    const at = Math.round(((part - 1) / 98) * (count - 1 || 1));
    onChoose(Math.max(0, Math.min(count - 1, at)));
  };
  return (
    <div
      className={`mt-3 grid gap-x-2 ${ends ? "grid-cols-[auto_minmax(0,1fr)_auto]" : "grid-cols-[auto_minmax(0,1fr)]"}`}
    >
      <div
        aria-hidden="true"
        className="data relative h-56 w-14 text-right text-note text-quiet"
      >
        {ticks.map((t) => (
          <span
            key={t}
            className="absolute right-0 -translate-y-1/2"
            style={{ top: `${down(t, ticks)}%` }}
          >
            {format === "percent"
              ? `${Math.round(t * 100)}%`
              : Number(t.toFixed(2))}
          </span>
        ))}
      </div>
      <div
        className="group relative h-56 cursor-crosshair touch-pan-y has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-accent"
        onPointerMove={move}
        onPointerDown={move}
      >
        <svg
          aria-hidden="true"
          viewBox="0 0 100 100"
          preserveAspectRatio="none"
          className="absolute inset-0 h-full w-full overflow-visible"
          fill="none"
        >
          {ticks.map((t) => (
            <path
              key={t}
              d={`M0 ${down(t, ticks)}H100`}
              vectorEffect="non-scaling-stroke"
              stroke={
                Math.abs(t) < 1e-9
                  ? "var(--color-control)"
                  : "var(--color-line)"
              }
            />
          ))}
          <path
            d={`M${across(index, count)} 0V100`}
            vectorEffect="non-scaling-stroke"
            stroke="var(--color-accent)"
            className="opacity-60 transition-opacity duration-150 group-hover:opacity-100 group-has-focus-visible:opacity-100"
          />
          {lines}
        </svg>
        {marks}
        {/* A native slider gives the arrow keys and a spoken value. The pointer is handled above, where the marks are. */}
        <input
          type="range"
          min={0}
          max={count - 1}
          value={index}
          onChange={(e) => onChoose(Number(e.target.value))}
          aria-label={label}
          aria-valuetext={spoken}
          className="pointer-events-none absolute inset-0 h-full w-full opacity-0"
        />
      </div>
      {ends}
      <span />
      <div
        aria-hidden="true"
        className="mt-1 flex justify-between gap-4 text-note text-quiet"
      >
        <span className="data">{first}</span>
        <span>{middle}</span>
        <span className="data">{last}</span>
      </div>
    </div>
  );
}
