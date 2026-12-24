import { useState } from "react";

import type { Point } from "../api/analytics";
import type { Metric } from "../api/client";
import { metric as definition } from "../metrics";
import { MetricValue, show } from "./MetricValue";
import { gamesLabel } from "./Record";
import { Table } from "./Table";

/** Round steps that cover the values and always include zero, so no axis is ever cut off. */
export function scale(values: number[]) {
  const low = Math.min(0, ...values);
  const high = Math.max(0, ...values);
  const rough = (high - low || 1) / 4;
  const power = 10 ** Math.floor(Math.log10(rough));
  const step =
    ([1, 2, 5].find((s) => s * power >= rough - 1e-12) ?? 10) * power;
  const from = Math.floor(low / step + 1e-9) * step;
  const count = Math.max(1, Math.ceil((high - from) / step - 1e-9));
  return Array.from({ length: count + 1 }, (_, i) => from + i * step);
}

/** A pen that lifts at every gap. */
export function drawn(
  values: (number | null)[],
  x: (i: number) => number,
  y: (v: number) => number,
) {
  let pen = "M";
  let path = "";
  values.forEach((v, i) => {
    if (v === null) pen = "M";
    else {
      path += `${pen}${x(i).toFixed(2)} ${y(v).toFixed(2)}`;
      pen = "L";
    }
  });
  return path;
}

