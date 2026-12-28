import type { Overview } from "../../api/analytics";
import { SquadLink } from "../../components/analytics";
import { MetricValue, show } from "../../components/MetricValue";
import { gamesLabel } from "../../components/Record";
import { metric } from "../../metrics";
import { LastTen, useLines } from "./lines";

const main = ["points_scored", "efg_pct", "points_conceded", "rebound_margin"];

/** The last 5 games and 5 before them. */
const needed = 10;

/** The numbers that sum up how the squad plays, and whether they are getting better. */
export function MainNumbers({ overview: o }: { overview: Overview }) {
  const lines = useLines(
    main.map((key) => ({ subject: "squad", id: "", metric: key })),
  );
  const missing = needed - o.record.games;
  return (
    <section>
      <h2 className="text-section">Main numbers</h2>
      <p className="max-w-prose text-note text-quiet">
        Averages per game. The lines are the last ten games, newest on the
        right.{" "}
        {missing > 0
          ? `${gamesLabel(missing)} more until the last 5 can be compared with those before.`
          : "The change is the last 5 games against all games before them."}
      </p>
      <dl className="mt-4 grid grid-cols-2 gap-px border-y border-line bg-line xl:grid-cols-4">
        {main.map((key, i) => {
          const value = o.metrics[key];
          return (
            <div key={key} className="min-w-0 bg-panel px-3 pt-2 pb-4 sm:px-5">
              <dt>
                <SquadLink to={`results?view=averages&metric=${key}`}>
                  {metric(key).label}
                </SquadLink>
              </dt>
              <dd>
                {value ? (
                  <MetricValue
                    large
                    metric={value}
                    format={metric(key).format}
                    games={o.record.games}
                  />
                ) : (
                  <span className="text-quiet">Not available</span>
                )}
                {missing <= 0 && (
                  <Change name={key} value={o.recent_change[key]} />
                )}
                <div className="mt-3">
                  <LastTen line={lines[i]} />
                </div>
              </dd>
            </div>
          );
        })}
      </dl>
    </section>
  );
}

function Change({ name, value }: { name: string; value: number | undefined }) {
  if (value === undefined)
    return (
      <span className="block text-note text-quiet">
        Too few games to compare
      </span>
    );
  const { format, better } = metric(name);
  const text = show(value, format === "percent" ? "points" : "signed");
  if (/^[+−]?0\.0(?!\d)/.test(text))
    return <span className="block text-note text-quiet">No change</span>;
  const good = value > 0 === (better === "higher");
  return (
    <span className="block text-note tabular-nums">
      {text},{" "}
      <span className={good ? "text-win" : "text-loss"}>
        {good ? "better" : "worse"}
      </span>
    </span>
  );
}
