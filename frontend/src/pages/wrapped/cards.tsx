import type { ReactNode } from "react";

import {
  buildName,
  playerName,
  type GameLine,
  type GameResult,
  type Names,
  type Title,
  type Wrapped,
} from "../../api/analytics";
import { courtMembers, GameLinks, SquadLink } from "../../components/analytics";
import { Court } from "../../components/Court";
import { show } from "../../components/MetricValue";
import { gamesLabel } from "../../components/Record";
import { metric } from "../../metrics";
import { AwardList } from "../records/Awards";
import { recordLabel, recordValue } from "../records/RecordsPage";
import { sessionTitle } from "../sessions/parts";
import type { Card } from "./Story";

type Squad = Wrapped["squad"];
type Player = Wrapped["players"][number];

const count = (n: number, one: string, many = `${one}s`) =>
  `${n} ${n === 1 ? one : many}`;
const record = (r: { games: number; wins: number }) =>
  `${r.wins}–${r.games - r.wins}`;
const some = (...cards: (Card | false | null | undefined)[]) =>
  cards.filter((c) => c !== false && c != null);

const titles: Record<string, { name: string; what: string }> = {
  points: { name: "The Bucket", what: "points" },
  three_made: { name: "Sniper", what: "threes" },
  assists: { name: "Floor General", what: "assists" },
  rebounds: { name: "Glass Cleaner", what: "rebounds" },
  steals: { name: "Pickpocket", what: "steals" },
  blocks: { name: "The Wall", what: "blocks" },
  turnovers: { name: "Steady Hand", what: "turnovers" },
  glue: { name: "The Glue", what: "games" },
};
const titleName = (t: Title) => titles[t.key]?.name ?? t.key;
const titleReason = (t: Title) =>
  t.key === "glue"
    ? `There for ${gamesLabel(t.value)}, holding it all together.`
    : `${t.key === "turnovers" ? "Only " : ""}${show(t.value, "number")} ${titles[t.key]?.what ?? ""} a game. The squad's players average ${show(t.average, "number")}.`;

/** Up to three games, and how many more share the place. */
function Games({ games }: { games: GameResult[] }) {
  return (
    <div>
      <GameLinks games={games.slice(0, 3)} />
      {games.length > 3 && (
        <p className="text-quiet">and {games.length - 3} more</p>
      )}
    </div>
  );
}

/** A score, or only the margin when several games share it. */
const scoreOf = (games: GameResult[]) => {
  const [first] = games;
  if (!first) return "";
  return games.length === 1
    ? `${first.scored}–${first.conceded}`
    : `${first.margin > 0 ? "+" : "−"}${Math.abs(first.margin)}`;
};

const bars = ["bg-series-1", "bg-series-2", "bg-series-3", "bg-series-4"];

function PointBars({ squad, names }: { squad: Squad; names: Names }) {
  const most = squad.points[0]?.total || 1;
  return (
    <ul className="grid gap-3">
      {squad.points.map((p, i) => (
        <li key={p.player_id}>
          <span className="flex justify-between gap-4">
            <span>{playerName(names, p.player_id)}</span>
            <span className="font-semibold tabular-nums">
              {p.missing_games > 0 && "at least "}
              {p.total}
            </span>
          </span>
          <span
            aria-hidden="true"
            className={`mt-1 block h-2 rounded-mark ${bars[i % bars.length]}`}
            style={{ width: `${(100 * p.total) / most}%` }}
          />
        </li>
      ))}
    </ul>
  );
}

export function squadCards(
  { squad, players, undated_games }: Wrapped,
  names: Names,
): Card[] {
  const [evening] = squad.best_sessions;
  const [comeback] = squad.comebacks;
  const [lineup] = squad.lineups;
  return some(
    {
      title: "You played",
      figure: gamesLabel(squad.games),
      body: (
        <>
          <p>
            Over {count(squad.sessions, "evening")}. You won {squad.wins} and
            lost {squad.losses}.
          </p>
          {undated_games > 0 && (
            <p className="text-body text-quiet">
              {gamesLabel(undated_games)} without a date{" "}
              {undated_games === 1 ? "is" : "are"} left out, because nobody
              knows the season.
            </p>
          )}
        </>
      ),
    },
    squad.total_points !== null && {
      title: "Points you scored together",
      figure: String(squad.total_points),
      body: <PointBars squad={squad} names={names} />,
    },
    squad.biggest_win.length > 0 && {
      title: "Your biggest win",
      figure: scoreOf(squad.biggest_win),
      result: "win",
      body: <Games games={squad.biggest_win} />,
    },
    squad.heaviest_loss.length > 0 && {
      title: "The one that hurt most",
      figure: scoreOf(squad.heaviest_loss),
      result: "loss",
      body: <Games games={squad.heaviest_loss} />,
    },
    comeback && {
      title: "Your biggest comeback",
      figure: `${comeback.deficit} down`,
      body: (
        <>
          <p>
            Behind by {comeback.deficit} after{" "}
            {comeback.after === 1
              ? "the first quarter"
              : comeback.after === 2
                ? "the first half"
                : "three quarters"}
            , and you still won.
          </p>
          <Games games={squad.comebacks} />
        </>
      ),
    },
    evening && {
      title: "Your best evening",
      figure: record(evening),
      result: "win",
      body: (
        <ul>
          {squad.best_sessions.slice(0, 3).map((s) => (
            <li key={s.id}>
              <SquadLink to={`sessions/${s.id}`}>{sessionTitle(s)}</SquadLink>
            </li>
          ))}
        </ul>
      ),
    },
    lineup && {
      title: "Your signature lineup",
      figure: record(lineup),
      body: (
        <>
          <p>
            <SquadLink to={`lineups/${lineup.id}`}>
              Played together {count(lineup.games, "time")}
            </SquadLink>
          </p>
          <div className="max-w-md text-body">
            <Court members={courtMembers(lineup, names)} />
          </div>
        </>
      ),
    },
    squad.awards.length > 0 && {
      title: "Season awards",
      figure:
        [
          ...new Set(
            squad.awards
              .find((a) => a.key === "player")
              ?.winners.map((w) => playerName(names, w.player_id)),
          ),
        ].join(" & ") || "Honours",
      body: (
        <div className="text-body">
          <AwardList awards={squad.awards} names={names} />
        </div>
      ),
    },
    players.length > 0 && {
      title: "And each of you has a story",
      figure: "Your turn",
      body: (
        <ul className="grid gap-3">
          {players.map((p) => (
            <li key={p.player_id} className="border-t border-line pt-1">
              <SquadLink to={`wrapped/${p.player_id}`}>
                {playerName(names, p.player_id)}
                {p.title && `, ${titleName(p.title)}`}
              </SquadLink>
              {p.title && (
                <p className="text-body text-quiet">{titleReason(p.title)}</p>
              )}
            </li>
          ))}
        </ul>
      ),
    },
  );
}