/** One metric over time. A missing value interrupts the line. */
export function TrendChart({
  name,
  points,
}: {
  name: string;
  points: Point[];
}) {
  const [at, setAt] = useState<number>();
  const { label, format } = definition(name);
  const weekly = points[0]?.game_id === null;
  const line = points.map((p) => p.rolling ?? p.metric);
  const known = [...line, ...points.map((p) => p.metric)].flatMap((m) =>
    m.value === null ? [] : [m.value],
  );
  if (known.length === 0)
    return (
      <p className="border-t border-line py-6 text-quiet">
        {points.length === 0
          ? "No games yet, so there is nothing to draw."
          : `${label} was not recorded in these games.`}
      </p>
    );

  const ticks = scale(known);
  const bottom = ticks[0] ?? 0;
  const top = ticks.at(-1) ?? 1;
  const x = (i: number) =>
    points.length === 1 ? 50 : 1 + (i / (points.length - 1)) * 98;
  const y = (v: number) => (1 - (v - bottom) / (top - bottom)) * 100;

  // A lone value between two gaps is visible through its marker.
  const path = drawn(
    line.map((m) => m.value),
    x,
    y,
  );

  const last = points.length - 1;
  const index = Math.min(at ?? last, last);
  const current = points[index];
  const date = (p: Point) => new Date(p.start).toLocaleDateString();
  const when = (p: Point) =>
    weekly ? `Week of ${date(p)}` : `Game of ${date(p)}`;
  const say = (m: Metric) =>
    m.value === null
      ? "no value"
      : `${show(m.value, format)}, ${gamesLabel(m.sample_size)}`;
  const move = (e: React.PointerEvent<HTMLDivElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    const part = ((e.clientX - box.left) / box.width) * 100;
    setAt(
      Math.max(0, Math.min(last, Math.round(((part - 1) / 98) * (last || 1)))),
    );
  };

  return (
    <figure>
      <figcaption className="text-note text-quiet">
        {label}
        {weekly
          ? " in each week"
          : ": the line covers up to ten games, small dots are single games"}
        .
      </figcaption>
      <div className="mt-3 grid grid-cols-[auto_minmax(0,1fr)] gap-x-2">
        <div
          aria-hidden="true"
          className="relative h-56 w-14 text-right text-note text-quiet tabular-nums"
        >
          {ticks.map((t) => (
            <span
              key={t}
              className="absolute right-0 -translate-y-1/2"
              style={{ top: `${y(t)}%` }}
            >
              {format === "percent"
                ? `${Math.round(t * 100)}%`
                : Number(t.toFixed(2))}
            </span>
          ))}
        </div>
        <div
          className="relative h-56 touch-pan-y has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-accent"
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
                d={`M0 ${y(t)}H100`}
                vectorEffect="non-scaling-stroke"
                stroke={
                  Math.abs(t) < 1e-9
                    ? "var(--color-control)"
                    : "var(--color-line)"
                }
              />
            ))}
            <path
              d={`M${x(index)} 0V100`}
              vectorEffect="non-scaling-stroke"
              stroke="var(--color-control)"
            />
            <path
              data-testid="line"
              d={path}
              vectorEffect="non-scaling-stroke"
              stroke="var(--color-series-1)"
              strokeWidth="2"
              strokeLinejoin="round"
            />
          </svg>
          {!weekly &&
            points.map(
              (p, i) =>
                p.metric.value !== null && (
                  <span
                    key={i}
                    aria-hidden="true"
                    className="absolute size-1.5 -translate-1/2 rounded-full bg-quiet"
                    style={{ left: `${x(i)}%`, top: `${y(p.metric.value)}%` }}
                  />
                ),
            )}
          {line.map(
            (m, i) =>
              m.value !== null &&
              (line.length <= 40 || i === index) && (
                <span
                  key={i}
                  aria-hidden="true"
                  className="absolute size-2 -translate-1/2 rounded-full bg-series-1"
                  style={{ left: `${x(i)}%`, top: `${y(m.value)}%` }}
                />
              ),
          )}
          {/* A native slider gives the arrow keys and a spoken value. The pointer is handled above, where the marks are. */}
          <input
            type="range"
            min={0}
            max={last}
            value={index}
            onChange={(e) => setAt(Number(e.target.value))}
            aria-label={`${label} over time`}
            aria-valuetext={
              current &&
              `${when(current)}: ${say(current.rolling ?? current.metric)}`
            }
            className="pointer-events-none absolute inset-0 h-full w-full opacity-0"
          />
        </div>
        <span />
        <div
          aria-hidden="true"
          className="mt-1 flex justify-between gap-4 text-note text-quiet"
        >
          <span>{points[0] && date(points[0])}</span>
          <span>{weekly ? "Weeks" : "Games, oldest first"}</span>
          <span>{points[last] && last > 0 && date(points[last])}</span>
        </div>
      </div>
      {current && (
        <div className="mt-3 flex min-h-18 flex-wrap gap-x-8 gap-y-2">
          <p className="min-w-36 font-semibold">{when(current)}</p>
          <div>
            <span className="text-note text-quiet">
              {weekly
                ? `This week, ${gamesLabel(current.metric.sample_size)}`
                : "This game"}
            </span>
            <br />
            <MetricValue metric={current.metric} format={format} games={null} />
          </div>
          {current.rolling && (
            <div>
              <span className="text-note text-quiet">Up to ten games</span>
              <br />
              <MetricValue
                metric={current.rolling}
                format={format}
                games={null}
              />
            </div>
          )}
        </div>
      )}
      <details className="mt-2">
        <summary className="inline-flex min-h-11 cursor-pointer items-center text-accent underline underline-offset-4">
          Show as a table
        </summary>
        <Table
          label={`${label} over time`}
          rows={points.toReversed()}
          rowKey={(p) => p.game_id ?? p.start}
          columns={[
            {
              key: "when",
              label: weekly ? "Week of" : "Game",
              cell: (p) => date(p),
            },
            {
              key: "value",
              label: weekly ? "This week" : "This game",
              numeric: true,
              cell: (p) => (
                <MetricValue metric={p.metric} format={format} games={null} />
              ),
            },
            ...(weekly
              ? [
                  {
                    key: "games",
                    label: "Games",
                    numeric: true,
                    cell: (p: Point) => p.metric.sample_size,
                  },
                ]
              : [
                  {
                    key: "rolling",
                    label: "Up to ten games",
                    numeric: true,
                    cell: (p: Point) =>
                      p.rolling && (
                        <MetricValue
                          metric={p.rolling}
                          format={format}
                          games={null}
                        />
                      ),
                  },
                ]),
          ]}
        />
      </details>
    </figure>
  );
}
