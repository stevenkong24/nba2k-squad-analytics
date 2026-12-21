import { useReport, type LogEntry } from "../../api/analytics";
import { played, SquadLink } from "../../components/analytics";
import { show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";

const pair = (made: number | null, attempted: number | null) =>
  made === null || attempted === null ? null : `${made}–${attempted}`;

/** Every game of a build with its box score, newest first. */
export function GameLog({ buildId }: { buildId: string }) {
  const query = useReport<{ items: LogEntry[] }>(`builds/${buildId}/games`);
  const columns: Column<LogEntry>[] = [
    {
      key: "played",
      label: "Played",
      cell: (e) => (
        <SquadLink to={`games/${e.game_id}`}>
          {played(e.played_at, e.added_at)}
        </SquadLink>
      ),
    },
    {
      key: "result",
      label: "Result",
      cell: (e) => (
        <span className="whitespace-nowrap tabular-nums">
          <strong className={e.won ? "text-win" : "text-loss"}>
            {e.won ? "W" : "L"}
          </strong>{" "}
          {e.scored}–{e.conceded}
          {e.ended_early && (
            <span className="text-note text-quiet"> ended early</span>
          )}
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
        ["PTS", "Points", "pts"],
        ["REB", "Rebounds", "reb"],
        ["AST", "Assists", "ast"],
        ["STL", "Steals", "stl"],
        ["BLK", "Blocks", "blk"],
        ["TOV", "Turnovers", "tov"],
        ["PF", "Fouls", "pf"],
      ] as const
    ).map(([label, title, key]): Column<LogEntry> => ({
      key,
      label,
      title,
      numeric: true,
      cell: (e) => e.line[key],
    })),
    {
      key: "fg",
      label: "FG",
      title: "Field goals made–attempted",
      numeric: true,
      cell: (e) => pair(e.line.fgm, e.line.fga),
    },
    {
      key: "3p",
      label: "3P",
      title: "Three-pointers made–attempted",
      numeric: true,
      cell: (e) => pair(e.line.tpm, e.line.tpa),
    },
    {
      key: "ft",
      label: "FT",
      title: "Free throws made–attempted",
      numeric: true,
      cell: (e) => pair(e.line.ftm, e.line.fta),
    },
    {
      key: "gmsc",
      label: "GmSc",
      title: "Game Score",
      numeric: true,
      cell: (e) =>
        e.game_score === null ? null : show(e.game_score, "number"),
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
      cell: (e) =>
        e.matchup_plus_minus === null
          ? null
          : `${e.matchup_plus_minus > 0 ? "+" : ""}${e.matchup_plus_minus}`.replace(
              "-",
              "−",
            ),
    },
  ];
  return (
    <Section
      title="Game log"
      note="Newest first. Guarded is assumed from positions unless somebody confirmed it, and plus/minus does not isolate one defender."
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
            columns={columns}
          />
        )
      }
    </Section>
  );
}
