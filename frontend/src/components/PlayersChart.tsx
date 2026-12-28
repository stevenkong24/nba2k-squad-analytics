import { useState } from "react";

import type { Point } from "../api/analytics";
import { metric as definition } from "../metrics";
import { MetricValue, show } from "./MetricValue";
import { across, down, markLook, Plot } from "./Plot";
import { gamesLabel } from "./Record";
import { Table } from "./Table";
import { drawn, scale } from "./TrendChart";

export type Series = { id: string; name: string; points: Point[] };

const colours = [1, 2, 3, 4].map((n) => `var(--color-series-${n})`);
const dashes = ["none", "8 4", "2 3", "12 3 2 3"];

/** A fifth player takes the first colour again, but with another dash pattern. */
const look = (i: number) => ({
  stroke: colours[i % 4],
  strokeDasharray: dashes[(i + Math.floor(i / 4)) % 4],
});

/** Moves places apart until each has its room, in their order and within 0 to 100. */
export function spread(places: number[], room: number) {
  const out = [...places];
  const order = places
    .map((_, i) => i)
    .sort((a, b) => (places[a] ?? 0) - (places[b] ?? 0));
  let free = -Infinity;
  for (const i of order) {
    out[i] = Math.max(out[i] ?? 0, free);
    free = out[i] + room;
  }
  free = 100;
  for (const i of order.toReversed()) {
    out[i] = Math.min(out[i] ?? 0, free);
    free = out[i] - room;
  }
  return out;
}

/** One statistic of several players over time, matched by game. A game without a value interrupts a line. */
export function PlayersChart({
  name,
  series,
}: {
  name: string;
  series: Series[];
}) {
  const [at, setAt] = useState<number>();
  const { label, format } = definition(name);
  const key = (p: Point) => p.game_id ?? p.start;
  const moments = [
    ...new Map(
      series.flatMap((s) => s.points).map((p) => [key(p), p]),
    ).values(),
  ].sort((a, b) => Date.parse(a.start) - Date.parse(b.start));
  const weekly = moments[0]?.game_id === null;
  const rows = moments.map((moment) => ({
    moment,
    points: series.map((s) => s.points.find((p) => key(p) === key(moment))),
  }));
  const value = (p: Point | undefined) =>
    p && p.metric.value !== null ? (p.rolling ?? p.metric).value : null;
  const lines = series.map((_, i) => rows.map((r) => value(r.points[i])));
  const known = lines.flat().filter((v) => v !== null);
  if (known.length === 0)
    return (
      <p className="border-t border-line py-6 text-quiet">
        {moments.length === 0
          ? "No games yet, so there is nothing to draw."
          : `${label} was not recorded in these games.`}
      </p>
    );

  const ticks = scale(known);
  const x = (i: number) => across(i, moments.length);
  const y = (v: number) => down(v, ticks);
  const last = moments.length - 1;
  const index = Math.min(at ?? last, last);
  const current = rows[index];
  const date = (p: Point | undefined) =>
    p && new Date(p.start).toLocaleDateString();
  const when = current
    ? `${weekly ? "Week" : "Game"} of ${date(current.moment)}`
    : "";
  const title = `${label} of each player over time`;
  const ending = series.flatMap((s, i) => {
    const end = lines[i]?.findLast((v) => v !== null);
    return end === undefined || end === null ? [] : { ...s, i, place: y(end) };
  });
  const places = spread(
    ending.map((e) => e.place),
    9,
  );
  const cell = (p: Point | undefined) =>
    p ? (
      <MetricValue metric={p.metric} format={format} games={null} />
    ) : (
      <span className="text-quiet">Did not play</span>
    );

  return (
    <figure>
      <figcaption className="text-note text-quiet">
        {label}
        {weekly ? " in each week" : ": each line covers up to ten games"}.
      </figcaption>
      <Plot
        label={title}
        spoken={`${when}: ${series
          .map((s, i) => {
            const v = current?.points[i]?.metric.value ?? null;
            return `${s.name} ${v === null ? "no value" : show(v, format)}`;
          })
          .join(", ")}`}
        format={format}
        ticks={ticks}
        count={moments.length}
        index={index}
        onChoose={setAt}
        dates={[
          date(moments[0]),
          weekly ? "Weeks" : "Games, oldest first",
          last > 0 && date(moments[last]),
        ]}
        lines={lines.map((values, i) => (
          <path
            key={series[i]?.id}
            data-testid="line"
            d={drawn(values, x, y)}
            vectorEffect="non-scaling-stroke"
            strokeWidth="2"
            strokeLinejoin="round"
            {...look(i)}
          />
        ))}
        marks={lines.map((values, i) =>
          values.map(
            (v, n) =>
              v !== null &&
              (values.length <= 40 || n === index) && (
                <span
                  key={`${series[i]?.id}:${n}`}
                  aria-hidden="true"
                  className={markLook(n === index)}
                  style={{
                    left: `${x(n)}%`,
                    top: `${y(v)}%`,
                    borderColor: look(i).stroke,
                  }}
                />
              ),
          ),
        )}
        ends={
          <div aria-hidden="true" className="relative text-note">
            {ending.map((e, n) => (
              <span key={e.id}>
                {/* Gives the column the width of the longest name. */}
                <span className="invisible block h-0 max-w-24 truncate">
                  {e.name}
                </span>
                <span
                  className="absolute left-0 max-w-24 -translate-y-1/2 truncate font-semibold"
                  style={{ top: `${places[n]}%`, color: look(e.i).stroke }}
                >
                  {e.name}
                </span>
              </span>
            ))}
          </div>
        }
      />
      {current && (
        <div className="mt-3">
          <p className="font-semibold">{when}</p>
          <dl className="mt-2 grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-4">
            {series.map((s, i) => {
              const p = current.points[i];
              return (
                <div key={s.id} className="border-t border-line pt-1">
                  <dt className="flex items-center gap-2 text-note text-quiet">
                    <svg
                      aria-hidden="true"
                      viewBox="0 0 24 2"
                      className="h-0.5 w-6 shrink-0"
                    >
                      <path d="M0 1H24" strokeWidth="2" {...look(i)} />
                    </svg>
                    {s.name}
                  </dt>
                  <dd>
                    {cell(p)}
                    {p?.rolling && p.rolling.value !== null && (
                      <span className="block text-note text-quiet">
                        {show(p.rolling.value, format)} over{" "}
                        {gamesLabel(p.rolling.sample_size)}
                      </span>
                    )}
                    {p && !p.rolling && p.metric.value !== null && (
                      <span className="block text-note text-quiet">
                        in {gamesLabel(p.metric.sample_size)}
                      </span>
                    )}
                  </dd>
                </div>
              );
            })}
          </dl>
        </div>
      )}
      <details className="mt-2">
        <summary className="inline-flex min-h-11 cursor-pointer items-center text-accent underline decoration-accent/40 underline-offset-4 hover:decoration-accent">
          Show as a table
        </summary>
        <Table
          label={title}
          rows={rows.toReversed()}
          rowKey={(r) => key(r.moment)}
          columns={[
            {
              key: "when",
              label: weekly ? "Week of" : "Game",
              cell: (r) => date(r.moment),
            },
            ...series.map((s, i) => ({
              key: s.id,
              label: s.name,
              numeric: true,
              cell: (r: (typeof rows)[number]) => cell(r.points[i]),
            })),
          ]}
        />
      </details>
    </figure>
  );
}
