import { useState, type ReactNode } from "react";
import { useParams } from "react-router";

import {
  buildName,
  playerName,
  useReport,
  type Names,
  type SessionDetail,
} from "../../api/analytics";
import {
  GameLinks,
  placeLabel,
  PlayerLink,
  SquadLink,
} from "../../components/analytics";
import { Button } from "../../components/Button";
import { show } from "../../components/MetricValue";
import { Failure, Loading, Success } from "../../components/states";
import { Table, type Column } from "../../components/Table";
import { gamesLabel } from "../../components/Record";
import { metric } from "../../metrics";
import { readOnly } from "../../published/mode";
import { logColumns } from "../builds/GameLog";
import { recordLabel, recordValue } from "../records/RecordBook";
import { milestoneLabels } from "../records/RecordsPage";
import { AwardList } from "../records/Awards";
import { DiscordRecap } from "./DiscordRecap";
import { sessionTitle, times } from "./parts";

/** The recap of one evening. It says what happened, on too few games to say more. */
export function SessionPage() {
  const { sessionId = "" } = useParams();
  const query = useReport<SessionDetail>(`sessions/${sessionId}`);
  const [posting, setPosting] = useState(false);
  const [posted, setPosted] = useState(false);
  if (!query.data)
    return (
      <>
        <title>Session – NBA 2K Squad Analytics</title>
        {query.error ? (
          <Failure error={query.error} onRetry={() => void query.refetch()} />
        ) : (
          <Loading what="the session" />
        )}
      </>
    );
  const { data, names } = query.data;
  return (
    <div className="grid grid-cols-1 gap-9 py-6">
      <title>{`${sessionTitle(data)} – NBA 2K Squad Analytics`}</title>
      <div>
        <h1 className="text-title">{sessionTitle(data)}</h1>
        <p className="text-quiet">
          {gamesLabel(data.games)}, {data.wins}–{data.losses}. {times(data)}.
          What happened in one session is too little to judge anybody by.
        </p>
        {!readOnly && (
          <>
            <Button
              className="mt-3"
              onClick={() => {
                setPosted(false);
                setPosting(true);
              }}
            >
              Post to Discord
            </Button>
            <Success>{posted && "The recap is in Discord."}</Success>
          </>
        )}
        {posting && (
          <DiscordRecap
            sessionId={data.id}
            onClose={() => setPosting(false)}
            onDone={() => {
              setPosting(false);
              setPosted(true);
            }}
          />
        )}
      </div>
      <div className="grid gap-x-12 gap-y-9 lg:grid-cols-2">
        <Part title="Games">
          <GameLinks games={data.results} />
        </Part>
        <Part title="Best and worst line">
          <Highlights data={data} names={names} />
        </Part>
      </div>
      <Part
        title="Awards"
        note="For what happened in this session, however few games it had."
      >
        <AwardList awards={data.awards} names={names} />
      </Part>
      <Part title="Players">
        <Players data={data} names={names} />
      </Part>
      <Part title="Lineups">
        {data.lineups.length === 0 ? (
          <p className="text-quiet">No two of you played together.</p>
        ) : (
          <Table
            label="Lineups"
            rows={data.lineups}
            rowKey={(l) => l.id}
            columns={[
              {
                key: "lineup",
                label: "Lineup",
                cell: (l) => (
                  <SquadLink to={`lineups/${l.id}`}>
                    {l.members.map((m) => placeLabel(names, m)).join(", ")}
                  </SquadLink>
                ),
              },
              {
                key: "games",
                label: "Games",
                numeric: true,
                cell: (l) => l.games,
              },
              {
                key: "record",
                label: "Won–lost",
                numeric: true,
                cell: (l) => `${l.wins}–${l.games - l.wins}`,
              },
            ]}
          />
        )}
      </Part>
      <Part
        title="Records"
        note="Where this session's games stand now among all of the squad's games."
      >
        <Records data={data} names={names} />
      </Part>
      <Part title="Every line">
        {data.lines.length === 0 ? (
          <p className="text-quiet">Nobody of the squad played.</p>
        ) : (
          <Table
            label="Every line"
            rows={data.lines}
            rowKey={(l) => `${l.game_id}:${l.player_id}`}
            columns={[
              ...logColumns.slice(0, 1),
              {
                key: "player",
                label: "Player",
                cell: (l) => (
                  <>
                    <PlayerLink names={names} id={l.player_id} />
                    <span className="block text-note text-quiet">
                      {buildName(names, l.build_id)}
                    </span>
                  </>
                ),
              },
              ...logColumns.slice(1),
              {
                key: "milestones",
                label: "Milestones",
                cell: (l) =>
                  l.milestones.map((m) => milestoneLabels[m]).join(", ") || (
                    <span className="text-quiet">—</span>
                  ),
              },
            ]}
          />
        )}
      </Part>
    </div>
  );
}

