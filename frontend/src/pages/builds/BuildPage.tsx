import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { useOutletContext, useParams } from "react-router";

import {
  useReport,
  type MatchupReport,
  type Person,
  type Report,
} from "../../api/analytics";
import { api, type Build, type Ingestion, type Squad } from "../../api/client";
import {
  BuildLink,
  MetricGroups,
  PlayerLink,
  recordColumns,
  SquadLink,
  Trend,
} from "../../components/analytics";
import { LinkButton } from "../../components/Button";
import { DateRange, useDated } from "../../components/DateRange";
import { MetricValue } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Failure, Loading } from "../../components/states";
import { Table } from "../../components/Table";
import { Tabs } from "../../components/Tabs";
import { orderNote, RecordLine } from "../../components/Record";
import { buildMetrics, defenceMetrics, metric } from "../../metrics";
import { readOnly } from "../../published/mode";
import { useUrlState } from "../../urlState";
import { Screenshots } from "../import/review";
import { Masthead, matchupLabel, Positions, Rank } from "../players/parts";
import { feet } from "./convert";
import { GameLog } from "./GameLog";
import { useAttributes } from "./queries";

export function BuildPage() {
  const squad = useOutletContext<Squad>();
  const { buildId = "" } = useParams();
  const build = useQuery({
    queryKey: ["builds", "one", buildId],
    queryFn: ({ signal }) => api<Build>(`/builds/${buildId}`, { signal }),
  });
  const report = useReport<Person>(`builds/${buildId}`);
  const dated = useDated();
  const [params] = useUrlState();
  const b = build.data;
  if (!b)
    return (
      <>
        <title>Build – NBA 2K Squad Analytics</title>
        {build.error ? (
          <Failure error={build.error} onRetry={() => void build.refetch()} />
        ) : (
          <Loading what="the build" />
        )}
      </>
    );
  const withGames = (content: (report: Report<Person>) => ReactNode) => (
    <>
      <DateRange />
      {report.data && report.data.data.record.games > 0 ? (
        content(report.data)
      ) : (
        <Section title="Games" query={report}>
          {() =>
            dated ? (
              <p className="text-quiet">No games in these dates.</p>
            ) : (
              <p className="text-quiet">
                No games with this build yet.{" "}
                <SquadLink to="import">Add a game from a screenshot</SquadLink>
              </p>
            )
          }
        </Section>
      )}
    </>
  );
  return (
    <div className="grid grid-cols-1 gap-6 py-6">
      <title>{`${b.nickname} – NBA 2K Squad Analytics`}</title>
      <Masthead
        name={b.nickname}
        facts={
          <p>
            {report.data && (
              <>
                <PlayerLink names={report.data.names} id={b.player_id} />
                {"'s "}
              </>
            )}
            {b.position} build{b.archived_at && ", archived"}
          </p>
        }
      >
        {/* The attributes don't rest on games. */}
        {params.get("view") !== "attributes" &&
          report.data &&
          report.data.data.record.games > 0 && (
            <RecordLine record={report.data.data.record} />
          )}
        {!readOnly && !b.archived_at && (
          <LinkButton to={`/squads/${squad.id}/builds/${b.id}/edit`}>
            Edit
          </LinkButton>
        )}
      </Masthead>
      <Tabs
        label={b.nickname}
        keep={["from", "to", "metric"]}
        tabs={[
          {
            view: "averages",
            label: "Averages",
            content: withGames(({ data }) => (
              <>
                <section>
                  <h2 className="mb-3 text-section">Performance</h2>
                  <MetricGroups
                    values={data.metrics}
                    games={data.record.games}
                    keys={buildMetrics}
                    notes={{ matchup_plus_minus: matchupLabel(data.matchups) }}
                  />
                </section>
                <Trend subject="build" id={buildId} keys={buildMetrics} />
              </>
            )),
          },
          {
            view: "games",
            label: "Game log",
            content: withGames(() => <GameLog buildId={buildId} />),
          },
          {
            view: "matchups",
            label: "Matchups",
            content: withGames(({ data }) => (
              <>
                <Positions positions={data.positions} />
                <Defence buildId={buildId} />
              </>
            )),
          },
          {
            view: "teammates",
            label: "Teammates",
            content: withGames((r) => <Compatibility report={r} />),
          },
          {
            view: "attributes",
            label: "Attributes",
            content: (
              <>
                <Specifications build={b} />
                {!readOnly && b.ingestion_id && (
                  <Original id={b.ingestion_id} />
                )}
              </>
            ),
          },
        ]}
      />
    </div>
  );
}

