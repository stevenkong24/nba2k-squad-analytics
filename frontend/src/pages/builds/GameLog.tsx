import { useReport, type LogEntry } from "../../api/analytics";
import { played, SquadLink } from "../../components/analytics";
import { LeftEarlyMark } from "../../components/LeftEarly";
import { show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";

const pair = (made: number | null, attempted: number | null) =>
  made === null || attempted === null ? null : `${made}–${attempted}`;

export const signed = (v: number | null) =>
  v === null ? null : `${v > 0 ? "+" : ""}${v}`.replace("-", "−");

/** The columns of a box-score line, each sortable in the browser. Missing values sort last. */
export const logColumns: Column<LogEntry>[] = [
  {
    key: "played",
    label: "Played",
    sort: "descending",
    value: (e) => Date.parse(e.played_at ?? e.added_at),
    cell: (e) => (
      <SquadLink to={`games/${e.game_id}`}>
        {played(e.played_at, e.added_at)}
      </SquadLink>
    ),
  },
  {
    key: "result",
    label: "Result",
    title: "Result, sorted by margin",
    sort: "descending",
    value: (e) => e.margin,
    cell: (e) => (
      <span className="whitespace-nowrap tabular-nums">
        <strong className={e.won ? "text-win" : "text-loss"}>
          {e.won ? "W" : "L"}
        </strong>{" "}
        {e.scored}–{e.conceded}
        {e.ended_early && (
          <span className="text-note text-quiet"> ended early</span>
        )}
        <LeftEarlyMark reason={e.left_early} />
      </span>
    ),
  },
  {
    key: "pos",
    label: "Pos",
    title: "Position played",
    cell: (e) => e.position_played,
  },
  ...(
    [
      ["PTS", "Points", "pts", "descending"],
      ["REB", "Rebounds", "reb", "descending"],
      ["AST", "Assists", "ast", "descending"],
      ["STL", "Steals", "stl", "descending"],
      ["BLK", "Blocks", "blk", "descending"],
      ["TOV", "Turnovers", "tov", "ascending"],
      ["PF", "Fouls", "pf", "ascending"],
    ] as const
  ).map(([label, title, key, sort]): Column<LogEntry> => ({
    key,
    label,
    title,
    numeric: true,
    sort,
    value: (e) => e.line[key],
    cell: (e) => e.line[key],
  })),
  ...(
    [
      ["fg", "FG", "Field goals made–attempted", "fgm", "fga"],
      ["3p", "3P", "Three-pointers made–attempted", "tpm", "tpa"],
      ["ft", "FT", "Free throws made–attempted", "ftm", "fta"],
    ] as const
  ).map(([key, label, title, made, attempted]): Column<LogEntry> => ({
    key,
    label,
    title: `${title}, sorted by made`,
    numeric: true,
    sort: "descending",
    value: (e) => e.line[made],
    cell: (e) => {
      const text = pair(e.line[made], e.line[attempted]);
      return text && <span className="whitespace-nowrap">{text}</span>;
    },
  })),
  {
    key: "gmsc",
    label: "GmSc",
    title: "Game Score",
    numeric: true,
    sort: "descending",
    value: (e) => e.game_score,
    cell: (e) => (e.game_score === null ? null : show(e.game_score, "number")),
  },
  {
    key: "matchup",
    label: "Guarded",
    cell: (e) =>
      e.opponent ? (
        <span className="whitespace-nowrap">
          {e.opponent_position ?? "Position not recorded"}:{" "}
          {e.opponent.pts ?? "?"} pts,{" "}
          {pair(e.opponent.fgm, e.opponent.fga) ?? "?"} FG
          <span className="text-note text-quiet"> {e.matchup}</span>
        </span>
      ) : (
        <span className="text-quiet">Unavailable</span>
      ),
  },
  {
    key: "plus_minus",
    label: "+/−",
    title:
      "Matchup plus/minus: points scored minus points by the player guarded",
    numeric: true,
    sort: "descending",
    value: (e) => e.matchup_plus_minus,
    cell: (e) => signed(e.matchup_plus_minus),
  },
];

const count = (
  key: string,
  label: string,
  title: string,
  get: (e: LogEntry) => number | null,
  percent = false,
): Column<LogEntry> => ({
  key,
  label,
  title,
  numeric: true,
  sort: "descending",
  value: get,
  cell: (e) => {
    const v = get(e);
    return v === null || !percent ? v : show(v, "percent");
  },
});

/** Made, attempted and percentage for threes, twos and free throws. */
const splitColumns: Column<LogEntry>[] = [
  count("3pm", "3PM", "Three-pointers made", (e) => e.line.tpm),
  count("3pa", "3PA", "Three-pointers attempted", (e) => e.line.tpa),
  count("3pct", "3P%", "Three-point percentage", (e) => e.three_pct, true),
  count("2pm", "2PM", "Two-pointers made", (e) => e.two_pm),
  count("2pa", "2PA", "Two-pointers attempted", (e) => e.two_pa),
  count("2pct", "2P%", "Two-point percentage", (e) => e.two_pct, true),
  count("ftm", "FTM", "Free throws made", (e) => e.line.ftm),
  count("fta", "FTA", "Free throws attempted", (e) => e.line.fta),
  count("ftpct", "FT%", "Free-throw percentage", (e) => e.ft_pct, true),
];

/** The build log: the 3P and FT pairs give way to the full splits after FG. */
const buildLogColumns = logColumns.flatMap((c) =>
  c.key === "fg"
    ? [c, ...splitColumns]
    : c.key === "3p" || c.key === "ft"
      ? []
      : [c],
);

/** Every game of a build with its box score, newest first. */
export function GameLog({ buildId }: { buildId: string }) {
  const query = useReport<{ items: LogEntry[] }>(`builds/${buildId}/games`);
  return (
    <Section
      title="Game log"
      note="Newest first; click a column to sort. Guarded is assumed from positions unless somebody confirmed it, and plus/minus does not isolate one defender."
      query={query}
    >
      {({ data }) =>
        data.items.length === 0 ? (
          <p className="py-3 text-quiet">No games with this build yet.</p>
        ) : (
          <Table<LogEntry>
            label="Game log"
            rows={data.items}
            rowKey={(e) => e.game_id}
            columns={buildLogColumns}
          />
        )
      }
    </Section>
  );
}
