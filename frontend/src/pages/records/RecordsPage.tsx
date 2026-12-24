import type { ReactNode } from "react";

import {
  buildName,
  playerName,
  useReport,
  type GameLine,
  type Lines,
  type Milestone,
} from "../../api/analytics";
import { BuildLink, PlayerLink } from "../../components/analytics";
import { DateRange } from "../../components/DateRange";
import { Filters } from "../../components/Filters";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { Tabs } from "../../components/Tabs";
import { useUrlState } from "../../urlState";
import { MonthlyAwards } from "./Awards";
import { CareerTotals } from "./CareerTotals";
import { RecordBook } from "./RecordBook";
import { logColumns } from "../builds/GameLog";

export const milestoneLabels: Record<Milestone, string> = {
  triple_double: "Triple-double",
  double_double: "Double-double",
  "40_points": "40 points",
  "30_points": "30 points",
};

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
            label: "Record book",
            content: dated(<RecordBook query={query} />),
          },
          {
            view: "milestones",
            label: "Milestones",
            content: dated(
              <>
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
