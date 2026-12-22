import { useReport, type Balance, type Summary } from "../../api/analytics";
import { recordColumns } from "../../components/analytics";
import { MetricValue, show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { gamesLabel } from "../../components/Record";

type Row = { label: string; summary: Summary };

/** Whether the squad does better when the points are spread out. */
export function ScoringBalance() {
  const query = useReport<Balance>("balance");
  return (
    <Section
      title="Scoring balance"
      note={`A game is top-heavy when one of you scored ${show(query.data?.data.limit ?? 0.4, "percent")} or more of your four players' points. An even share is 25%.`}
      query={query}
    >
      {({ data }) => (
        <>
          {data.balanced.record.games + data.top_heavy.record.games === 0 ? (
            <p className="py-3 text-quiet">
              No games with the points of all four of you yet.
            </p>
          ) : (
            <Table<Row>
              label="Results by scoring balance"
              rows={[
                { label: "Balanced", summary: data.balanced },
                { label: "Top-heavy", summary: data.top_heavy },
              ]}
              rowKey={(r) => r.label}
              columns={[
                { key: "scoring", label: "Scoring", cell: (r) => r.label },
                {
                  key: "margin",
                  label: "Margin",
                  numeric: true,
                  cell: ({ summary: { metrics, record } }) =>
                    metrics.margin && (
                      <MetricValue
                        games={record.games}
                        metric={metrics.margin}
                        format="signed"
                      />
                    ),
                },
                ...recordColumns<Row>((r) => r.summary.record),
              ]}
            />
          )}
          {data.left_out_games > 0 && (
            <p className="mt-2 text-note text-quiet">
              Left out: {gamesLabel(data.left_out_games)} without all four of
              you or somebody's points.
            </p>
          )}
        </>
      )}
    </Section>
  );
}
