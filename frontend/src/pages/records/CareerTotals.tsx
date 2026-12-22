import { useReport, type Careers } from "../../api/analytics";
import { PlayerLink } from "../../components/analytics";
import { useDated } from "../../components/DateRange";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";
import { gamesLabel } from "../../components/WinRange";
import { metric } from "../../metrics";

type Row = Careers["items"][number];

/** What each player has added up so far, and how far the next round number is. */
export function CareerTotals() {
  const query = useReport<Careers>("careers");
  const dated = useDated(); // a milestone counts every game, not some dates
  return (
    <Section
      title="Running totals"
      note={
        dated
          ? "Only games in these dates. Choose all games to see the next milestones."
          : "Every counted game added up, and what is missing to the next milestone."
      }
      query={query}
    >
      {({ data, names }) => {
        const [first] = data.items;
        if (!first) return <p className="py-3 text-quiet">No games yet.</p>;
        return (
          <Table<Row>
            label="Running totals"
            rows={data.items}
            rowKey={(p) => p.player_id}
            columns={[
              {
                key: "player",
                label: "Player",
                cell: (p) => <PlayerLink names={names} id={p.player_id} />,
              },
              {
                key: "games",
                label: "Games",
                numeric: true,
                cell: (p) => p.games,
              },
              ...first.totals.map(({ key }, i): Column<Row> => ({
                key,
                label: metric(key).label,
                numeric: true,
                cell: (p) => {
                  const t = p.totals[i];
                  if (!t || t.total === null) return null;
                  return (
                    <span className="inline-block whitespace-nowrap">
                      <span className="text-section font-semibold tabular-nums">
                        {t.total}
                      </span>
                      {!dated && (
                        <span className="block text-note text-quiet">
                          {t.remaining} short of {t.next}
                        </span>
                      )}
                      {t.missing_games > 0 && (
                        <span className="block text-note text-quiet">
                          {gamesLabel(t.missing_games)} not recorded
                        </span>
                      )}
                    </span>
                  );
                },
              })),
            ]}
          />
        );
      }}
    </Section>
  );
}
