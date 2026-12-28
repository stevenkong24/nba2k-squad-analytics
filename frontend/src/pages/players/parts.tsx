import type { ReactNode } from "react";

import {
  buildName,
  playerName,
  useReport,
  type Coverage,
  type Entry,
  type Names,
  type Person,
  type Ranked,
} from "../../api/analytics";
import {
  BuildLink,
  metricFilter,
  PlayerLink,
  recordColumns,
  SquadLink,
  useMetric,
} from "../../components/analytics";
import { Filters } from "../../components/Filters";
import { MetricValue } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";
import { orderNote, gamesLabel } from "../../components/Record";
import { metric, playerMetrics } from "../../metrics";

/** The name a page is about, as large as it fits, with its facts and record beside it. */
export function Masthead({
  name,
  facts,
  children,
}: {
  name: string;
  facts?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-x-10 gap-y-5 pt-2">
      <div className="min-w-0">
        <h1
          className={`figure wrap-anywhere ${name.length > 10 ? "text-[length:calc(var(--text-display)*0.55)] leading-none" : "text-display"}`}
        >
          {name}
        </h1>
        {facts && <div className="mt-2 text-quiet">{facts}</div>}
      </div>
      {children && (
        <div className="flex flex-wrap items-center gap-x-6 gap-y-3 border-line empty:hidden sm:border-l sm:pl-5">
          {children}
        </div>
      )}
    </div>
  );
}

/** A place in a ranking. */
export const Rank = ({ children }: { children: ReactNode }) => (
  <span className="figure text-section text-prize">{children}</span>
);

/** Whom matchup numbers rest on. Shown beside every one of them. */
export const matchupLabel = (c: Coverage) =>
  `${c.confirmed} confirmed, ${c.assumed} assumed. Points scored minus points by the player guarded; help defence isn't visible, so it doesn't judge one defender.`;

export function Positions({ positions }: { positions: Person["positions"] }) {
  return (
    <section>
      <h2 className="text-section">Positions played</h2>
      <p className="mb-3 max-w-prose text-note text-quiet">
        Where the player stood in the game. The build's own position can differ.
      </p>
      <Table
        label="Positions played"
        rows={positions}
        rowKey={(p) => p.position}
        columns={[
          { key: "position", label: "Position", cell: (p) => p.position },
          {
            key: "out",
            label: "Out of position",
            numeric: true,
            cell: (p) =>
              p.out_of_position_games === 0 ? (
                <span className="text-quiet">Never</span>
              ) : (
                `${p.out_of_position_games} of ${gamesLabel(p.record.games)}`
              ),
          },
          ...recordColumns<Person["positions"][number]>((p) => p.record),
          ...["points", "rebounds", "assists"].map((key) => ({
            key,
            label: metric(key).label,
            numeric: true,
            cell: (p: Person["positions"][number]) =>
              p.metrics[key] && (
                <MetricValue
                  games={p.record.games}
                  metric={p.metrics[key]}
                  format={metric(key).format}
                />
              ),
          })),
        ]}
      />
    </section>
  );
}

const rankable = ["win_rate", ...playerMetrics];

/** What the columns of a record sort by. */
const recordValues: Record<string, (e: Entry) => number | null> = {
  record: (e) => e.record.wins,
  win_rate: (e) => e.record.win_rate.value,
};

/** Players or builds in order of the metric in the address. Those with too few games follow in their own table. */
export function Ranking({
  kind,
  keep = () => true,
}: {
  kind: "players" | "builds";
  keep?: (id: string, names: Names) => boolean;
}) {
  const name = useMetric(rankable);
  const query = useReport<Ranked>(kind, { metric: name, limit: "100" });
  const what = kind === "players" ? "Player" : "Build";
  const columns = (names: Names): Column<Entry>[] => [
    {
      key: "name",
      label: what,
      sort: "ascending",
      value: (e) =>
        kind === "players" ? playerName(names, e.id) : buildName(names, e.id),
      cell: (e: Entry) =>
        kind === "players" ? (
          <PlayerLink names={names} id={e.id} />
        ) : (
          <BuildLink names={names} id={e.id} />
        ),
    },
    ...recordColumns<Entry>((e) => e.record).map((c) => ({
      ...c,
      ...(recordValues[c.key] && {
        sort: "descending" as const,
        value: recordValues[c.key],
      }),
    })),
    ...[
      ...new Set([
        ...(name === "win_rate" ? [] : [name]),
        "game_score",
        "points",
        "rebounds",
        "assists",
        "ts_pct",
      ]),
    ].map((key) => ({
      key,
      label: metric(key).label,
      numeric: true,
      sort:
        metric(key).better === "lower"
          ? ("ascending" as const)
          : ("descending" as const),
      value: (e: Entry) => e.metrics[key]?.value,
      cell: (e: Entry) =>
        e.metrics[key] && (
          <MetricValue
            games={e.record.games}
            metric={e.metrics[key]}
            format={metric(key).format}
          />
        ),
    })),
  ];
  return (
    <Section
      title="Performance"
      note={name === "win_rate" ? orderNote : undefined}
      query={query}
    >
      {({ data, names }) => {
        const items = data.items.filter((e) => keep(e.id, names));
        const ranked = items.filter((e) => e.rank !== null);
        const rest = items.filter((e) => e.rank === null && e.record.games > 0);
        return (
          <>
            <Filters
              filters={[
                { ...metricFilter("Order by", rankable), clears: "sort" },
              ]}
            />
            {ranked.length > 0 && (
              <Table<Entry>
                label={`Ranked ${kind}`}
                rows={ranked}
                rowKey={(e) => e.id}
                columns={[
                  ...columns(names).slice(0, 1),
                  {
                    key: "rank",
                    label: "Rank",
                    numeric: true,
                    sort: "ascending",
                    value: (e) => e.rank,
                    cell: (e) => <Rank>{e.rank}</Rank>,
                  },
                  ...columns(names).slice(1),
                ]}
              />
            )}
            {rest.length > 0 && (
              <>
                <h3 className="mt-4 font-semibold">
                  Too few games with this metric, so not ranked
                </h3>
                <Table<Entry>
                  label={`Unranked ${kind}`}
                  rows={rest}
                  rowKey={(e) => e.id}
                  columns={columns(names)}
                />
              </>
            )}
            {items.length >= 2 && (
              <SquadLink to={`compare?type=${kind.slice(0, -1)}`}>
                Compare {kind}
              </SquadLink>
            )}
            {ranked.length + rest.length === 0 && (
              <p className="py-3 text-quiet">
                No games yet, so there is nothing to rank.
              </p>
            )}
          </>
        );
      }}
    </Section>
  );
}
