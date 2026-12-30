import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { useOutletContext, useParams } from "react-router";

import {
  playerName,
  useReport,
  type Entry,
  type Person,
  type Together,
} from "../../api/analytics";
import { api, type Game, type List, type Squad } from "../../api/client";
import {
  BuildLink,
  Difference,
  metricFilter,
  MetricGroups,
  PlayerLink,
  recordColumns,
  SquadLink,
  Trend,
  played,
  useMetric,
} from "../../components/analytics";
import { DateRange, useDated } from "../../components/DateRange";
import { Filters } from "../../components/Filters";
import { LeftEarlyMark, leftEarlyLabels } from "../../components/LeftEarly";
import { MetricValue } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Failure, Loading, Notice } from "../../components/states";
import { Table } from "../../components/Table";
import { Tabs } from "../../components/Tabs";
import { RecordLine, gamesLabel, wins } from "../../components/Record";
import { metric, playerMetrics } from "../../metrics";
import { useUrlState } from "../../urlState";
import { Result } from "../games/parts";
import { Masthead, matchupLabel, Positions } from "./parts";

export function PlayerPage() {
  const { playerId = "" } = useParams();
  const report = useReport<Person>(`players/${playerId}`);
  const dated = useDated();
  const [params] = useUrlState();
  if (!report.data)
    return (
      <>
        <title>Player – NBA 2K Squad Analytics</title>
        {report.error ? (
          <Failure error={report.error} onRetry={() => void report.refetch()} />
        ) : (
          <Loading what="the player" />
        )}
      </>
    );
  const { data, names } = report.data;
  const name = playerName(names, playerId);
  const title = <title>{`${name} – NBA 2K Squad Analytics`}</title>;
  if (data.record.games === 0 && dated)
    return (
      <div className="grid grid-cols-1 gap-6 py-6">
        {title}
        <Masthead name={name} />
        <DateRange />
        <p className="text-quiet">No games in these dates.</p>
      </div>
    );
  if (data.record.games === 0)
    return (
      <>
        {title}
        <Notice title={name}>
          <p>
            No games yet. Statistics appear here after the first game with a row
            for this player.
          </p>
          <SquadLink to="import">Add a game from a screenshot</SquadLink>
        </Notice>
      </>
    );
  const inDates = (content: ReactNode) => (
    <>
      <DateRange />
      {content}
    </>
  );
  return (
    <div className="grid grid-cols-1 gap-6 py-6">
      {title}
      <Masthead name={name}>
        {/* The latest games ignore the dates, so a record for those dates would mislead there. */}
        {params.get("view") !== "games" && (
          <>
            <RecordLine record={data.record} />
            <Exits counts={data.left_early} />
          </>
        )}
      </Masthead>
      <Tabs
        label={name}
        keep={["from", "to", "metric"]}
        tabs={[
          {
            view: "averages",
            label: "Averages",
            content: inDates(
              <>
                <section>
                  <h2 className="mb-3 text-section">Career averages</h2>
                  <MetricGroups
                    values={data.metrics}
                    games={data.record.games}
                    keys={playerMetrics}
                    notes={{ matchup_plus_minus: matchupLabel(data.matchups) }}
                  />
                </section>
                <Trend subject="player" id={playerId} keys={playerMetrics} />
              </>,
            ),
          },
          {
            view: "builds",
            label: "Builds and positions",
            content: inDates(
              <>
                <section>
                  <h2 className="mb-3 text-section">Builds</h2>
                  <Table<Entry>
                    label="Builds"
                    rows={data.builds ?? []}
                    rowKey={(e) => e.id}
                    columns={[
                      {
                        key: "build",
                        label: "Build",
                        cell: (e) => <BuildLink names={names} id={e.id} />,
                      },
                      ...recordColumns<Entry>((e) => e.record),
                      {
                        key: "points",
                        label: "Points",
                        numeric: true,
                        cell: (e) =>
                          e.metrics.points && (
                            <MetricValue
                              metric={e.metrics.points}
                              format="number"
                              games={e.record.games}
                            />
                          ),
                      },
                    ]}
                  />
                </section>
                <Positions positions={data.positions} />
              </>,
            ),
          },
          {
            view: "teammates",
            label: "Teammates",
            content: inDates(
              <Teammates
                path={`players/${playerId}/teammates`}
                keys={playerMetrics}
              />,
            ),
          },
          // The dates don't limit this list, so they aren't offered beside it.
          {
            view: "games",
            label: "Latest games",
            content: <PlayedGames playerId={playerId} />,
          },
        ]}
      />
    </div>
  );
}

/** How often the player did not finish a game, or nothing when they always did. */
function Exits({ counts }: { counts: Person["left_early"] }) {
  const text = (["graded_out", "fouled_out"] as const)
    .filter((reason) => counts[reason] > 0)
    .map((reason) => `${leftEarlyLabels[reason]} ${counts[reason]}`)
    .join(" · ");
  return text && <p className="text-loss">{text}</p>;
}

