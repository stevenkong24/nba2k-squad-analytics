import { useParams } from "react-router";

import { playerName, useReport, type LineupDetail } from "../../api/analytics";
import {
  BuildLink,
  courtMembers,
  GameLinks,
  MetricList,
  Notes,
  PlayerLink,
  recordColumns,
  Trend,
} from "../../components/analytics";
import { Court } from "../../components/Court";
import { MetricValue, show } from "../../components/MetricValue";
import { Failure, Loading } from "../../components/states";
import { Table } from "../../components/Table";
import { RecordLine } from "../../components/Record";
import { metric, teamMetrics } from "../../metrics";

type Member = LineupDetail["member_summaries"][number];
type Company = LineupDetail["company"][number];

export function LineupPage() {
  const { lineupId = "" } = useParams();
  const report = useReport<LineupDetail>(`lineups/${lineupId}`);
  const title = <title>Lineup – NBA 2K Squad Analytics</title>;
  if (!report.data)
    return (
      <>
        {title}
        {report.error ? (
          <Failure error={report.error} onRetry={() => void report.refetch()} />
        ) : (
          <Loading what="the lineup" />
        )}
      </>
    );
  const { data: l, names } = report.data;
  const size = l.members.length;
  return (
    <div className="grid grid-cols-1 gap-9 py-6">
      {title}
      <div>
        <h1 className="mb-4 text-title">
          {l.members.map((m) => playerName(names, m.player_id)).join(", ")}
        </h1>
        <div className="grid gap-x-8 gap-y-6 lg:grid-cols-[minmax(0,8fr)_minmax(20rem,5fr)]">
          <Court
            ai={size === 4 && l.guest_games === 0}
            members={courtMembers(l, names, (id) => {
              const points = l.member_summaries.find((m) => m.player_id === id)
                ?.metrics.points?.value;
              return points == null
                ? undefined
                : `${show(points, "number")} points a game`;
            })}
          />
          <div>
            <RecordLine record={l.record} />
            <p className="mt-3 max-w-prose text-quiet">
              {size === 4
                ? "Four of your players are named here. The fifth is usually the AI player, whose statistics are left out of these numbers, but whose play still affects the result."
                : `These ${size} played together. Who else was on the team differs, as shown below.`}
            </p>
            <Notes guests={l.guest_games} early={l.ended_early_games} />
          </div>
        </div>
      </div>
      <section>
        <h2 className="mb-2 text-section">Team averages</h2>
        <MetricList
          values={l.metrics}
          games={l.record.games}
          keys={teamMetrics}
        />
      </section>
      <section>
        <h2 className="text-section">Each member in these games</h2>
        <Table<Member>
          label="Members"
          rows={l.member_summaries}
          rowKey={(m) => m.player_id}
          columns={[
            {
              key: "player",
              label: "Player",
              cell: (m) => <PlayerLink names={names} id={m.player_id} />,
            },
            {
              key: "position",
              label: "Position played",
              cell: (m) => m.position,
            },
            {
              key: "build",
              label: "Build",
              cell: (m) => <BuildLink names={names} id={m.build_id} />,
            },
            ...["points", "rebounds", "assists", "turnovers", "ts_pct"].map(
              (key) => ({
                key,
                label: metric(key).label,
                numeric: true,
                cell: (m: Member) =>
                  m.metrics[key] && (
                    <MetricValue
                      games={l.record.games}
                      metric={m.metrics[key]}
                      format={metric(key).format}
                    />
                  ),
              }),
            ),
          ]}
        />
      </section>
      {size < 4 && (
        <section>
          <h2 className="text-section">Who else played</h2>
          <Table<Company>
            label="Who else played"
            rows={l.company}
            rowKey={(c) => c.player_ids.join()}
            columns={[
              {
                key: "who",
                label: "Other players",
                cell: (c) =>
                  c.player_ids.map((id) => playerName(names, id)).join(", ") ||
                  "Nobody else from the squad",
              },
              ...recordColumns<Company>((c) => c.record),
            ]}
          />
        </section>
      )}
      <Trend subject="lineup" id={lineupId} keys={teamMetrics} />
      <section>
        <h2 className="text-section">Games</h2>
        <GameLinks games={l.games} />
      </section>
    </div>
  );
}
