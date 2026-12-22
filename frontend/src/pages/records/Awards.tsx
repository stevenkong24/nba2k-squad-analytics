import {
  useReport,
  type Award,
  type Awards,
  type Names,
} from "../../api/analytics";
import { PlayerLink } from "../../components/analytics";
import { useDated } from "../../components/DateRange";
import { show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { gamesLabel } from "../../components/Record";

type Winner = Award["winners"][number];

const awards: Record<
  Award["key"],
  { label: string; reason: (w: Winner) => string }
> = {
  player: {
    label: "Player",
    reason: (w) =>
      `Game Score ${show(w.value, "number")} in ${gamesLabel(w.games)}`,
  },
  scorer: {
    label: "Top scorer",
    reason: (w) =>
      `${show(w.value, "number")} points a game in ${gamesLabel(w.games)}`,
  },
  matchup: {
    label: "Best matchup plus/minus",
    reason: (w) =>
      `${show(w.value, "signed")} a game in ${gamesLabel(w.games)}${w.assumed_games > 0 ? `, ${w.assumed_games} of them assumed` : ""}`,
  },
  improved: {
    label: "Most improved",
    reason: (w) =>
      `Game Score ${show(w.value, "signed")} on earlier games, in ${gamesLabel(w.games)}`,
  },
};

export function AwardList({
  awards: given,
  names,
  period,
}: {
  awards: Award[];
  names: Names;
  period?: string;
}) {
  if (given.length === 0)
    return (
      <p className="text-quiet">
        {period
          ? "Nobody has 5 complete games in this month."
          : "No complete box scores."}
      </p>
    );
  return (
    <dl className="grid gap-x-6 gap-y-3 sm:grid-cols-2 lg:grid-cols-4">
      {given.map(({ key, winners }) => (
        <div key={key} className="border-t border-line pt-1">
          <dt className="text-note text-quiet">
            {awards[key].label}
            {period && key === "player" && ` of the ${period}`}
          </dt>
          {winners.map((w) => (
            <dd key={w.player_id}>
              <PlayerLink names={names} id={w.player_id} />
              <span className="block text-note text-quiet">
                {awards[key].reason(w)}
              </span>
            </dd>
          ))}
        </div>
      ))}
    </dl>
  );
}

const monthName = (month: string) => {
  const [year, number] = month.split("-").map(Number);
  return new Date(year ?? 0, (number ?? 1) - 1).toLocaleDateString(undefined, {
    month: "long",
    year: "numeric",
  });
};

/** The best players of each calendar month. A range of dates would cut months short, so there are none then. */
export function MonthlyAwards() {
  const dated = useDated();
  const query = useReport<Awards>(
    "awards",
    { tz: Intl.DateTimeFormat().resolvedOptions().timeZone },
    !dated,
  );
  if (dated)
    return (
      <p className="text-quiet">
        Awards are for whole months. Press All games to see them.
      </p>
    );
  return (
    <Section
      title="Awards by month"
      note="Each needs 5 games in the month. Matchup plus/minus isn't a measure of one person's defence, because help and switches are invisible."
      query={query}
    >
      {({ data, names }) =>
        data.items.length === 0 ? (
          <p className="py-3 text-quiet">No games with a date yet.</p>
        ) : (
          <div
            role="region"
            aria-label="Awards by month"
            className="grid gap-6"
          >
            {data.items.map((m) => (
              <div key={m.month}>
                <h3 className="font-semibold">{monthName(m.month)}</h3>
                <p className="mb-1 text-note text-quiet">
                  {gamesLabel(m.games)}
                </p>
                <AwardList awards={m.awards} names={names} period="month" />
              </div>
            ))}
          </div>
        )
      }
    </Section>
  );
}
