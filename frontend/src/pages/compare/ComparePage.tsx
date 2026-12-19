import { useOutletContext } from "react-router";

import {
  buildName,
  playerName,
  useReport,
  type Entry,
  type LineupEntry,
  type Names,
  type Place,
  type Ranked,
  type Report,
} from "../../api/analytics";
import type { Squad } from "../../api/client";
import {
  BuildLink,
  placeLabel,
  PlayerLink,
  SquadLink,
} from "../../components/analytics";
import { Button } from "../../components/Button";
import { MetricValue } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";
import {
  Adjusted,
  adjustedNote,
  gamesLabel,
  WinRange,
  wins,
  WinScale,
} from "../../components/WinRange";
import { metric, playerMetrics, teamMetrics } from "../../metrics";
import { useUrlState } from "../../urlState";
import { edition, useAttributes, useBuilds } from "../builds/queries";

type Item = Entry & { members?: Place[] };
type Kind = "player" | "build" | "lineup";

const kinds: { value: Kind; label: string }[] = [
  { value: "player", label: "Players" },
  { value: "build", label: "Builds" },
  { value: "lineup", label: "Lineups" },
];
const most = 4;

const nameOf = (
  kind: Kind,
  names: Names,
  item: { id: string } & Partial<Item>,
) =>
  kind === "player"
    ? playerName(names, item.id)
    : kind === "build"
      ? `${buildName(names, item.id)} (${playerName(names, names.builds[item.id]?.player_id ?? "")})`
      : (item.members ?? []).map((m) => placeLabel(names, m)).join(", ");

/** The best value of a metric, or null when that cannot be said: every side needs enough games. */
export function best(items: Entry[], key: string) {
  const { better } = metric(key);
  const values = items.flatMap((e) => {
    const m = e.metrics[key];
    return m && m.value !== null && m.reliability !== "insufficient"
      ? m.value
      : [];
  });
  if (!better || values.length < items.length || new Set(values).size < 2)
    return null;
  return better === "higher" ? Math.max(...values) : Math.min(...values);
}

/** How a member of one lineup differs from the same person in the others. */
export function differs(m: Place, others: Place[][]) {
  const twins = others.map((l) => l.find((o) => o.player_id === m.player_id));
  if (twins.some((t) => !t)) return "Not in every lineup";
  return (
    [
      twins.some((t) => t?.build_id !== m.build_id) && "Other build",
      twins.some((t) => t?.position !== m.position) && "Other position",
    ]
      .filter(Boolean)
      .join(", ") || null
  );
}

export function ComparePage() {
  const [params, set] = useUrlState();
  const kind =
    kinds.find((k) => k.value === params.get("type"))?.value ?? "player";
  const ids = (params.get("ids") ?? "").split(",").filter(Boolean);
  const choices = useReport<Ranked<Item>>(`${kind}s`, { limit: "100" });
  const report = useReport<{ items: Item[] }>(
    "compare",
    { type: kind, ids: ids.join(",") },
    ids.length >= 2,
  );
  const choose = (next: string[]) => set({ ids: next.join(",") });
  return (
    <div className="grid grid-cols-1 gap-6 py-6">
      <title>Compare – NBA 2K Squad Analytics</title>
      <h1 className="text-title">Compare</h1>
      <Section title="What to compare" query={choices}>
        {({ data, names }) => {
          const label = (id: string) => {
            const item =
              data.items.find((i) => i.id === id) ??
              report.data?.data.items.find((i) => i.id === id);
            return nameOf(kind, names, item ?? { id }) || "Lineup";
          };
          return (
            <div className="flex flex-wrap items-end gap-3">
              <label>
                <span className="block text-note text-quiet">Kind</span>
                <select
                  value={kind}
                  onChange={(e) => set({ type: e.target.value, ids: "" })}
                  className="min-h-11 rounded-control border border-control bg-panel px-3"
                >
                  {kinds.map((k) => (
                    <option key={k.value} value={k.value}>
                      {k.label}
                    </option>
                  ))}
                </select>
              </label>
              {ids.map((id) => (
                <Button
                  key={id}
                  className="max-w-full truncate"
                  aria-label={`Remove ${label(id)}`}
                  onClick={() => choose(ids.filter((i) => i !== id))}
                >
                  {label(id)} <span aria-hidden="true">×</span>
                </Button>
              ))}
              {ids.length < most && (
                <label className="min-w-0">
                  <span className="block text-note text-quiet">Add</span>
                  <select
                    value=""
                    onChange={(e) => choose([...ids, e.target.value])}
                    className="min-h-11 max-w-full rounded-control border border-control bg-panel px-3"
                  >
                    <option value="">Choose one</option>
                    {data.items
                      .filter((i) => !ids.includes(i.id))
                      .map((i) => (
                        <option key={i.id} value={i.id}>
                          {nameOf(kind, names, i)}, {gamesLabel(i.record.games)}
                        </option>
                      ))}
                  </select>
                </label>
              )}
            </div>
          );
        }}
      </Section>
      {ids.length < 2 ? (
        <p className="border-t border-line py-6 text-quiet">
          Choose two to four to see them side by side.
        </p>
      ) : (
        <Section title="Side by side" note={adjustedNote} query={report}>
          {(r) => <SideBySide kind={kind} report={r} />}
        </Section>
      )}
    </div>
  );
}

