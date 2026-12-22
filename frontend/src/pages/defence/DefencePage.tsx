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
import { Filters, type Filter } from "../../components/Filters";
import { MetricValue } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { Tabs } from "../../components/Tabs";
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

/** Which matchups count, from the address. */
const useClassification = () =>
  useUrlState()[0].get("classification") === "confirmed" ? "confirmed" : "";

const countFilter = {
  name: "classification",
  label: "Count",
  any: "Confirmed and assumed matchups",
  options: [{ value: "confirmed", label: "Only confirmed ones" }],
};

const none = <p className="py-3 text-quiet">No matchups to show.</p>;

export function DefencePage() {
  return (
    <div className="grid grid-cols-1 gap-6 py-6">
      <title>Defence – NBA 2K Squad Analytics</title>
      <div>
        <h1 className="text-title">Defence</h1>
        <p className="mt-1 max-w-prose text-quiet">
          What opponents did against whoever guarded them. Without a recorded
          matchup, the opponent at the same position is assumed.
        </p>
      </div>
      <Tabs
        label="Defence"
        keep={["from", "to", "classification", "metric", "player_id"]}
        tabs={[
          { view: "defenders", label: "Defenders", content: <ByDefender /> },
          { view: "positions", label: "By position", content: <ByPosition /> },
          { view: "trend", label: "Trend", content: <DefenderTrend /> },
        ]}
      />
    </div>
  );
}

function Controls({ filters }: { filters: Filter[] }) {
  return (
    <div className="grid gap-3">
      <DateRange />
      <Filters filters={filters} />
    </div>
  );
}

function ByDefender() {
  const query = useReport<MatchupReport>("matchups", {
    classification: useClassification(),
  });
  return (
    <>
      <Controls filters={[countFilter]} />
      <Section
        title="By defender"
        note={query.data && `Matchup plus/minus: ${query.data.data.note}`}
        query={query}
      >
        {({ data, names }) => <Defenders data={data} names={names} />}
      </Section>
    </>
  );
}

function ByPosition() {
  const name = useMetric(defenceMetrics);
  const query = useReport<MatchupReport>("matchups", {
    by: "position",
    classification: useClassification(),
  });
  return (
    <>
      <Controls
        filters={[countFilter, metricFilter("Metric", defenceMetrics)]}
      />
      <Section
        title={`Position against position: ${metric(name).label}`}
        note={
          <>
            Rows are your players, columns whom they guarded. Only a confirmed
            matchup can be between two different positions.
            {name === "matchup_plus_minus" && <> {query.data?.data.note}</>}
          </>
        }
        query={query}
      >
        {({ data }) =>
          data.items.length === 0 ? (
            none
          ) : (
            <Grid items={data.items} name={name} />
          )
        }
      </Section>
    </>
  );
}

function DefenderTrend() {
  const [params] = useUrlState();
  const classification = useClassification();
  const name = useMetric(defenceMetrics);
  const query = useReport<MatchupReport>("matchups", { classification });
  const report = query.data;
  const ids = report?.data.items.flatMap((d) => d.player_id ?? []) ?? [];
  const chosen = params.get("player_id") ?? "";
  const defender = ids.includes(chosen) ? chosen : ids[0];
  const current = report?.data.items.find((d) => d.player_id === defender);
  return (
    <>
      <Controls
        filters={[
          countFilter,
          metricFilter("Metric", defenceMetrics),
          {
            name: "player_id",
            label: "Defender",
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
      {defender && report && current ? (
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
              {name === "matchup_plus_minus" && <> {report.data.note}</>}
            </>
          }
        />
      ) : (
        <Section title="Trend" query={query}>
          {() => none}
        </Section>
      )}
    </>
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
