import type { ReactNode } from "react";

import {
  buildName,
  playerName,
  useReport,
  type GameLine,
  type Lines,
  type Milestone,
  type Names,
} from "../../api/analytics";
import {
  BuildLink,
  PlayerLink,
  played,
  SquadLink,
} from "../../components/analytics";
import { DateRange } from "../../components/DateRange";
import { Filters } from "../../components/Filters";
import { show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";
import { Tabs } from "../../components/Tabs";
import { metric } from "../../metrics";
import { useUrlState } from "../../urlState";
import { MonthlyAwards } from "./Awards";
import { CareerTotals } from "./CareerTotals";
import { logColumns, signed } from "../builds/GameLog";

const recordNames: Record<string, string> = {
  missed_shots: "Missed shots",
  fg_pct: "Field goal % (10+ attempts)",
  three_made: "Three-pointers made",
  fgm: "Field goals made",
};

export const recordLabel = (key: string) =>
  recordNames[key] ?? metric(key).label;

export const recordValue = (key: string, v: number) =>
  key === "fg_pct"
    ? show(v, "percent")
    : key === "game_score"
      ? show(v, "number")
      : key === "matchup_plus_minus"
        ? signed(v)
        : String(v);

export const milestoneLabels: Record<Milestone, string> = {
  triple_double: "Triple-double",
  double_double: "Double-double",
  "40_points": "40 points",
  "30_points": "30 points",
};

type Row = Lines["records"][number];

function Hall({
  data,
  names,
  lines,
  kind,
}: {
  data: Lines;
  names: Names;
  lines: Map<string, GameLine>;
  kind: "fame" | "shame";
}) {
  const rows = data.records.filter(
    (r) => r.kind === kind && r.entries.length > 0,
  );
  const columns: Column<Row>[] = [
    {
      key: "record",
      label: "Record",
      cell: (r) => recordLabel(r.key),
    },
    ...[1, 2, 3].map((place): Column<Row> => ({
      key: `place${place}`,
      label: ["1st", "2nd", "3rd"][place - 1] ?? "",
      cell: (r) => {
        const held = r.entries.filter((e) => e.place === place);
        const [first] = held;
        if (!first)
          return (
            <span className="text-quiet">
              {place > 1 ? "Shared above" : "—"}
            </span>
          );
        return (
          <span className="inline-block">
            <span className="text-section font-semibold tabular-nums">
              {recordValue(r.key, first.value)}
            </span>
            {held.length > 1 && (
              <span className="text-note text-quiet">
                {" "}
                tied, {held.length} games
              </span>
            )}
            {held.map((e) => {
              const line = lines.get(`${e.game_id}:${e.player_id}`);
              return (
                <span
                  key={`${e.game_id}:${e.player_id}`}
                  className="block text-note"
                >
                  <PlayerLink names={names} id={e.player_id} />
                  <span className="text-quiet">
                    {" "}
                    {buildName(names, e.build_id)},{" "}
                  </span>
                  <SquadLink to={`games/${e.game_id}`}>
                    {line ? played(line.played_at, line.added_at) : "the game"}
                  </SquadLink>
                </span>
              );
            })}
          </span>
        );
      },
    })),
  ];
  return rows.length === 0 ? (
    <p className="py-3 text-quiet">No complete box scores yet.</p>
  ) : (
    <Table<Row>
      label={kind === "fame" ? "Hall of fame" : "Hall of shame"}
      rows={rows}
      rowKey={(r) => r.key}
      columns={columns}
    />
  );
}

/** Every game line of the squad, its best and worst games, and milestones. */
export function RecordsPage() {
  const query = useReport<Lines>("lines");
  const [params] = useUrlState();
  const dated = (content: ReactNode) => (
    <>
      <DateRange />
      {content}
    </>
  );
  return (
    <div className="grid grid-cols-1 gap-6 py-6">
      <title>Records – NBA 2K Squad Analytics</title>
      <h1 className="text-title">Records</h1>
      <Tabs
        label="Records"
        keep={["from", "to", "player_id", "build_id"]}
        tabs={[
          {
            view: "best",
            label: "Best and worst",
            content: dated(
              <>
                {" "}
                <Section
                  title="Hall of fame"
                  note="The three best single games for each statistic. A game with a value not recorded is left out of that record."
                  query={query}
                >
                  {({ data, names }) => (
                    <Hall
                      data={data}
                      names={names}
                      kind="fame"
                      lines={index(data.items)}
                    />
                  )}
                </Section>
                <Section
                  title="Hall of shame"
                  note="The lowest Game Score, field goal % and matchup plus/minus, and the most turnovers, fouls and missed shots."
                  query={query}
                >
                  {({ data, names }) => (
                    <Hall
                      data={data}
                      names={names}
                      kind="shame"
                      lines={index(data.items)}
                    />
                  )}
                </Section>
              </>,
            ),
          },
          {
            view: "milestones",
            label: "Milestones",
            content: dated(
              <>
                {" "}
                <Section
                  title="Milestones"
                  note="Double-doubles count 10 or more in two of points, rebounds, assists, steals and blocks; triple-doubles in three, and are double-doubles too. 40-point games are 30-point games too."
                  query={query}
                >
                  {({ data, names }) =>
                    data.milestones.length === 0 ? (
                      <p className="py-3 text-quiet">No games yet.</p>
                    ) : (
                      <Table
                        label="Milestones"
                        rows={data.milestones}
                        rowKey={(m) => m.player_id}
                        columns={[
                          {
                            key: "player",
                            label: "Player",
                            cell: (m) => (
                              <PlayerLink names={names} id={m.player_id} />
                            ),
                          },
                          ...(
                            [
                              ["double_doubles", "Double-doubles"],
                              ["triple_doubles", "Triple-doubles"],
                              ["thirty_point_games", "30-point games"],
                              ["forty_point_games", "40-point games"],
                            ] as const
                          ).map(([key, label]) => ({
                            key,
                            label,
                            numeric: true,
                            cell: (m: Lines["milestones"][number]) => m[key],
                          })),
                        ]}
                      />
                    )
                  }
                </Section>
                <CareerTotals />
              </>,
            ),
          },
          {
            view: "awards",
            label: "Awards",
            content: dated(<MonthlyAwards />),
          },
          {
            view: "lines",
            label: "Every game line",
            content: dated(
              <Section
                title="Every game line"
                note="Click a column to find the highs and lows. Filters only hide lines."
                query={query}
              >
                {({ data, names }) => {
                  const rows = data.items.filter(
                    (l) =>
                      (!params.has("player_id") ||
                        l.player_id === params.get("player_id")) &&
                      (!params.has("build_id") ||
                        l.build_id === params.get("build_id")),
                  );
                  return (
                    <>
                      <Filters
                        filters={[
                          {
                            name: "player_id",
                            label: "Player",
                            any: "All players",
                            options: unique(
                              data.items.map((l) => l.player_id),
                            ).map((id) => ({
                              value: id,
                              label: playerName(names, id),
                            })),
                          },
                          {
                            name: "build_id",
                            label: "Build",
                            any: "All builds",
                            options: unique(
                              data.items.map((l) => l.build_id),
                            ).map((id) => ({
                              value: id,
                              label: buildName(names, id),
                            })),
                          },
                        ]}
                      />
                      {rows.length === 0 ? (
                        <p className="py-3 text-quiet">
                          {data.items.length === 0
                            ? "No games yet."
                            : "No lines match these filters."}
                        </p>
                      ) : (
                        <Table<GameLine>
                          label="Every game line"
                          rows={rows}
                          rowKey={(l) => `${l.game_id}:${l.player_id}`}
                          columns={[
                            ...logColumns.slice(0, 1),
                            {
                              key: "player",
                              label: "Player",
                              sort: "ascending",
                              value: (l) => playerName(names, l.player_id),
                              cell: (l) => (
                                <PlayerLink names={names} id={l.player_id} />
                              ),
                            },
                            {
                              key: "build",
                              label: "Build",
                              sort: "ascending",
                              value: (l) => buildName(names, l.build_id),
                              cell: (l) => (
                                <BuildLink names={names} id={l.build_id} />
                              ),
                            },
                            ...logColumns.slice(1),
                            {
                              key: "milestones",
                              label: "Milestones",
                              cell: (l) =>
                                l.milestones.length === 0 ? (
                                  <span className="text-quiet">—</span>
                                ) : (
                                  l.milestones
                                    .map((m) => milestoneLabels[m])
                                    .join(", ")
                                ),
                            },
                          ]}
                        />
                      )}
                    </>
                  );
                }}
              </Section>,
            ),
          },
        ]}
      />
    </div>
  );
}

const unique = (ids: string[]) => [...new Set(ids)];

const index = (items: GameLine[]) =>
  new Map(items.map((l) => [`${l.game_id}:${l.player_id}`, l]));