function Compatibility({
  report: { data, names },
}: {
  report: Report<Person>;
}) {
  type Pair = NonNullable<Person["compatibility"]>[number];
  return (
    <section>
      <h2 className="text-section">Teammates' builds</h2>
      <p className="mb-3 max-w-prose text-note text-quiet">
        How this build did next to each other build. {orderNote}
      </p>
      {(data.compatibility ?? []).length === 0 ? (
        <p className="py-3 text-quiet">No games with another build.</p>
      ) : (
        <Table<Pair>
          label="Teammates' builds"
          rows={data.compatibility ?? []}
          rowKey={(p) => p.build_id}
          columns={[
            {
              key: "build",
              label: "Build",
              cell: (p) => <BuildLink names={names} id={p.build_id} />,
            },
            {
              key: "rank",
              label: "Rank",
              numeric: true,
              cell: (p) =>
                p.rank === null ? (
                  <span className="text-quiet">Not ranked</span>
                ) : (
                  <Rank>{p.rank}</Rank>
                ),
            },
            ...recordColumns<Pair>((p) => p.record),
          ]}
        />
      )}
    </section>
  );
}

function Defence({ buildId }: { buildId: string }) {
  const query = useReport<MatchupReport>("matchups", {
    by: "build",
    build_id: buildId,
  });
  return (
    <Section
      title="Against whoever this build guarded"
      note={query.data?.data.note}
      query={query}
    >
      {({ data }) => {
        const item = data.items[0];
        if (!item) return <p className="text-quiet">No matchups.</p>;
        return (
          <>
            <p className="mb-2">
              {item.coverage.confirmed} confirmed, {item.coverage.assumed}{" "}
              assumed, {item.coverage.unavailable} unavailable.{" "}
              <SquadLink to="defence">All matchups</SquadLink>
            </p>
            <dl className="grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-3 xl:grid-cols-5">
              {defenceMetrics.map((key) => (
                <div
                  key={key}
                  className="border-t border-line pt-1 transition-colors hover:border-accent"
                >
                  <dt className="text-note text-quiet">{metric(key).label}</dt>
                  <dd>
                    {item.metrics[key] && (
                      <MetricValue
                        games={item.games}
                        metric={item.metrics[key]}
                        format={metric(key).format}
                      />
                    )}
                  </dd>
                </div>
              ))}
            </dl>
          </>
        );
      }}
    </Section>
  );
}

function Specifications({ build }: { build: Build }) {
  const attributes = useAttributes(build.edition);
  const facts: [string, string | number | null][] = [
    ["Build position", build.position],
    ["Overall", build.overall],
    ["Height", build.height_in && feet(build.height_in)],
    ["Weight", build.weight_lb && `${build.weight_lb} lb`],
    ["Wingspan", build.wingspan_in && feet(build.wingspan_in)],
  ];
  const list = (items: [string, string | number | null][]) => (
    <dl>
      {items.map(([label, value]) => (
        <div
          key={label}
          className="flex justify-between gap-4 border-t border-line py-1"
        >
          <dt className="text-quiet">{label}</dt>
          <dd className="data">
            {value ?? <span className="text-quiet">Not recorded</span>}
          </dd>
        </div>
      ))}
    </dl>
  );
  return (
    <Section title="Body and attributes" query={attributes}>
      {({ items }) => (
        <div className="grid gap-x-10 gap-y-6 sm:grid-cols-2 xl:grid-cols-3">
          <div>
            <h3 className="font-semibold">Body</h3>
            {list(facts)}
          </div>
          {[...new Set(items.map((a) => a.category))].map((category) => (
            <div key={category}>
              <h3 className="font-semibold first-letter:uppercase">
                {category}
              </h3>
              {list(
                items
                  .filter((a) => a.category === category)
                  .map((a) => [a.label, build.attributes[a.key] ?? null]),
              )}
            </div>
          ))}
        </div>
      )}
    </Section>
  );
}

function Original({ id }: { id: string }) {
  const squad = useOutletContext<Squad>();
  const ingestion = useQuery({
    queryKey: ["ingestions", squad.id, id],
    queryFn: ({ signal }) =>
      api<Ingestion>(`/squads/${squad.id}/ingestions/${id}`, { signal }),
  });
  return (
    <Section title="Original screenshot" query={ingestion}>
      {(i) => <Screenshots ids={i.upload_ids} />}
    </Section>
  );
}
