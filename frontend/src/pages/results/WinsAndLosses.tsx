import type { Outcomes } from "../../api/analytics";
import { Difference } from "../../components/analytics";
import { MetricValue } from "../../components/MetricValue";
import { gamesLabel } from "../../components/Record";
import { Table } from "../../components/Table";
import { scale } from "../../components/TrendChart";
import { metric, teamMetrics } from "../../metrics";

/** The statistics worth a look first. Each group shares a unit, and so a scale. */
const groups = [
  {
    title: "Shooting",
    keys: [
      "efg_pct",
      "three_pct",
      "ft_pct",
      "opponent_efg_pct",
      "opponent_three_pct",
    ],
  },
  {
    title: "Per game",
    keys: [
      "assists",
      "turnovers",
      "rebound_margin",
      "steals",
      "blocks",
      "fouls",
      "turnovers_forced",
    ],
  },
];

/** Largest difference first. The API gives none before 5 games on both sides, and then the order stays as it is. */
export const inOrder = (keys: string[], difference: Outcomes["difference"]) =>
  keys.toSorted(
    (a, b) => Math.abs(difference[b] ?? 0) - Math.abs(difference[a] ?? 0),
  );

const winMark = "size-2 rounded-full bg-win";
const lossMark = "size-4 rounded-full border-2 border-loss";

const count = (n: number, one: string, many: string) =>
  `${n} ${n === 1 ? one : many}`;

export function WinsAndLosses({ data }: { data: Outcomes }) {
  return (
    <>
      <ul className="flex flex-wrap gap-x-6 text-note text-quiet">
        <li className="flex items-center gap-2">
          <span aria-hidden="true" className={winMark} />
          {count(data.won.record.games, "win", "wins")}, number on the left
        </li>
        <li className="flex items-center gap-2">
          <span aria-hidden="true" className={lossMark} />
          {count(data.lost.record.games, "loss", "losses")}, number on the right
        </li>
      </ul>
      <div className="mt-4 grid grid-cols-1 gap-x-12 gap-y-6 2xl:grid-cols-2">
        {groups.map((g) => (
          <Dots key={g.title} title={g.title} keys={g.keys} data={data} />
        ))}
      </div>
      <details className="mt-2">
        <summary className="inline-flex min-h-11 cursor-pointer items-center text-accent underline underline-offset-4">
          Show all statistics as a table
        </summary>
        <AllStatistics data={data} />
      </details>
    </>
  );
}

const row =
  "grid grid-cols-[4.5rem_minmax(0,1fr)_4.5rem] items-center gap-x-3 sm:grid-cols-[11rem_4.5rem_minmax(0,1fr)_4.5rem]";

/** One line per statistic with a dot for the wins and a ring for the losses. */
function Dots({
  title,
  keys,
  data,
}: {
  title: string;
  keys: string[];
  data: Outcomes;
}) {
  const at = (side: "won" | "lost", key: string) =>
    data[side].metrics[key]?.value ?? null;
  const ticks = scale(
    keys.flatMap((k) => [at("won", k) ?? 0, at("lost", k) ?? 0]),
  );
  const from = ticks[0] ?? 0;
  const to = ticks.at(-1) ?? 1;
  const x = (v: number) => `${((v - from) / (to - from)) * 100}%`;
  const number = (side: "won" | "lost", key: string) => {
    const value = data[side].metrics[key];
    return value ? (
      <MetricValue
        games={data[side].record.games}
        metric={value}
        format={metric(key).format}
      />
    ) : (
      <span className="text-quiet">Not recorded</span>
    );
  };
  return (
    <div>
      <h3 className="font-semibold">{title}</h3>
      <ul aria-label={`${title} in wins and losses`}>
        {inOrder(keys, data.difference).map((key) => {
          const won = at("won", key);
          const lost = at("lost", key);
          return (
            <li key={key} className={`${row} border-t border-line py-1.5`}>
              <span className="col-span-full sm:col-span-1">
                {metric(key).label}
                {metric(key).better === "lower" && (
                  <span className="text-note text-quiet">
                    {" "}
                    (less is better)
                  </span>
                )}
              </span>
              <span className="text-right">
                <span className="sr-only">In wins </span>
                {number("won", key)}
              </span>
              <span aria-hidden="true" className="relative mx-2 h-8">
                {ticks.map((t) => (
                  <span
                    key={t}
                    className={`absolute inset-y-0 w-px ${Math.abs(t) < 1e-9 ? "bg-control" : "bg-line"}`}
                    style={{ left: x(t) }}
                  />
                ))}
                {won !== null && lost !== null && (
                  <span
                    className="absolute top-1/2 h-0.5 -translate-y-1/2 bg-control"
                    style={{
                      left: x(Math.min(won, lost)),
                      right: `calc(100% - ${x(Math.max(won, lost))})`,
                    }}
                  />
                )}
                {lost !== null && (
                  <span
                    className={`absolute top-1/2 -translate-1/2 ${lossMark}`}
                    style={{ left: x(lost) }}
                  />
                )}
                {won !== null && (
                  <span
                    data-testid={`won-${key}`}
                    className={`absolute top-1/2 -translate-1/2 ${winMark}`}
                    style={{ left: x(won) }}
                  />
                )}
              </span>
              <span>
                <span className="sr-only">In losses </span>
                {number("lost", key)}
              </span>
            </li>
          );
        })}
      </ul>
      <div
        aria-hidden="true"
        className={`${row} text-note text-quiet tabular-nums`}
      >
        <span className="relative col-start-2 mx-2 h-5 sm:col-start-3">
          {ticks.map((t) => (
            <span
              key={t}
              className="absolute -translate-x-1/2"
              style={{ left: x(t) }}
            >
              {metric(keys[0] ?? "").format === "percent"
                ? `${Math.round(t * 100)}%`
                : Number(t.toFixed(2))}
            </span>
          ))}
        </span>
      </div>
    </div>
  );
}

/** Points and margin follow from the result itself, so they explain nothing here. */
const compared = teamMetrics.filter(
  (key) => !["margin", "points_scored", "points_conceded"].includes(key),
);

function AllStatistics({ data }: { data: Outcomes }) {
  const side = (label: string, key: "won" | "lost") => ({
    key,
    label: `${label} (${gamesLabel(data[key].record.games)})`,
    numeric: true,
    cell: (name: string) => {
      const value = data[key].metrics[name];
      return (
        value && (
          <MetricValue
            games={data[key].record.games}
            metric={value}
            format={metric(name).format}
          />
        )
      );
    },
  });
  return (
    <Table
      label="All statistics in wins and losses"
      rows={compared}
      rowKey={(name) => name}
      columns={[
        { key: "metric", label: "Metric", cell: (name) => metric(name).label },
        side("In wins", "won"),
        side("In losses", "lost"),
        ...(Object.keys(data.difference).length > 0
          ? [
              {
                key: "difference",
                label: "Difference",
                numeric: true,
                cell: (name: string) => (
                  <Difference value={data.difference[name]} name={name} />
                ),
              },
            ]
          : []),
      ]}
    />
  );
}
