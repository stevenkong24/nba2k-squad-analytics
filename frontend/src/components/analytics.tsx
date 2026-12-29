import type { ReactNode } from "react";
import { Link, useOutletContext, useSearchParams } from "react-router";

import {
  buildName,
  playerName,
  useReport,
  type GameResult,
  type LineupEntry,
  type Metrics,
  type Names,
  type Place,
  type Point,
  type WinRecord,
} from "../api/analytics";
import type { Squad } from "../api/client";
import { grouped, mainMetrics, metric } from "../metrics";
import { readOnly } from "../published/mode";
import { useUrlState } from "../urlState";
import type { CourtMember } from "./Court";
import { Filters } from "./Filters";
import { MetricValue, show } from "./MetricValue";
import { Section } from "./Section";
import type { Column } from "./Table";
import { TrendChart } from "./TrendChart";
import { gamesLabel, wins } from "./Record";

export const linkLook =
  "inline-flex min-h-11 items-center text-accent underline decoration-accent/40 underline-offset-4 hover:decoration-accent";

export function SquadLink({
  to,
  children,
}: {
  to: string;
  children: ReactNode;
}) {
  const squad = useOutletContext<Squad>();
  if (readOnly && to === "import") return null;
  return (
    <Link to={`/squads/${squad.id}/${to}`} className={linkLook}>
      {children}
    </Link>
  );
}

export const PlayerLink = ({ names, id }: { names: Names; id: string }) => (
  <SquadLink to={`players/${id}`}>{playerName(names, id)}</SquadLink>
);

export function BuildLink({ names, id }: { names: Names; id: string }) {
  const build = names.builds[id];
  return (
    <span className="inline-block whitespace-nowrap">
      <SquadLink to={`builds/${id}`}>{buildName(names, id)}</SquadLink>
      {build && (
        <span className="block text-note font-normal text-quiet">
          {playerName(names, build.player_id)}, {build.position} build
        </span>
      )}
    </span>
  );
}

/** One member of a lineup. A group leaves out what its lineups do not share. */
export const placeLabel = (names: Names, p: Place) =>
  [
    p.position,
    p.player_id && playerName(names, p.player_id),
    p.build_id &&
      (p.player_id
        ? `(${buildName(names, p.build_id)})`
        : `${buildName(names, p.build_id)} (${playerName(names, names.builds[p.build_id]?.player_id ?? "")})`),
  ]
    .filter(Boolean)
    .join(" ");

/** The columns that show a record. Won–lost also says how many games there are. */
export function recordColumns<T>(record: (row: T) => WinRecord): Column<T>[] {
  return [
    {
      key: "record",
      label: "Won–lost",
      numeric: true,
      cell: (row) => wins(record(row)),
    },
    {
      key: "win_rate",
      label: "Win rate",
      numeric: true,
      cell: (row) => {
        const { value } = record(row).win_rate;
        return value === null ? (
          <span className="text-quiet">No games yet</span>
        ) : (
          show(value, "percent")
        );
      },
    },
  ];
}

/** The name of a metric, which opens its trend on the same tab. */
function MetricLink({ name }: { name: string }) {
  const [params] = useSearchParams();
  const to = new URLSearchParams(params);
  to.set("metric", name);
  return (
    <Link
      to={{ search: `?${to}`, hash: "#trend" }}
      onClick={() =>
        document.getElementById("trend")?.scrollIntoView({ block: "start" })
      }
      className="inline-flex min-h-7 items-center text-note text-quiet underline decoration-control underline-offset-4 hover:text-ink"
    >
      {metric(name).label}
    </Link>
  );
}

type MetricsProps = {
  values: Metrics;
  /** How many games the subject has. */
  games: number;
  keys: string[];
  notes?: Record<string, ReactNode>;
};

function MetricOf({
  name,
  values,
  games,
  large = false,
}: Pick<MetricsProps, "values" | "games"> & { name: string; large?: boolean }) {
  const value = values[name];
  return value ? (
    <MetricValue
      large={large}
      metric={value}
      format={metric(name).format}
      games={games}
    />
  ) : (
    <span className="text-quiet">Not available</span>
  );
}

/** Every metric of a team or lineup. */
export function MetricList({ values, games, keys, notes = {} }: MetricsProps) {
  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-3 xl:grid-cols-5">
      {keys.map((key) => (
        <div
          key={key}
          className="border-t border-line pt-1 transition-colors hover:border-accent"
        >
          <dt>
            <MetricLink name={key} />
          </dt>
          <dd>
            <MetricOf name={key} values={values} games={games} />
            {notes[key] && (
              <span className="block text-note text-quiet">{notes[key]}</span>
            )}
          </dd>
        </div>
      ))}
    </dl>
  );
}

