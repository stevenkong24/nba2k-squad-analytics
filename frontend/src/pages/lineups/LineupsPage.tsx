import { Rank } from "../players/parts";
import { useState } from "react";
import { useOutletContext } from "react-router";

import {
  useReport,
  type LineupEntry,
  type Names,
  type Ranked,
} from "../../api/analytics";
import type { Squad } from "../../api/client";
import {
  metricFilter,
  placeLabel,
  recordColumns,
  SquadLink,
  useMetric,
} from "../../components/analytics";
import { LinkButton } from "../../components/Button";
import { Filters } from "../../components/Filters";
import { MetricValue } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";
import { orderNote } from "../../components/Record";
import { metric, teamMetrics } from "../../metrics";
import { useUrlState } from "../../urlState";
import { useBuilds, useMembers } from "../builds/queries";
import { positions } from "../import/gameDraft";

const shown = 100; // shortcut: no paging, filters narrow the list; add it when somebody needs the rest
const most = 4; // lineups in one comparison
const rankable = ["win_rate", ...teamMetrics];

export function LineupsPage() {
  const squad = useOutletContext<Squad>();
  const [params] = useUrlState();
  const members = useMembers(squad.id);
  const builds = useBuilds(squad.id);
  const [picked, setPicked] = useState<string[]>([]);
  const get = (name: string) => params.get(name) ?? "";
  const size = get("size") || "4";
  const group = get("group");
  const combined = group === "build" || group === "position";
  const name = useMetric(rankable);
  const query = useReport<Ranked<LineupEntry>>(
    combined ? "combinations" : "lineups",
    {
      size,
      ...(combined ? { by: group } : { group }),
      player_id: get("player_id"),
      build_id: get("build_id"),
      position: get("position"),
      min_games: get("min_games"),
      metric: name,
      limit: String(shown),
    },
  );
  const filtered = ["player_id", "build_id", "position", "min_games"].some(
    (f) => params.has(f),
  );

  const columns = (names: Names, ranked: boolean): Column<LineupEntry>[] => {
    const label = (l: LineupEntry) =>
      l.members.map((m) => placeLabel(names, m)).join(", ");
    return [
      {
        key: "members",
        label: group === "" ? "Lineup" : "Combination",
        cell: (l) => (
          <span className="inline-block min-w-56">
            {group === "" ? (
              <SquadLink to={`lineups/${l.id}`}>{label(l)}</SquadLink>
            ) : (
              label(l)
            )}
          </span>
        ),
      },
      ...(ranked
        ? [
            {
              key: "rank",
              label: "Rank",
              numeric: true,
              cell: (l: LineupEntry) => <Rank>{l.rank}</Rank>,
            },
          ]
        : []),
      ...recordColumns<LineupEntry>((l) => l.record),
      ...[...new Set(["margin", ...(name === "win_rate" ? [] : [name])])].map(
        (key) => ({
          key,
          label: metric(key).label,
          numeric: true,
          cell: (l: LineupEntry) =>
            l.metrics[key] && (
              <MetricValue
                games={l.record.games}
                metric={l.metrics[key]}
                format={metric(key).format}
              />
            ),
        }),
      ),
      ...(group === ""
        ? [
            {
              key: "compare",
              label: "Compare",
              cell: (l: LineupEntry) => (
                <label className="flex min-h-11 min-w-11 cursor-pointer items-center justify-center">
                  <input
                    type="checkbox"
                    aria-label={`Compare ${label(l)}`}
                    className="size-5 accent-accent"
                    checked={picked.includes(l.id)}
                    disabled={picked.length === most && !picked.includes(l.id)}
                    onChange={(e) =>
                      setPicked((old) =>
                        e.target.checked
                          ? [...old, l.id]
                          : old.filter((id) => id !== l.id),
                      )
                    }
                  />
                </label>
              ),
            },
          ]
        : []),
    ];
  };

  return (
    <div className="py-6">
      <title>Lineups – NBA 2K Squad Analytics</title>
      <div className="mb-4 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-title">Lineups</h1>
        {picked.length >= 2 ? (
          <LinkButton
            look="main"
            to={`/squads/${squad.id}/compare?type=lineup&ids=${picked.join(",")}`}
          >
            Compare {picked.length} lineups
          </LinkButton>
        ) : (
          group === "" && (
            <p className="text-note text-quiet">
              Tick two to four lineups to compare them.
            </p>
          )
        )}
      </div>
      <Filters
        filters={[
          {
            name: "size",
            label: "Size",
            any: "Four players",
            options: [
              { value: "3", label: "Three players" },
              { value: "2", label: "Two players" },
            ],
          },
          {
            name: "group",
            label: "Same",
            any: "Players, builds and positions",
            options: [
              { value: "players", label: "Players" },
              { value: "build", label: "Builds" },
              { value: "position", label: "Positions played" },
            ],
          },
          {
            name: "player_id",
            label: "With player",
            any: "Anybody",
            options: (members.data?.items ?? []).map((m) => ({
              value: m.player_id,
              label: m.display_name,
            })),
          },
          {
            name: "build_id",
            label: "With build",
            any: "Any build",
            options: (builds.data ?? []).map((b) => ({
              value: b.id,
              label: `${b.nickname} (${b.player})`,
            })),
          },
          {
            name: "position",
            label: "At position",
            any: "Any position",
            options: positions.map((p) => ({ value: p, label: p })),
          },
          {
            name: "min_games",
            label: "Minimum games",
            any: "Any number",
            options: ["5", "10", "20"].map((n) => ({ value: n, label: n })),
          },
          metricFilter("Order by", rankable),
        ]}
      />
      <div className="mt-6">
        <Section
          title="Ranked"
          note={name === "win_rate" ? orderNote : undefined}
          query={query}
        >
          {({ data, names }) => {
            const ranked = data.items.filter((l) => l.rank !== null);
            const rest = data.items.filter((l) => l.rank === null);
            if (data.total === 0)
              return (
                <p className="border-t border-line py-6 text-quiet">
                  {filtered
                    ? "Nothing matches these filters."
                    : `No game has ${size} of your players with a build and a position yet.`}
                </p>
              );
            return (
              <>
                {ranked.length > 0 ? (
                  <Table
                    label="Ranked lineups"
                    rows={ranked}
                    rowKey={(l) => l.id}
                    columns={columns(names, true)}
                  />
                ) : (
                  <p className="py-3 text-quiet">
                    Nothing has 5 games yet, so nothing is ranked.
                  </p>
                )}
                {rest.length > 0 && (
                  <section className="mt-8">
                    <h2 className="text-section">
                      Too few games, so not ranked
                    </h2>
                    <Table
                      label="Unranked lineups"
                      rows={rest}
                      rowKey={(l) => l.id}
                      columns={columns(names, false)}
                    />
                  </section>
                )}
                {data.total > shown && (
                  <p className="mt-3 text-quiet">
                    These are the first {shown} of {data.total}. Use the filters
                    to find the others.
                  </p>
                )}
              </>
            );
          }}
        </Section>
      </div>
    </div>
  );
}