type Props = { data: SessionDetail; names: Names };

function Part({
  title,
  note,
  children,
}: {
  title: string;
  note?: string;
  children: ReactNode;
}) {
  return (
    <section className="min-w-0">
      <h2 className="text-section">{title}</h2>
      {note && <p className="max-w-prose text-note text-quiet">{note}</p>}
      <div className="mt-2">{children}</div>
    </section>
  );
}

function Highlights({ data, names }: Props) {
  if (data.best.length === 0)
    return <p className="text-quiet">No complete box scores.</p>;
  const lines = (label: string, entries: SessionDetail["best"]) =>
    entries.map((e) => (
      <li
        key={`${label}${e.game_id}${e.player_id}`}
        className="flex flex-wrap items-center gap-x-3 border-t border-line"
      >
        <span className="text-quiet">{label}</span>
        <PlayerLink names={names} id={e.player_id} />
        <span className="tabular-nums">
          Game Score {show(e.value, "number")}
        </span>
        <SquadLink to={`games/${e.game_id}`}>See the game</SquadLink>
      </li>
    ));
  return (
    <ul>
      {lines("Best", data.best)}
      {lines("Worst", data.worst)}
    </ul>
  );
}

function Players({ data, names }: Props) {
  type Row = SessionDetail["players"][number];
  if (data.players.length === 0)
    return <p className="text-quiet">Nobody of the squad played.</p>;
  const average = (key: string): Column<Row> => ({
    key,
    label: metric(key).label,
    numeric: true,
    cell: (p) => {
      const value = p.metrics[key]?.value ?? null;
      return value === null ? null : show(value, metric(key).format);
    },
  });
  /** The average with the total under it. */
  const both = (key: string, total: "pts" | "reb" | "ast"): Column<Row> => ({
    ...average(key),
    cell: (p) => {
      const value = p.metrics[key]?.value ?? null;
      return value === null ? null : (
        <>
          {show(value, "number")}
          {p.totals[total] !== null && (
            <span className="block text-note text-quiet">
              {p.totals[total]} in total
            </span>
          )}
        </>
      );
    },
  });
  return (
    <Table
      label="Averages in this session"
      rows={data.players}
      rowKey={(p) => p.player_id}
      columns={[
        {
          key: "player",
          label: "Player",
          cell: (p) => <PlayerLink names={names} id={p.player_id} />,
        },
        { key: "games", label: "Games", numeric: true, cell: (p) => p.games },
        both("points", "pts"),
        both("rebounds", "reb"),
        both("assists", "ast"),
        ...[
          "steals",
          "blocks",
          "turnovers",
          "fg_pct",
          "three_pct",
          "game_score",
        ].map(average),
      ]}
    />
  );
}

const places = ["1st", "2nd", "3rd"];

/** One row for each record, however many of the session's games hold a place in it. */
function Records({ data, names }: Props) {
  if (data.records.length === 0)
    return <p className="text-quiet">None of the top three.</p>;
  const key = (r: SessionDetail["records"][number]) => `${r.kind}:${r.key}`;
  const rows = [...new Set(data.records.map(key))].map((k) =>
    data.records.filter((r) => key(r) === k),
  );
  return (
    <Table
      label="Records"
      rows={rows}
      rowKey={([r]) => `${r?.kind}${r?.key}`}
      columns={[
        {
          key: "record",
          label: "Record",
          cell: ([r]) => r && recordLabel(r.key),
        },
        {
          key: "hall",
          label: "Hall",
          cell: ([r]) => (r?.kind === "fame" ? "Fame" : "Shame"),
        },
        {
          key: "places",
          label: "Places",
          cell: (held) => (
            <ul className="flex flex-wrap items-center gap-x-6">
              {held.map((r) => (
                <li key={`${r.game_id}${r.player_id}`}>
                  <SquadLink to={`games/${r.game_id}`}>
                    {places[r.place - 1] ?? r.place}:{" "}
                    {recordValue(r.key, r.value)},{" "}
                    {playerName(names, r.player_id)}
                  </SquadLink>
                </li>
              ))}
            </ul>
          ),
        },
      ]}
    />
  );
}
