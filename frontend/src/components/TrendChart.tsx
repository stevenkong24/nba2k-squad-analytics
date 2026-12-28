import { useState } from "react";

import type { Point } from "../api/analytics";
import type { Metric } from "../api/client";
import { metric as definition } from "../metrics";
import { MetricValue, show } from "./MetricValue";
import { across, down, markLook, Plot } from "./Plot";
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
  const x = (i: number) => across(i, points.length);
  const y = (v: number) => down(v, ticks);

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
  return (
    <figure>
      <figcaption className="text-note text-quiet">
        {label}
        {weekly
          ? " in each week"
          : ": the line covers up to ten games, small dots are single games"}
        .
      </figcaption>
      <Plot
        label={`${label} over time`}
        spoken={
          current
            ? `${when(current)}: ${say(current.rolling ?? current.metric)}`
            : ""
        }
        format={format}
        ticks={ticks}
        count={points.length}
        index={index}
        onChoose={setAt}
        dates={[
          points[0] && date(points[0]),
          weekly ? "Weeks" : "Games, oldest first",
          points[last] && last > 0 && date(points[last]),
        ]}
        lines={
          <path
            data-testid="line"
            d={path}
            vectorEffect="non-scaling-stroke"
            stroke="var(--color-series-1)"
            strokeWidth="2"
            strokeLinejoin="round"
          />
        }
        marks={
          <>
            {!weekly &&
              points.map(
                (p, i) =>
                  p.metric.value !== null && (
                    <span
                      key={i}
                      aria-hidden="true"
                      className={`absolute -translate-1/2 rounded-full transition-[width,height] duration-150 ${i === index ? "size-2.5 bg-ink" : "size-1 bg-quiet"}`}
                      style={{
                        left: `${x(i)}%`,
                        top: `${y(p.metric.value)}%`,
                      }}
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
                    className={`${markLook(i === index)} border-series-1`}
                    style={{ left: `${x(i)}%`, top: `${y(m.value)}%` }}
                  />
                ),
            )}
          </>
        }
      />
      {current && (
        <div className="mt-3 flex min-h-18 flex-wrap gap-x-8 gap-y-2 border-t border-line pt-3">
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
        <summary className="inline-flex min-h-11 cursor-pointer items-center text-accent underline decoration-accent/40 underline-offset-4 hover:decoration-accent">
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
