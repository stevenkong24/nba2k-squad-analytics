import type { UseQueryResult } from "@tanstack/react-query";

import {
  buildName,
  playerName,
  useReport,
  type Careers,
  type GameLine,
  type Lines,
  type Names,
  type Report,
} from "../../api/analytics";
import { PlayerLink, played, SquadLink } from "../../components/analytics";
import { useDated } from "../../components/DateRange";
import { leftEarlyLabels } from "../../components/LeftEarly";
import { show } from "../../components/MetricValue";
import { gamesLabel } from "../../components/Record";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";
import { metric } from "../../metrics";
import { signed } from "../builds/GameLog";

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

const titles = { fame: "Hall of fame", shame: "Hall of shame" };

type Row = Lines["records"][number];

/** The three best or worst games for each statistic, with every tie. */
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
      label={`${titles[kind]}, top three`}
      rows={rows}
      rowKey={(r) => r.key}
      columns={columns}
    />
  );
}

/** One line for each record: who holds it, and who came next. */
function Holders({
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
  const exits =
    kind === "shame" ? data.exits.filter((e) => e.holders.length > 0) : [];
  if (rows.length + exits.length === 0)
    return <p className="py-3 text-quiet">No complete box scores yet.</p>;
  return (
    <>
      <div role="region" aria-label={titles[kind]}>
        <ul>
          {rows.map((r) => {
            const held = r.entries.filter((e) => e.place === 1);
            const [first, ...tied] = held;
            if (!first) return null;
            const others = new Set(
              tied
                .filter((e) => e.player_id !== first.player_id)
                .map((e) => playerName(names, e.player_id)),
            );
            const holder = (e: typeof first) => {
              const line = lines.get(`${e.game_id}:${e.player_id}`);
              return (
                <p
                  key={`${e.game_id}:${e.player_id}`}
                  className="flex flex-wrap items-center gap-x-3"
                >
                  <PlayerLink names={names} id={e.player_id} />
                  <SquadLink to={`games/${e.game_id}`}>
                    {line ? played(line.played_at, line.added_at) : "The game"}
                  </SquadLink>
                  <span className="text-note text-quiet">
                    {buildName(names, e.build_id)}
                  </span>
                </p>
              );
            };
            const next = [2, 3].flatMap((place) => {
              const entries = r.entries.filter((e) => e.place === place);
              const [first] = entries;
              const who = new Set(
                entries.map((e) => playerName(names, e.player_id)),
              );
              return first
                ? `${recordValue(r.key, first.value)} by ${[...who].join(" and ")}`
                : [];
            });
            return (
              <li
                key={r.key}
                className="grid grid-cols-[7rem_minmax(0,1fr)] gap-x-4 border-t border-line py-1.5"
              >
                <div>
                  <p className="text-note leading-tight font-semibold">
                    {recordLabel(r.key)}
                  </p>
                  <p className="figure text-title">
                    {recordValue(r.key, first.value)}
                  </p>
                </div>
                <div>
                  {holder(first)}
                  {tied.length > 0 && (
                    <details>
                      <summary className="min-h-6 cursor-pointer text-note text-quiet hover:text-ink">
                        and {tied.length} more{" "}
                        {tied.length === 1 ? "game" : "games"}
                        {others.size > 0 &&
                          `, shared with ${[...others].join(" and ")}`}
                      </summary>
                      {tied.map(holder)}
                    </details>
                  )}
                  {next.length > 0 && (
                    <p className="text-note text-quiet">
                      Then {next.join(", ")}
                    </p>
                  )}
                </div>
              </li>
            );
          })}
          {exits.map((e) => (
            <ExitRow key={e.reason} exit={e} names={names} lines={lines} />
          ))}
        </ul>
      </div>
      <details>
        <summary className="inline-flex min-h-11 cursor-pointer items-center text-accent underline underline-offset-4">
          Show the top three
        </summary>
        <Hall data={data} names={names} lines={lines} kind={kind} />
      </details>
    </>
  );
}

/** Who graded out or fouled out most often, with each of those games, and who came next. */
function ExitRow({
  exit,
  names,
  lines,
}: {
  exit: Lines["exits"][number];
  names: Names;
  lines: Map<string, GameLine>;
}) {
  const first = exit.holders.filter((h) => h.place === 1);
  const next = exit.holders.filter((h) => h.place > 1);
  const count = first[0]?.count ?? 0;
  return (
    <li className="grid grid-cols-[7rem_minmax(0,1fr)] gap-x-4 border-t border-line py-1.5">
      <div>
        <p className="text-note leading-tight font-semibold">
          {leftEarlyLabels[exit.reason]} most often
        </p>
        <p className="figure text-title">
          {count}{" "}
          <span className="text-note">{count === 1 ? "time" : "times"}</span>
        </p>
      </div>
      <div>
        {first.map((h) => (
          <p key={h.player_id} className="flex flex-wrap items-center gap-x-3">
            <PlayerLink names={names} id={h.player_id} />
            {h.game_ids.map((game) => {
              const line = lines.get(`${game}:${h.player_id}`);
              return (
                <SquadLink key={game} to={`games/${game}`}>
                  {line ? played(line.played_at, line.added_at) : "The game"}
                </SquadLink>
              );
            })}
          </p>
        ))}
        {next.length > 0 && (
          <p className="text-note text-quiet">
            Then{" "}
            {next
              .map((h) => `${h.count} by ${playerName(names, h.player_id)}`)
              .join(", ")}
          </p>
        )}
      </div>
    </li>
  );
}

/** For each player the milestone with the smallest part still missing. */
function NextMilestones() {
  const query = useReport<Careers>("careers");
  return (
    <Section title="Next milestones" query={query}>
      {({ data, names }) => {
        const next = data.items.flatMap((p) => {
          const [closest] = p.totals
            .filter((t) => t.total)
            .toSorted((a, b) => a.remaining / a.next - b.remaining / b.next);
          return closest ? { ...closest, player: p.player_id } : [];
        });
        if (next.length === 0)
          return <p className="py-3 text-quiet">No games yet.</p>;
        return (
          <>
            <ul
              aria-label="Next milestones"
              className="grid grid-cols-2 gap-x-6 gap-y-3 lg:grid-cols-4"
            >
              {next.map((t) => (
                <li key={t.player} className="border-t border-line pt-1">
                  <PlayerLink names={names} id={t.player} />
                  <p className="figure text-section sm:text-title">
                    {t.remaining} short of {t.next}
                  </p>
                  <p className="text-note text-quiet">
                    {metric(t.key).label}, {t.total} so far
                    {t.missing_games > 0 &&
                      `, ${gamesLabel(t.missing_games)} not recorded`}
                  </p>
                </li>
              ))}
            </ul>
            <SquadLink to="records?view=milestones">All totals</SquadLink>
          </>
        );
      }}
    </Section>
  );
}

export function RecordBook({
  query,
}: {
  query: UseQueryResult<Report<Lines>>;
}) {
  const dated = useDated(); // a milestone counts every game, not some dates
  const hall = (kind: "fame" | "shame", note: string) => (
    <Section title={titles[kind]} note={note} query={query}>
      {({ data, names }) => (
        <Holders
          data={data}
          names={names}
          kind={kind}
          lines={
            new Map(data.items.map((l) => [`${l.game_id}:${l.player_id}`, l]))
          }
        />
      )}
    </Section>
  );
  return (
    <>
      {!dated && <NextMilestones />}
      <div className="grid grid-cols-1 gap-x-12 gap-y-9 xl:grid-cols-2">
        {hall(
          "fame",
          "The best single game for each statistic. A game with a value not recorded is left out of that record.",
        )}
        {hall(
          "shame",
          "The lowest Game Score, field goal % and matchup plus/minus, the most turnovers, fouls and missed shots, and who graded out or fouled out most often.",
        )}
      </div>
    </>
  );
}