function SideBySide({
  kind,
  report: { data, names },
}: {
  kind: Kind;
  report: Report<{ items: Item[] }>;
}) {
  const items = data.items;
  type Row = { key: string; label: string; cell: (i: Item) => React.ReactNode };
  const keys = kind === "lineup" ? teamMetrics : playerMetrics;
  const rows: Row[] = [
    { key: "record", label: "Won–lost", cell: (i) => wins(i.record) },
    {
      key: "adjusted",
      label: "Adjusted win rate",
      cell: (i) => (
        <span className="inline-block w-full">
          <Adjusted record={i.record} />
          <WinScale />
          <WinRange record={i.record} />
        </span>
      ),
    },
    {
      key: "win_rate",
      label: "Win rate",
      cell: (i) => <MetricValue metric={i.record.win_rate} format="percent" />,
    },
    ...keys.map((key): Row => {
      const top = best(items, key);
      return {
        key,
        label: metric(key).label,
        cell: (i) => {
          const m = i.metrics[key];
          return (
            m && (
              <>
                <MetricValue metric={m} format={metric(key).format} />
                {top !== null && m.value === top && (
                  <span className="block text-note font-semibold text-accent">
                    Best
                  </span>
                )}
              </>
            )
          );
        },
      };
    }),
  ];
  const columns: Column<Row>[] = [
    { key: "metric", label: "", cell: (r) => r.label },
    ...items.map((i, n) => ({
      key: i.id,
      label: kind === "lineup" ? `Lineup ${n + 1}` : nameOf(kind, names, i),
      cell: (r: Row) => r.cell(i),
    })),
  ];
  return (
    <div className="grid grid-cols-1 gap-6">
      {kind === "lineup" && (
        <Members items={items as LineupEntry[]} names={names} />
      )}
      <Table
        label="Comparison"
        rows={rows}
        rowKey={(r) => r.key}
        columns={columns}
      />
      <p className="max-w-prose text-note text-quiet">
        "Best" appears only when everyone has at least 5 games with that number,
        and only where more or less is clearly better.
      </p>
      {kind === "build" && <AttributeTable items={items} names={names} />}
      {kind !== "lineup" && (
        <p>
          {items.map((i) =>
            kind === "player" ? (
              <span key={i.id} className="mr-4">
                <PlayerLink names={names} id={i.id} />
              </span>
            ) : (
              <span key={i.id} className="mr-4">
                <BuildLink names={names} id={i.id} />
              </span>
            ),
          )}
        </p>
      )}
    </div>
  );
}

function Members({ items, names }: { items: LineupEntry[]; names: Names }) {
  return (
    <div className="grid gap-x-8 gap-y-4 sm:grid-cols-2 lg:grid-cols-4">
      {items.map((l, n) => (
        <div key={l.id}>
          <h3>
            <SquadLink to={`lineups/${l.id}`}>Lineup {n + 1}</SquadLink>
          </h3>
          <ul>
            {l.members.map((m) => {
              const difference = differs(
                m,
                items.filter((o) => o !== l).map((o) => o.members),
              );
              return (
                <li key={m.player_id} className="border-t border-line py-1.5">
                  {placeLabel(names, m)}
                  {difference && (
                    <span className="block text-note font-semibold text-accent">
                      {difference}
                    </span>
                  )}
                </li>
              );
            })}
          </ul>
        </div>
      ))}
    </div>
  );
}

function AttributeTable({ items, names }: { items: Item[]; names: Names }) {
  const squad = useOutletContext<Squad>();
  const attributes = useAttributes(edition);
  const builds = useBuilds(squad.id);
  return (
    <Section title="Attributes" query={attributes}>
      {(list) => (
        <Table
          label="Attributes"
          rows={list.items}
          rowKey={(a) => a.key}
          columns={[
            { key: "attribute", label: "Attribute", cell: (a) => a.label },
            ...items.map((i) => ({
              key: i.id,
              label: nameOf("build", names, i),
              numeric: true,
              cell: (a: { key: string }) =>
                builds.data?.find((b) => b.id === i.id)?.attributes[a.key],
            })),
          ]}
        />
      )}
    </Section>
  );
}
