import { useReports, type Point } from "../../api/analytics";
import type { Player } from "../../api/client";
import { metricFilter, useMetric } from "../../components/analytics";
import { Button } from "../../components/Button";
import { Filters } from "../../components/Filters";
import { PlayersChart } from "../../components/PlayersChart";
import { Loading } from "../../components/states";
import { metric, playerMetrics } from "../../metrics";
import { useUrlState } from "../../urlState";

const keys = [...new Set(["game_score", ...playerMetrics])];

/** Everybody's form in one statistic. A line that fails to load leaves the others. */
export function Trends({ players }: { players: Player[] }) {
  const [params] = useUrlState();
  const name = useMetric(keys);
  const weekly = params.get("bucket") === "week";
  const trends = useReports<{ points: Point[] }>(
    "trends",
    players.map((p) => ({
      subject: "player",
      id: p.id,
      metric: name,
      bucket: weekly ? "week" : "game",
      tz: weekly ? Intl.DateTimeFormat().resolvedOptions().timeZone : "",
    })),
  );
  const failed = players.filter((_, i) => trends[i]?.error && !trends[i].data);
  return (
    <section>
      <h2 className="text-section">Everybody's {metric(name).label}</h2>
      <p className="max-w-prose text-note text-quiet">
        One statistic at a time, because points and percentages don't share a
        scale.
      </p>
      <div className="mt-3 mb-4">
        <Filters
          filters={[
            metricFilter("Statistic", keys),
            {
              name: "bucket",
              label: "One point for each",
              any: "Game",
              options: [{ value: "week", label: "Week" }],
            },
          ]}
        />
      </div>
      {failed.length > 0 && (
        <div role="alert" className="mb-4">
          <p className="mb-2 text-danger">
            {failed
              .map((p) => `${p.display_name}'s line didn't load.`)
              .join(" ")}
          </p>
          <Button
            onClick={() =>
              trends.forEach((t) => {
                if (t.error) void t.refetch();
              })
            }
          >
            Try again
          </Button>
        </div>
      )}
      {trends.some((t) => t.isPending) ? (
        <Loading what="the trends" />
      ) : (
        (failed.length === 0 || failed.length < players.length) && (
          <PlayersChart
            key={`${name}${weekly}`}
            name={name}
            series={players
              .map((p, i) => ({
                id: p.id,
                name: p.display_name,
                points: trends[i]?.data?.data.points ?? [],
              }))
              .filter((s) => !failed.some((p) => p.id === s.id))}
          />
        )
      )}
    </section>
  );
}