/** How the subject did with and without each teammate, for the metric chosen in the address. */
export function Teammates({ path, keys }: { path: string; keys: string[] }) {
  const [params] = useUrlState();
  const byBuild = params.get("by") === "build";
  const name = useMetric(keys);
  const { label, format } = metric(name);
  const query = useReport<{ items: Together[] }>(path, {
    by: byBuild ? "build" : "player",
  });
  const difference = (t: Together, key: string) => (
    <Difference value={t.difference[key]} name={key} />
  );
  return (
    <Section
      title="With and without each teammate"
      note="These games went together; that doesn't show the teammate is the reason."
      query={query}
    >
      {({ data, names }) => (
        <>
          <Filters
            filters={[
              metricFilter("Metric", keys),
              {
                name: "by",
                label: "Compare",
                any: "Players",
                options: [{ value: "build", label: "Builds" }],
              },
            ]}
          />
          {data.items.length === 0 ? (
            <p className="py-3 text-quiet">No games with another teammate.</p>
          ) : (
            <Table
              label="Teammates"
              rows={data.items}
              rowKey={(t) => t.id}
              columns={[
                {
                  key: "name",
                  label: "Teammate",
                  cell: (t) =>
                    byBuild ? (
                      <BuildLink names={names} id={t.id} />
                    ) : (
                      <PlayerLink names={names} id={t.id} />
                    ),
                },
                {
                  key: "with",
                  label: "Won–lost with",
                  numeric: true,
                  cell: (t) => wins(t.with.record),
                },
                {
                  key: "without",
                  label: "Without",
                  numeric: true,
                  cell: (t) =>
                    t.without.record.games > 0 ? (
                      wins(t.without.record)
                    ) : (
                      <span className="text-quiet">Always together</span>
                    ),
                },
                {
                  key: "win_rate",
                  label: "Win rate difference",
                  numeric: true,
                  cell: (t) => difference(t, "win_rate"),
                },
                {
                  key: "metric_with",
                  label: `${label} with`,
                  numeric: true,
                  cell: (t) =>
                    t.with.metrics[name] && (
                      <MetricValue
                        games={t.with.record.games}
                        metric={t.with.metrics[name]}
                        format={format}
                      />
                    ),
                },
                {
                  key: "metric_without",
                  label: "Without",
                  numeric: true,
                  cell: (t) =>
                    t.without.metrics[name] && (
                      <MetricValue
                        games={t.without.record.games}
                        metric={t.without.metrics[name]}
                        format={format}
                      />
                    ),
                },
                {
                  key: "metric_difference",
                  label: "Difference",
                  numeric: true,
                  cell: (t) => difference(t, name),
                },
              ]}
            />
          )}
        </>
      )}
    </Section>
  );
}

const shownGames = 10;

function PlayedGames({ playerId }: { playerId: string }) {
  const squad = useOutletContext<Squad>();
  const games = useQuery({
    queryKey: ["games", squad.id, "of", playerId],
    queryFn: ({ signal }) =>
      api<List<Game>>(
        `/squads/${squad.id}/games?player_id=${playerId}&limit=${shownGames}`,
        { signal },
      ),
  });
  return (
    <Section title="Latest games" query={games}>
      {(list) => (
        <>
          <Table
            label="Latest games"
            rows={list.items}
            rowKey={(g) => g.id}
            columns={[
              {
                key: "played",
                label: "Played",
                cell: (g) => (
                  <SquadLink to={`games/${g.id}`}>
                    {played(g.played_at, g.created_at)}
                  </SquadLink>
                ),
              },
              {
                key: "result",
                label: "Result",
                cell: (g) => (
                  <>
                    <Result game={g} />
                    <LeftEarlyMark reason={rowOf(g, playerId)?.left_early} />
                  </>
                ),
              },
              ...(
                [
                  ["build_nickname", "Build"],
                  ["position_played", "Position played"],
                ] as const
              ).map(([key, label]) => ({
                key,
                label,
                cell: (g: Game) => rowOf(g, playerId)?.[key],
              })),
              ...(
                [
                  ["pts", "Points"],
                  ["reb", "Rebounds"],
                  ["ast", "Assists"],
                ] as const
              ).map(([key, label]) => ({
                key,
                label,
                numeric: true,
                cell: (g: Game) => rowOf(g, playerId)?.stats[key],
              })),
            ]}
          />
          {list.total > shownGames && (
            <SquadLink to={`games?player_id=${playerId}`}>
              All {gamesLabel(list.total)}
            </SquadLink>
          )}
        </>
      )}
    </Section>
  );
}

const rowOf = (g: Game, playerId: string) =>
  g.participants.find((p) => p.side === "ours" && p.player_id === playerId);
