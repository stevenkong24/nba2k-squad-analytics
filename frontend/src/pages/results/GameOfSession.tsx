import { useReport, type SessionOrder } from "../../api/analytics";
import {
  metricFilter,
  PlayerLink,
  recordColumns,
  useMetric,
} from "../../components/analytics";
import { Filters } from "../../components/Filters";
import { MetricValue } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { gamesLabel } from "../../components/Record";
import { metric, playerMetrics } from "../../metrics";

const places = ["First", "Second", "Third", "Fourth and later"];
const label = (place: number) => places[place - 1] ?? String(place);

/** How the squad and its players do as an evening goes on. It shares the player metric in the address with the close games. */
export function GameOfSession() {
  const query = useReport<SessionOrder>("session_order");
  const name = useMetric(playerMetrics);
  return (
    <Section
      title="Game of the session"
      note="How the first game of an evening compares with later ones. Lineups and opponents change too, so a drop doesn't show that anybody was tired."
      query={query}
    >
      {({ data, names }) => {
        const players = [
          ...new Set(
            data.items.flatMap((i) => i.players.map((p) => p.player_id)),
          ),
        ];
        return (
          <>
            {data.items.length === 0 ? (
              <p className="py-3 text-quiet">No games with a date yet.</p>
            ) : (
              <>
                <Table<SessionOrder["items"][number]>
                  label="Record by game of the session"
                  rows={data.items}
                  rowKey={(i) => String(i.place)}
                  columns={[
                    {
                      key: "place",
                      label: "Game of the session",
                      cell: (i) => label(i.place),
                    },
                    ...recordColumns<SessionOrder["items"][number]>(
                      (i) => i.team.record,
                    ),
                  ]}
                />
                <div className="mt-6">
                  <Filters
                    filters={[metricFilter("Show for players", playerMetrics)]}
                  />
                  <Table
                    label="Players by game of the session"
                    rows={players}
                    rowKey={(id) => id}
                    columns={[
                      {
                        key: "player",
                        label: "Player",
                        cell: (id) => <PlayerLink names={names} id={id} />,
                      },
                      ...data.items.map((i) => ({
                        key: String(i.place),
                        label: label(i.place),
                        numeric: true,
                        cell: (id: string) => {
                          const value = i.players.find(
                            (p) => p.player_id === id,
                          )?.metrics[name];
                          return value ? (
                            <MetricValue
                              games={i.team.record.games}
                              metric={value}
                              format={metric(name).format}
                            />
                          ) : (
                            <span className="text-quiet">Didn't play</span>
                          );
                        },
                      })),
                    ]}
                  />
                </div>
              </>
            )}
            {data.undated_games > 0 && (
              <p className="mt-2 text-note text-quiet">
                Left out: {gamesLabel(data.undated_games)} without a date.
              </p>
            )}
          </>
        );
      }}
    </Section>
  );
}
