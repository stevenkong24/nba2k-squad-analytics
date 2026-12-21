import {
  buildName,
  useReport,
  type Entry,
  type Names,
  type Ranked,
} from "../../api/analytics";
import { BuildLink } from "../../components/analytics";
import { show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";
import { metric, shootingColumns } from "../../metrics";

/** Per-game shooting of every build, like Basketball Reference. Same request as the performance table, so it is cached once. */
export function Shooting({
  keep,
}: {
  keep: (id: string, names: Names) => boolean;
}) {
  const query = useReport<Ranked>("builds", {
    metric: "win_rate",
    limit: "100",
  });
  const columns = (names: Names): Column<Entry>[] => [
    {
      key: "name",
      label: "Build",
      sort: "ascending",
      value: (e) => buildName(names, e.id),
      cell: (e) => <BuildLink names={names} id={e.id} />,
    },
    {
      key: "games",
      label: "G",
      title: "Games",
      numeric: true,
      sort: "descending",
      value: (e) => e.record.games,
      cell: (e) => e.record.games,
    },
    ...shootingColumns.map(([label, key]): Column<Entry> => ({
      key,
      label,
      title: metric(key).label,
      numeric: true,
      sort: "descending",
      value: (e) => e.metrics[key]?.value,
      cell: (e) => {
        const m = e.metrics[key];
        if (!m || m.value === null) return null;
        return (
          <span className="tabular-nums">
            {show(m.value, metric(key).format)}
            {m.sample_size !== e.record.games && (
              <span className="text-note text-quiet"> in {m.sample_size}</span>
            )}
          </span>
        );
      },
    })),
  ];
  return (
    <Section
      title="Shooting"
      note="Per game. Where a value rests on fewer games than G, because some were not recorded, it says in how many."
      query={query}
    >
      {({ data, names }) => {
        const rows = data.items.filter(
          (e) => e.record.games > 0 && keep(e.id, names),
        );
        return rows.length === 0 ? (
          <p className="py-3 text-quiet">No games yet.</p>
        ) : (
          <Table<Entry>
            label="Shooting by build"
            rows={rows}
            rowKey={(e) => e.id}
            columns={columns(names)}
          />
        );
      }}
    </Section>
  );
}
