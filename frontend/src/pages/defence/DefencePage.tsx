import {
  playerName,
  useReport,
  type Coverage,
  type Defence,
  type MatchupReport,
  type Names,
} from "../../api/analytics";
import {
  GameLinks,
  metricFilter,
  PlayerLink,
  SquadLink,
  Trend,
  useMetric,
} from "../../components/analytics";
import { DateRange } from "../../components/DateRange";
import { Filters } from "../../components/Filters";
import { MetricValue } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { gamesLabel } from "../../components/Record";
import { defenceMetrics, metric } from "../../metrics";
import { useUrlState } from "../../urlState";
import { positions } from "../import/gameDraft";

const total = (c: Coverage) => c.confirmed + c.assumed + c.unavailable;

const columnKeys = [
  "opponent_points",
  "opponent_efg_pct",
  "turnovers_forced",
  "margin",
  "matchup_plus_minus",
];

export function DefencePage() {
  const [params] = useUrlState();
  const classification =
    params.get("classification") === "confirmed" ? "confirmed" : "";
  const name = useMetric(defenceMetrics);
  const byDefender = useReport<MatchupReport>("matchups", { classification });
  const grid = useReport<MatchupReport>("matchups", {
    by: "position",
    classification,
  });
  const report = byDefender.data;
  const ids = report?.data.items.flatMap((d) => d.player_id ?? []) ?? [];
  const chosen = params.get("player_id") ?? "";
  const defender = ids.includes(chosen) ? chosen : ids[0];
  const current = report?.data.items.find((d) => d.player_id === defender);
  const plusMinusNote =
    name === "matchup_plus_minus" ? report?.data.note : undefined;
  return (
    <div className="grid grid-cols-1 gap-9 py-6">
      <title>Defence – NBA 2K Squad Analytics</title>
      <div>
        <h1 className="text-title">Defence</h1>
        <p className="mt-1 mb-4 max-w-prose text-quiet">
          What opponents did against whoever guarded them. Without a recorded
          matchup, the opponent at the same position is assumed.
        </p>
        <div className="mb-3">
          <DateRange />
        </div>
        <Filters
          filters={[
            {
              name: "classification",
              label: "Count",
              any: "Confirmed and assumed matchups",
              options: [{ value: "confirmed", label: "Only confirmed ones" }],
            },
            metricFilter("Show in the grid and trend", defenceMetrics),
            {
              name: "player_id",
              label: "Trend of defender",
              any:
                ids[0] && report
                  ? playerName(report.names, ids[0])
                  : "Nobody yet",
              options: ids.slice(1).map((id) => ({
                value: id,
                label: report ? playerName(report.names, id) : id,
              })),
            },
          ]}
        />
      </div>
      <Section
        title="By defender"
        note={
          byDefender.data?.data.note &&
          `Matchup plus/minus: ${byDefender.data.data.note}`
        }
        query={byDefender}
      >
        {({ data, names }) => <Defenders data={data} names={names} />}
      </Section>
      {ids.length > 0 && (
        <Section
          title={`Position against position: ${metric(name).label}`}
          note={
            <>
              Rows are your players, columns whom they guarded. Only a confirmed
              matchup can be between two different positions.
              {plusMinusNote && <> {plusMinusNote}</>}
            </>
          }
          query={grid}
        >
          {({ data }) => <Grid items={data.items} name={name} />}
        </Section>
      )}
      {defender && report && current && (
        <Trend
          subject="defender"
          id={defender}
          keys={defenceMetrics}
          query={{ classification }}
          choose={false}
          note={
            <>
              {playerName(report.names, defender)} as defender:{" "}
              {coverageText(current.coverage)}.
              {plusMinusNote && <> {plusMinusNote}</>}
            </>
          }
        />
      )}
    </div>
  );
}

const coverageText = (c: Coverage) =>
  `${c.confirmed} confirmed, ${c.assumed} assumed, ${c.unavailable} unavailable`;

function Defenders({ data, names }: { data: MatchupReport; names: Names }) {
  const c = data.coverage;
  if (total(c) === 0)
    return (
      <p className="border-t border-line py-6 text-quiet">
        No games yet. <SquadLink to="import">Add the first one</SquadLink>
      </p>
    );
  return (
    <>
      <p className="my-2">
        Of {total(c)} matchups, {coverageText(c)}.
        {c.several_opponents > 0 &&
          ` ${c.several_opponents} confirmed ones have several opponents, whose numbers can't be divided, so they count in no average.`}
      </p>
      <Table<Defence>
        label="Defenders"
        rows={data.items}
        rowKey={(d) => d.player_id ?? ""}
        columns={[
          {
            key: "player",
            label: "Defender",
            cell: (d) =>
              d.player_id && <PlayerLink names={names} id={d.player_id} />,
          },
          {
            key: "confirmed",
            label: "Confirmed",
            numeric: true,
            cell: (d) => d.coverage.confirmed,
          },
          {
            key: "assumed",
            label: "Assumed",
            numeric: true,
            cell: (d) => d.coverage.assumed,
          },
          {
            key: "unavailable",
            label: "Unavailable",
            numeric: true,
            cell: (d) => d.coverage.unavailable,
          },
          ...columnKeys.map((key) => ({
            key,
            label: metric(key).label,
            numeric: true,
            cell: (d: Defence) =>
              d.metrics[key] && (
                <MetricValue
                  games={d.games}
                  metric={d.metrics[key]}
                  format={metric(key).format}
                />
              ),
          })),
        ]}
      />
      {data.open_total > 0 && (
        <div className="mt-4">
          <h3 className="font-semibold">
            {gamesLabel(data.open_total)} still{" "}
            {data.open_total === 1 ? "needs" : "need"} a matchup
          </h3>
          <p className="text-note text-quiet">
            Nobody could be assumed there. Open a game and say who guarded whom.
          </p>
          <GameLinks games={data.open_games} />
        </div>
      )}
    </>
  );
}

function Grid({ items, name }: { items: Defence[]; name: string }) {
  const columns: (string | null)[] = [
    ...positions,
    ...(items.some((d) => d.opponent_position === null) ? [null] : []),
  ];
  return (
    <Table
      label="Position against position"
      rows={positions}
      rowKey={(p) => p}
      columns={[
        { key: "ours", label: "Your player at", cell: (p) => p },
        ...columns.map((theirs) => ({
          key: theirs ?? "unknown",
          label: theirs ? `Guarding ${theirs}` : "Position not recorded",
          cell: (ours: string) => {
            const d = items.find(
              (i) => i.position === ours && i.opponent_position === theirs,
            );
            const m = d?.metrics[name];
            return d && m ? (
              <>
                <MetricValue
                  games={d.games}
                  metric={m}
                  format={metric(name).format}
                />
                <span className="block text-note text-quiet">
                  {d.coverage.confirmed} confirmed, {d.coverage.assumed} assumed
                </span>
              </>
            ) : (
              <span className="text-quiet">No data</span>
            );
          },
        })),
      ]}
    />
  );
}