/** One game's box score in a sentence. A Game Score exists only when every count was recorded. */
function BoxLine({ line, children }: { line: GameLine; children?: ReactNode }) {
  const { reb, ast, stl, blk, tov, fgm, fga } = line.line;
  return (
    <>
      <p>
        {count(reb ?? 0, "rebound")}, {count(ast ?? 0, "assist")},{" "}
        {count(stl ?? 0, "steal")}, {count(blk ?? 0, "block")} and{" "}
        {count(tov ?? 0, "turnover")}, with {fgm} of {fga} shots made.
      </p>
      {children}
      <GameLinks games={[line]} />
    </>
  );
}

const averages = [
  "points",
  "rebounds",
  "assists",
  "fg_pct",
  "three_pct",
  "game_score",
];

export function playerCards(p: Player, names: Names): Card[] {
  const [best] = p.best;
  const [worst] = p.worst;
  const [build] = p.builds;
  const total = (key: string) => p.totals.find((t) => t.key === key);
  const totals = [
    ["points", "point"],
    ["rebounds", "rebound"],
    ["assists", "assist"],
  ].flatMap(([key = "", one = ""]) => {
    const t = total(key);
    return t && t.total !== null
      ? [`${t.missing_games > 0 ? "at least " : ""}${count(t.total, one)}`]
      : [];
  });
  const known = averages.flatMap((key) => {
    const value = p.averages[key]?.value ?? null;
    return value === null ? [] : [{ key, value }];
  });
  const [lead, ...others] = known;
  const shared = (lines: GameLine[]) =>
    lines.length > 1 && (
      <p className="text-body text-quiet">
        {count(lines.length - 1, "other game")} had the same Game Score.
      </p>
    );
  return some(
    {
      title: "Your record",
      figure: record(p),
      body: (
        <>
          <p>In {gamesLabel(p.games)}.</p>
          {totals.length > 0 && (
            <ul>
              {totals.map((t) => (
                <li key={t} className="first-letter:uppercase">
                  {t}
                </li>
              ))}
            </ul>
          )}
        </>
      ),
    },
    best && {
      title: "Your best game",
      figure: count(best.line.pts ?? 0, "point"),
      body: (
        <BoxLine line={best}>
          <p>
            Your highest Game Score of the season:{" "}
            {show(best.game_score ?? 0, "number")}.
          </p>
          {shared(p.best)}
        </BoxLine>
      ),
    },
    build && {
      title:
        p.builds.length > 1 ? "Your signature builds" : "Your signature build",
      figure: p.builds.map((b) => buildName(names, b.build_id)).join(" & "),
      body: (
        <ul>
          {p.builds.map((b) => (
            <li key={b.build_id}>
              <SquadLink to={`builds/${b.build_id}`}>
                {buildName(names, b.build_id)}
              </SquadLink>
              : {gamesLabel(b.games)}, {record(b)}
            </li>
          ))}
        </ul>
      ),
    },
    lead && {
      title: "Your average game",
      figure:
        `${show(lead.value, metric(lead.key).format)} ${lead.key === "points" ? "points" : ""}`.trim(),
      body: (
        <dl className="grid grid-cols-2 gap-x-6 gap-y-3">
          {(lead.key === "points" ? others : known).map(({ key, value }) => (
            <div key={key} className="border-t border-line pt-1">
              <dt className="text-note text-quiet">{metric(key).label}</dt>
              <dd className="font-semibold tabular-nums">
                {show(value, metric(key).format)}
              </dd>
            </div>
          ))}
        </dl>
      ),
    },
    p.records.length > 0 && {
      title: "First places you hold in the squad",
      figure: count(p.records.length, "record"),
      body: (
        <ul className="grid gap-x-6 sm:grid-cols-2">
          {p.records.map((r) => (
            <li key={r.key} className="border-t border-line py-1">
              {recordLabel(r.key)}:{" "}
              <strong className="tabular-nums">
                {recordValue(r.key, r.value)}
              </strong>
              {r.shared && <span className="text-quiet"> (shared)</span>}
            </li>
          ))}
        </ul>
      ),
    },
    worst && {
      title: "One to forget",
      figure: count(worst.line.pts ?? 0, "point"),
      body: (
        <BoxLine line={worst}>
          <p>Everybody has one. It counts all the same.</p>
          {shared(p.worst)}
        </BoxLine>
      ),
    },
    p.title && {
      title: "This season you were",
      figure: titleName(p.title),
      body: <p>{titleReason(p.title)}</p>,
    },
  );
}