/** Every metric of a player or build: the main ones large, the rest in groups. */
export function MetricGroups({
  values,
  games,
  keys,
  notes = {},
}: MetricsProps) {
  return (
    <>
      <dl className="grid grid-cols-2 gap-px border-y border-line bg-line sm:grid-cols-5">
        {mainMetrics.map((key) => (
          <div
            key={key}
            className="min-w-0 bg-panel px-3 pt-2 pb-3 max-sm:first:col-span-2 xl:px-5"
          >
            <dt>
              <MetricLink name={key} />
            </dt>
            <dd>
              <MetricOf large name={key} values={values} games={games} />
            </dd>
          </div>
        ))}
      </dl>
      <div className="mt-7 gap-x-10 sm:columns-2 xl:columns-3">
        {grouped(keys).map((group) => (
          <section key={group.title} className="mb-6 break-inside-avoid">
            <h3 className="mb-1 font-semibold">{group.title}</h3>
            <dl>
              {group.keys.map((key) => (
                <div
                  key={key}
                  className="flex flex-wrap items-baseline justify-between gap-x-4 border-t border-line py-1 transition-colors hover:border-accent"
                >
                  <dt>
                    <MetricLink name={key} />
                  </dt>
                  <dd className="text-right">
                    <MetricOf name={key} values={values} games={games} />
                  </dd>
                  {notes[key] && (
                    <dd className="basis-full text-note text-quiet">
                      {notes[key]}
                    </dd>
                  )}
                </div>
              ))}
            </dl>
          </section>
        ))}
      </div>
    </>
  );
}

const metricOptions = (keys: string[]) =>
  keys.map((key) => ({ value: key, label: metric(key).label }));

/** A dropdown for the metric in the address. The first one is the default. */
export const metricFilter = (label: string, keys: string[]) => ({
  name: "metric",
  label,
  any: metric(keys[0] ?? "").label,
  options: metricOptions(keys.slice(1)),
});

export function useMetric(keys: string[]) {
  const [params] = useUrlState();
  const chosen = params.get("metric") ?? "";
  return keys.includes(chosen) ? chosen : (keys[0] ?? "");
}

/** A trend with its controls. Metric and bucket are in the address. */
export function Trend({
  subject,
  id = "",
  keys,
  query = {},
  note,
  choose = true,
}: {
  subject: string;
  id?: string;
  keys: string[];
  note?: ReactNode;
  /** Off when another control on the page already chooses the metric. */
  choose?: boolean;
  query?: Record<string, string>;
}) {
  const [params] = useUrlState();
  const name = useMetric(keys);
  const weekly = params.get("bucket") === "week";
  const trend = useReport<{ points: Point[] }>("trends", {
    subject,
    id,
    metric: name,
    bucket: weekly ? "week" : "game",
    tz: weekly ? Intl.DateTimeFormat().resolvedOptions().timeZone : "",
    ...query,
  });
  return (
    <div id="trend" className="scroll-mt-4">
      <Filters
        filters={[
          ...(choose ? [metricFilter("Trend of", keys)] : []),
          {
            name: "bucket",
            label: "One point for each",
            any: "Game",
            options: [{ value: "week", label: "Week" }],
          },
        ]}
      />
      <div className="mt-4">
        <Section
          title={`Trend: ${metric(name).label}`}
          note={note}
          query={trend}
        >
          {({ data }) => (
            <TrendChart
              key={`${name}${weekly}`}
              name={name}
              points={data.points}
            />
          )}
        </Section>
      </div>
    </div>
  );
}

/** How far two groups of games differ in one metric. The API leaves it out when either group is too small. */
export const Difference = ({
  value,
  name,
}: {
  value: number | undefined;
  name: string;
}) =>
  value === undefined ? (
    <span className="text-quiet">Too few games to compare</span>
  ) : (
    show(value, metric(name).format === "percent" ? "points" : "signed")
  );

/** When a game was played, or when it was added if its screenshot's name had no time. */
export const played = (playedAt: string | null, addedAt: string) => {
  const short = (at: string) =>
    new Date(at).toLocaleString(undefined, {
      dateStyle: "short",
      timeStyle: "short",
    });
  return playedAt ? short(playedAt) : `Added ${short(addedAt)}`;
};

/** Games newest first, each linked to its page. */
export function GameLinks({ games }: { games: GameResult[] }) {
  return (
    <ul>
      {games.map((g) => (
        <li
          key={g.game_id}
          className="flex flex-wrap items-center gap-x-4 border-t border-line hover:bg-panel"
        >
          <SquadLink to={`games/${g.game_id}`}>
            {played(g.played_at, g.added_at)}
          </SquadLink>
          <span>
            <strong className={g.won ? "text-win" : "text-loss"}>
              {g.won ? "Win" : "Loss"}
            </strong>{" "}
            <span className="data">
              {g.scored}–{g.conceded}
            </span>
          </span>
          {g.ended_early && (
            <span className="text-note text-quiet">ended early</span>
          )}
        </li>
      ))}
    </ul>
  );
}

/** What else the games behind a number have in common. */
export function Notes({ guests, early }: { guests: number; early: number }) {
  if (guests === 0 && early === 0) return null;
  return (
    <p className="max-w-prose text-note text-quiet">
      {guests > 0 &&
        `${gamesLabel(guests)} had a fifth player who isn't registered; their statistics are in the team's totals. `}
      {early > 0 && `${gamesLabel(early)} ended early.`}
    </p>
  );
}

export const courtMembers = (
  lineup: Pick<LineupEntry, "members">,
  names: Names,
  note?: (playerId: string) => string | undefined,
): CourtMember[] =>
  lineup.members.map((m) => ({
    key: m.player_id,
    position: m.position,
    name: playerName(names, m.player_id),
    detail: buildName(names, m.build_id),
    note: note?.(m.player_id),
  }));
