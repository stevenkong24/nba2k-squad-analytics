import { Link } from "react-router";

import {
  useReport,
  type GameResult,
  type Outcomes,
  type Quarters,
  type WinRecord,
} from "../../api/analytics";
import { GameLinks, Notes, recordColumns } from "../../components/analytics";
import { CloseGames } from "./CloseGames";
import { GameOfSession } from "./GameOfSession";
import { SquadGoals } from "./Goals";
import { ScoringBalance } from "./ScoringBalance";
import { DateRange } from "../../components/DateRange";
import { MetricValue } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { gamesLabel } from "../../components/Record";
import { useUrlState } from "../../urlState";
import { WinsAndLosses } from "./WinsAndLosses";

const views = [
  { view: "", label: "What wins", content: <WhatWins /> },
  { view: "flow", label: "Game flow", content: <GameFlow /> },
  { view: "goals", label: "Goals", content: <SquadGoals /> },
];

/** What the squad's wins and losses have in common. The tab is in the address. */
export function ResultsPage() {
  const [params] = useUrlState();
  const current = views.find((v) => v.view === params.get("view")) ?? views[0];
  const to = (view: string) => {
    const next = new URLSearchParams();
    for (const key of ["from", "to"]) {
      const value = params.get(key);
      if (value) next.set(key, value);
    }
    if (view) next.set("view", view);
    return `?${next}`;
  };
  return (
    <div className="grid grid-cols-1 gap-6 py-6">
      <title>Results – NBA 2K Squad Analytics</title>
      <h1 className="text-title">Results</h1>
      <nav aria-label="Results" className="border-b border-line">
        <ul className="flex gap-6">
          {views.map(({ view, label }) => (
            <li key={view}>
              <Link
                to={to(view)}
                aria-current={view === current?.view ? "page" : undefined}
                className="-mb-px flex min-h-11 items-center border-b-2 border-transparent text-quiet hover:text-ink aria-[current]:border-accent aria-[current]:font-semibold aria-[current]:text-accent"
              >
                {label}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
      <DateRange />
      <div className="grid grid-cols-1 gap-9">{current?.content}</div>
    </div>
  );
}

function WhatWins() {
  const outcomes = useReport<Outcomes>("outcomes");
  return (
    <>
      <Section
        title="Wins and losses"
        note="The team's averages, without the AI teammate. This shows what happened together, not what caused it."
        query={outcomes}
      >
        {({ data }) =>
          data.won.record.games + data.lost.record.games === 0 ? (
            <p className="py-3 text-quiet">No games yet.</p>
          ) : (
            <>
              <WinsAndLosses data={data} />
              <Notes guests={data.guest_games} early={data.ended_early_games} />
            </>
          )
        }
      </Section>
      <ScoringBalance />
    </>
  );
}

function GameFlow() {
  const quarters = useReport<Quarters>("quarters");
  return (
    <>
      <Section
        title="By quarter"
        note="Points for each quarter, without overtime. They include the AI teammate's points, because the screen doesn't show those by quarter."
        query={quarters}
      >
        {({ data }) => (
          <>
            {data.games === 0 ? (
              <p className="py-3 text-quiet">
                No games with quarter scores yet.
              </p>
            ) : (
              <>
                <p className="text-quiet">{gamesLabel(data.games)}</p>
                <ByQuarter data={data} />
              </>
            )}
            <LeftOut data={data} />
          </>
        )}
      </Section>
      <Section
        title="Leads and comebacks"
        note="Only the score at the end of a quarter is known, so a lead lost and won back within one isn't seen."
        query={quarters}
      >
        {({ data }) =>
          data.games === 0 ? (
            <p className="py-3 text-quiet">No games with quarter scores yet.</p>
          ) : (
            <Leads data={data} />
          )
        }
      </Section>
      <CloseGames />
      <GameOfSession />
    </>
  );
}

function ByQuarter({ data }: { data: Quarters }) {
  return (
    <Table
      label="Points by quarter"
      rows={data.quarters}
      rowKey={(q) => String(q.quarter)}
      columns={[
        { key: "quarter", label: "Quarter", cell: (q) => `Q${q.quarter}` },
        {
          key: "margin",
          label: "Margin",
          numeric: true,
          cell: (q) => (
            <MetricValue games={data.games} metric={q.margin} format="signed" />
          ),
        },
        {
          key: "scored",
          label: "Scored",
          numeric: true,
          cell: (q) => (
            <MetricValue games={data.games} metric={q.scored} format="number" />
          ),
        },
        {
          key: "conceded",
          label: "Conceded",
          numeric: true,
          cell: (q) => (
            <MetricValue
              games={data.games}
              metric={q.conceded}
              format="number"
            />
          ),
        },
        ...(
          [
            ["won", "Quarters won"],
            ["tied", "Tied"],
            ["lost", "Lost"],
          ] as const
        ).map(([key, label]) => ({
          key,
          label,
          numeric: true,
          cell: (q: Quarters["quarters"][number]) => q[key],
        })),
      ]}
    />
  );
}

function LeftOut({ data }: { data: Quarters }) {
  const reasons = [
    data.ended_early_games > 0 &&
      `${gamesLabel(data.ended_early_games)} that ended early`,
    data.conflict_games > 0 &&
      `${gamesLabel(data.conflict_games)} whose quarters don't add up to the score`,
    data.not_recorded_games > 0 &&
      `${gamesLabel(data.not_recorded_games)} without quarter scores`,
  ].filter(Boolean);
  return reasons.length === 0 ? null : (
    <p className="mt-2 text-note text-quiet">Left out: {reasons.join(", ")}.</p>
  );
}

type Situation = { key: string; label: string; record: WinRecord };

const when = (after: number) =>
  after === 2 ? "at half-time" : "after three quarters";

function Leads({ data }: { data: Quarters }) {
  const rows: Situation[] = [
    ...data.checkpoints.flatMap((c) =>
      (["leading", "tied", "trailing"] as const).map((key) => ({
        key: `${c.after}${key}`,
        label: `${key[0]?.toUpperCase()}${key.slice(1)} ${when(c.after)}`,
        record: c[key],
      })),
    ),
    { key: "overtime", label: "Went to overtime", record: data.overtime },
  ];
  return (
    <>
      <Table
        label="Record by situation"
        rows={rows.filter((r) => r.record.games > 0)}
        rowKey={(r) => r.key}
        columns={[
          { key: "situation", label: "Situation", cell: (r) => r.label },
          ...recordColumns<Situation>((r) => r.record),
        ]}
      />
      <div className="mt-6 grid gap-x-12 gap-y-6 md:grid-cols-2">
        {data.checkpoints.map((c) => (
          <div key={c.after} className="grid content-start gap-4">
            <Games
              title={`Trailed ${when(c.after)}, won`}
              games={c.comebacks}
            />
            <Games title={`Led ${when(c.after)}, lost`} games={c.lost_leads} />
          </div>
        ))}
      </div>
    </>
  );
}

function Games({ title, games }: { title: string; games: GameResult[] }) {
  return (
    <div>
      <h3 className="font-semibold">{title}</h3>
      {games.length === 0 ? (
        <p className="text-quiet">None.</p>
      ) : (
        <GameLinks games={games} />
      )}
    </div>
  );
}
