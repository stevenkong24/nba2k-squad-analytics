import {
  playerName,
  useReport,
  type Consistency,
  type Names,
  type Spread,
} from "../../api/analytics";
import { PlayerLink } from "../../components/analytics";
import { Reliability, show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { gamesLabel } from "../../components/WinRange";

type Row = { id: string; spread: Spread };

const few = <span className="text-quiet">Too few games</span>;

/** Two numbers as a range. "to" stays readable when one is negative. */
const range = (from: number | null, to: number | null) =>
  from !== null && to !== null
    ? `${show(from, "number")} to ${show(to, "number")}`
    : null;

/** How much each player's games differ, for two players with the same average who are not alike. */
export function Steadiness() {
  const query = useReport<Consistency>("consistency");
  return (
    <Section
      title="Consistency"
      note="Half of a player's games lie in the middle half. A big game is 5 or more above their own median, a poor one 5 or more below it. Steady isn't the same as good, so nobody is ranked here."
      query={query}
    >
      {({ data, names }) =>
        data.items.length === 0 ? (
          <p className="py-3 text-quiet">No games yet.</p>
        ) : (
          <div className="grid grid-cols-1 gap-6">
            {(
              [
                ["Points", "points"],
                ["Game Score", "game_score"],
              ] as const
            ).map(([label, key]) => (
              <div key={key}>
                <h3 className="font-semibold">{label}</h3>
                <Spreads
                  label={`Consistency of ${label}`}
                  names={names}
                  rows={data.items
                    .map((i) => ({ id: i.player_id, spread: i[key] }))
                    .sort((a, b) =>
                      playerName(names, a.id).localeCompare(
                        playerName(names, b.id),
                      ),
                    )}
                />
              </div>
            ))}
          </div>
        )
      }
    </Section>
  );
}

function Spreads({
  label,
  names,
  rows,
}: {
  label: string;
  names: Names;
  rows: Row[];
}) {
  return (
    <Table<Row>
      label={label}
      rows={rows}
      rowKey={(r) => r.id}
      columns={[
        {
          key: "player",
          label: "Player",
          cell: (r) => <PlayerLink names={names} id={r.id} />,
        },
        {
          key: "median",
          label: "Median",
          numeric: true,
          cell: ({ spread: s }) =>
            s.median === null ? null : show(s.median, "number"),
        },
        {
          key: "middle",
          label: "Middle half",
          numeric: true,
          cell: ({ spread: s }) =>
            s.sample_size === 0
              ? null
              : (range(s.lower_quartile, s.upper_quartile) ?? few),
        },
        {
          key: "extremes",
          label: "Lowest to highest",
          numeric: true,
          cell: ({ spread: s }) => range(s.low, s.high),
        },
        ...(
          [
            ["big_games", "Big games"],
            ["poor_games", "Poor games"],
          ] as const
        ).map(([key, label]) => ({
          key,
          label,
          numeric: true,
          cell: ({ spread: s }: Row) =>
            s.sample_size === 0
              ? null
              : s[key] === null
                ? few
                : `${s[key]} of ${s.sample_size}`,
        })),
        {
          key: "evidence",
          label: "Evidence",
          cell: ({ spread: s }) => (
            <span className="whitespace-nowrap">
              {gamesLabel(s.sample_size)}, <Reliability tier={s.reliability} />
            </span>
          ),
        },
      ]}
    />
  );
}
