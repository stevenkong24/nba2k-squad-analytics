import {
  useReport,
  type CloseSplit,
  type Closeness,
} from "../../api/analytics";
import {
  Difference,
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

/** Whether the squad and its players do better when a game is tight. The player metric is in the address. */
export function CloseGames() {
  const query = useReport<Closeness>("closeness");
  const name = useMetric(playerMetrics);
  return (
    <Section
      title="Close games"
      note={`Games that ended within ${query.data?.data.limit ?? 5} points, and the others. A difference needs 5 games on both sides.`}
      query={query}
    >
      {({ data, names }) =>
        data.players.length === 0 ? (
          <p className="py-3 text-quiet">No finished games yet.</p>
        ) : (
          <>
            <Table
              label="Record in close games"
              rows={[
                { label: "Close games", record: data.team.close.record },
                { label: "Other games", record: data.team.other.record },
              ]}
              rowKey={(r) => r.label}
              columns={[
                { key: "games", label: "Games", cell: (r) => r.label },
                ...recordColumns<{
                  label: string;
                  record: CloseSplit["close"]["record"];
                }>((r) => r.record),
              ]}
            />
            <div className="mt-6">
              <Filters
                filters={[metricFilter("Compare players by", playerMetrics)]}
              />
              <Table
                label="Players in close games"
                rows={data.players}
                rowKey={(p) => p.player_id}
                columns={[
                  {
                    key: "player",
                    label: "Player",
                    cell: (p) => <PlayerLink names={names} id={p.player_id} />,
                  },
                  ...(
                    [
                      ["close", "In close games"],
                      ["other", "In other games"],
                    ] as const
                  ).map(([key, label]) => ({
                    key,
                    label,
                    numeric: true,
                    cell: (p: CloseSplit) => {
                      const value = p[key].metrics[name];
                      return (
                        value && (
                          <MetricValue
                            games={data.team[key].record.games}
                            metric={value}
                            format={metric(name).format}
                          />
                        )
                      );
                    },
                  })),
                  ...(data.players.some((p) => name in p.difference)
                    ? [
                        {
                          key: "difference",
                          label: "Difference",
                          numeric: true,
                          cell: (p: CloseSplit) => (
                            <Difference
                              value={p.difference[name]}
                              name={name}
                            />
                          ),
                        },
                      ]
                    : []),
                ]}
              />
            </div>
            {data.ended_early_games > 0 && (
              <p className="mt-2 text-note text-quiet">
                Left out: {gamesLabel(data.ended_early_games)} that ended early.
              </p>
            )}
          </>
        )
      }
    </Section>
  );
}
